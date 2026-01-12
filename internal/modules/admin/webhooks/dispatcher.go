package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"prazzo-api/pkg/logger"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Dispatcher handles asynchronous webhook delivery
type Dispatcher struct {
	repo       *Repository
	httpClient *http.Client
	eventChan  chan WebhookEvent
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	workers    int
}

// WebhookEventData represents an event to be dispatched
type WebhookEventData struct {
	CompanyID primitive.ObjectID
	Event     string
	Data      map[string]interface{}
}

// NewDispatcher creates a new webhook dispatcher
func NewDispatcher(db *mongo.Database, workers int) *Dispatcher {
	if workers <= 0 {
		workers = 3 // Default number of workers
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Dispatcher{
		repo: NewRepository(db),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		eventChan: make(chan WebhookEvent, 100), // Buffer for 100 events
		ctx:       ctx,
		cancel:    cancel,
		workers:   workers,
	}
}

// Start starts the dispatcher workers
func (d *Dispatcher) Start() {
	logger.Infof("Starting webhook dispatcher with %d workers", d.workers)

	for i := 0; i < d.workers; i++ {
		d.wg.Add(1)
		go d.worker(i)
	}
}

// Stop gracefully stops the dispatcher
func (d *Dispatcher) Stop() {
	logger.Info("Stopping webhook dispatcher...")
	d.cancel()
	close(d.eventChan)
	d.wg.Wait()
	logger.Info("Webhook dispatcher stopped")
}

// Dispatch queues an event for delivery
func (d *Dispatcher) Dispatch(event WebhookEventData) {
	select {
	case d.eventChan <- WebhookEvent(event.Event):
		logger.Debugf("Queued webhook event: %s for company %s", event.Event, event.CompanyID.Hex())
	default:
		logger.Warnf("Webhook event queue full, dropping event: %s", event.Event)
	}
}

// DispatchEvent dispatches an event to all subscribed webhooks for a company
func (d *Dispatcher) DispatchEvent(ctx context.Context, companyID primitive.ObjectID, event string, data map[string]interface{}) error {
	// Get all active webhooks subscribed to this event
	webhooks, err := d.repo.GetActiveWebhooksByEvent(ctx, companyID, event)
	if err != nil {
		return fmt.Errorf("failed to get webhooks: %w", err)
	}

	if len(webhooks) == 0 {
		logger.Debugf("No webhooks subscribed to event %s for company %s", event, companyID.Hex())
		return nil
	}

	payload := WebhookPayload{
		Event:     event,
		Timestamp: time.Now(),
		CompanyID: companyID.Hex(),
		Data:      data,
	}

	// Dispatch to each webhook
	for _, webhook := range webhooks {
		go d.deliverWithRetry(context.Background(), webhook, payload)
	}

	return nil
}

// worker processes events from the queue
func (d *Dispatcher) worker(id int) {
	defer d.wg.Done()
	logger.Debugf("Webhook worker %d started", id)

	for {
		select {
		case <-d.ctx.Done():
			logger.Debugf("Webhook worker %d stopping", id)
			return
		case event, ok := <-d.eventChan:
			if !ok {
				return
			}
			logger.Debugf("Worker %d processing event: %s", id, event)
			// Process event would be implemented here
			// This is a simplified version - in production you'd store
			// the full event data in the channel
		}
	}
}

// deliverWithRetry delivers a webhook with exponential backoff retry
func (d *Dispatcher) deliverWithRetry(ctx context.Context, webhook Webhook, payload WebhookPayload) {
	maxRetries := 3
	baseDelay := 5 * time.Second

	// Create initial log entry
	payloadBytes, _ := json.Marshal(payload)
	webhookLog := &WebhookLog{
		WebhookID: webhook.ID,
		CompanyID: webhook.CompanyID,
		Event:     payload.Event,
		Payload:   string(payloadBytes),
		Attempts:  0,
	}

	if err := d.repo.CreateWebhookLog(ctx, webhookLog); err != nil {
		logger.Errorf("Failed to create webhook log: %v", err)
	}

	var lastError error
	var lastStatusCode int
	var lastResponse string
	var duration int64

	for attempt := 1; attempt <= maxRetries; attempt++ {
		result := d.deliver(ctx, webhook, payload)

		lastStatusCode = result.StatusCode
		lastResponse = result.Response
		duration = result.Duration

		if result.Success {
			// Update log with success
			_ = d.repo.UpdateWebhookLogAttempt(
				ctx,
				webhookLog.ID,
				result.StatusCode,
				result.Response,
				true,
				attempt,
				result.Duration,
				"",
			)

			logger.Debugf("Webhook delivered successfully: %s to %s (attempt %d)", payload.Event, webhook.URL, attempt)
			return
		}

		lastError = fmt.Errorf(result.Error)
		logger.Warnf("Webhook delivery failed (attempt %d/%d): %s to %s - %s",
			attempt, maxRetries, payload.Event, webhook.URL, result.Error)

		if attempt < maxRetries {
			// Exponential backoff
			delay := baseDelay * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
		}
	}

	// All retries exhausted
	errorMsg := ""
	if lastError != nil {
		errorMsg = lastError.Error()
	}

	_ = d.repo.UpdateWebhookLogAttempt(
		ctx,
		webhookLog.ID,
		lastStatusCode,
		lastResponse,
		false,
		maxRetries,
		duration,
		errorMsg,
	)

	logger.Errorf("Webhook delivery failed after %d attempts: %s to %s", maxRetries, payload.Event, webhook.URL)
}

type deliveryResult struct {
	Success    bool
	StatusCode int
	Response   string
	Duration   int64
	Error      string
}

// deliver sends a webhook payload
func (d *Dispatcher) deliver(ctx context.Context, webhook Webhook, payload WebhookPayload) deliveryResult {
	start := time.Now()

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return deliveryResult{
			Success:  false,
			Error:    fmt.Sprintf("failed to serialize payload: %v", err),
			Duration: time.Since(start).Milliseconds(),
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		return deliveryResult{
			Success:  false,
			Error:    fmt.Sprintf("failed to create request: %v", err),
			Duration: time.Since(start).Milliseconds(),
		}
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Prazzo-Webhooks/1.0")
	req.Header.Set("X-Webhook-ID", webhook.ID.Hex())
	req.Header.Set("X-Webhook-Event", payload.Event)
	req.Header.Set("X-Webhook-Timestamp", fmt.Sprintf("%d", payload.Timestamp.Unix()))

	// Generate signature
	signature := d.generateSignature(payloadBytes, webhook.Secret)
	req.Header.Set("X-Webhook-Signature", signature)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return deliveryResult{
			Success:  false,
			Error:    fmt.Sprintf("failed to send request: %v", err),
			Duration: time.Since(start).Milliseconds(),
		}
	}
	defer resp.Body.Close()

	// Read response body (limit to 1KB)
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	responseBody := string(bodyBytes)

	duration := time.Since(start).Milliseconds()
	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	result := deliveryResult{
		Success:    success,
		StatusCode: resp.StatusCode,
		Response:   responseBody,
		Duration:   duration,
	}

	if !success {
		result.Error = fmt.Sprintf("received status code %d", resp.StatusCode)
	}

	return result
}

// generateSignature generates an HMAC-SHA256 signature
func (d *Dispatcher) generateSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return fmt.Sprintf("sha256=%s", hex.EncodeToString(mac.Sum(nil)))
}

// Global dispatcher instance
var globalDispatcher *Dispatcher
var dispatcherOnce sync.Once

// InitDispatcher initializes the global webhook dispatcher
func InitDispatcher(db *mongo.Database, workers int) {
	dispatcherOnce.Do(func() {
		globalDispatcher = NewDispatcher(db, workers)
		globalDispatcher.Start()
	})
}

// GetDispatcher returns the global dispatcher instance
func GetDispatcher() *Dispatcher {
	return globalDispatcher
}

// StopDispatcher stops the global dispatcher
func StopDispatcher() {
	if globalDispatcher != nil {
		globalDispatcher.Stop()
	}
}

// DispatchWebhookEvent is a convenience function to dispatch an event
func DispatchWebhookEvent(ctx context.Context, companyID primitive.ObjectID, event string, data map[string]interface{}) error {
	if globalDispatcher == nil {
		logger.Warnf("Webhook dispatcher not initialized, skipping event: %s", event)
		return nil
	}
	return globalDispatcher.DispatchEvent(ctx, companyID, event, data)
}
