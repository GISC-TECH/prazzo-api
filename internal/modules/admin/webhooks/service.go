package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// Service handles business logic for webhooks and API keys
type Service struct {
	repo       *Repository
	httpClient *http.Client
}

// NewService creates a new webhooks service
func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Webhook operations

// CreateWebhook creates a new webhook for a company
func (s *Service) CreateWebhook(ctx context.Context, companyID primitive.ObjectID, req CreateWebhookRequest) (*WebhookWithSecretResponse, error) {
	// Validate events
	if err := s.validateEvents(req.Events); err != nil {
		return nil, err
	}

	// Generate secret
	secret, err := s.generateSecret(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate secret: %w", err)
	}

	webhook := &Webhook{
		CompanyID: companyID,
		Name:      req.Name,
		URL:       req.URL,
		Secret:    secret,
		Events:    req.Events,
		IsActive:  true,
	}

	if err := s.repo.CreateWebhook(ctx, webhook); err != nil {
		return nil, err
	}

	return &WebhookWithSecretResponse{
		WebhookResponse: s.toWebhookResponse(webhook),
		Secret:          secret, // Only returned on creation
	}, nil
}

// GetWebhook retrieves a webhook by ID
func (s *Service) GetWebhook(ctx context.Context, id, companyID primitive.ObjectID) (*WebhookResponse, error) {
	webhook, err := s.repo.GetWebhookByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	response := s.toWebhookResponse(webhook)
	return &response, nil
}

// GetWebhooks retrieves all webhooks for a company
func (s *Service) GetWebhooks(ctx context.Context, companyID primitive.ObjectID, query WebhookListQuery) ([]WebhookResponse, int64, error) {
	webhooks, total, err := s.repo.GetWebhooks(ctx, companyID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []WebhookResponse
	for _, w := range webhooks {
		response = append(response, s.toWebhookResponse(&w))
	}

	return response, total, nil
}

// UpdateWebhook updates a webhook
func (s *Service) UpdateWebhook(ctx context.Context, id, companyID primitive.ObjectID, req UpdateWebhookRequest) (*WebhookResponse, error) {
	// Verify webhook exists
	_, err := s.repo.GetWebhookByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	update := bson.M{}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.URL != nil {
		update["url"] = *req.URL
	}
	if req.Events != nil {
		if err := s.validateEvents(req.Events); err != nil {
			return nil, err
		}
		update["events"] = req.Events
	}
	if req.IsActive != nil {
		update["is_active"] = *req.IsActive
	}

	if len(update) == 0 {
		return nil, errors.New("no fields to update")
	}

	if err := s.repo.UpdateWebhook(ctx, id, companyID, update); err != nil {
		return nil, err
	}

	// Return updated webhook
	return s.GetWebhook(ctx, id, companyID)
}

// DeleteWebhook deletes a webhook
func (s *Service) DeleteWebhook(ctx context.Context, id, companyID primitive.ObjectID) error {
	return s.repo.DeleteWebhook(ctx, id, companyID)
}

// RegenerateSecret generates a new secret for a webhook
func (s *Service) RegenerateSecret(ctx context.Context, id, companyID primitive.ObjectID) (string, error) {
	// Verify webhook exists
	_, err := s.repo.GetWebhookByID(ctx, id, companyID)
	if err != nil {
		return "", err
	}

	// Generate new secret
	secret, err := s.generateSecret(32)
	if err != nil {
		return "", fmt.Errorf("failed to generate secret: %w", err)
	}

	update := bson.M{"secret": secret}
	if err := s.repo.UpdateWebhook(ctx, id, companyID, update); err != nil {
		return "", err
	}

	return secret, nil
}

// TestWebhook sends a test event to a webhook
func (s *Service) TestWebhook(ctx context.Context, id, companyID primitive.ObjectID, req TestWebhookRequest) (*TestWebhookResponse, error) {
	webhook, err := s.repo.GetWebhookByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	// Create test payload
	payload := WebhookPayload{
		Event:     req.Event,
		Timestamp: time.Now(),
		CompanyID: companyID.Hex(),
		Data:      req.Payload,
	}

	if payload.Data == nil {
		payload.Data = map[string]interface{}{
			"test": true,
			"message": "This is a test webhook delivery",
		}
	}

	// Send webhook
	result := s.deliverWebhook(ctx, webhook, payload)

	return &TestWebhookResponse{
		Success:    result.Success,
		StatusCode: result.StatusCode,
		Response:   result.Response,
		DurationMs: result.Duration,
		Error:      result.Error,
	}, nil
}

// GetWebhookLogs retrieves delivery logs for a webhook
func (s *Service) GetWebhookLogs(ctx context.Context, webhookID, companyID primitive.ObjectID, query WebhookLogListQuery) ([]WebhookLogResponse, int64, error) {
	// Verify webhook exists and belongs to company
	_, err := s.repo.GetWebhookByID(ctx, webhookID, companyID)
	if err != nil {
		return nil, 0, err
	}

	logs, total, err := s.repo.GetWebhookLogs(ctx, webhookID, companyID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []WebhookLogResponse
	for _, log := range logs {
		response = append(response, s.toWebhookLogResponse(&log))
	}

	return response, total, nil
}

// API Key operations

// CreateAPIKey creates a new API key for a company
func (s *Service) CreateAPIKey(ctx context.Context, companyID primitive.ObjectID, req CreateAPIKeyRequest) (*APIKeyWithKeyResponse, error) {
	// Validate permissions
	if err := s.validatePermissions(req.Permissions); err != nil {
		return nil, err
	}

	// Generate API key
	rawKey, err := s.generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate API key: %w", err)
	}

	// Hash the key for storage
	hashedKey, err := s.hashAPIKey(rawKey)
	if err != nil {
		return nil, fmt.Errorf("failed to hash API key: %w", err)
	}

	apiKey := &APIKey{
		CompanyID:   companyID,
		Name:        req.Name,
		Key:         hashedKey,
		KeyPrefix:   rawKey[:8], // Store first 8 chars for display
		Permissions: req.Permissions,
		ExpiresAt:   req.ExpiresAt,
		IsActive:    true,
	}

	if err := s.repo.CreateAPIKey(ctx, apiKey); err != nil {
		return nil, err
	}

	return &APIKeyWithKeyResponse{
		APIKeyResponse: s.toAPIKeyResponse(apiKey),
		Key:            rawKey, // Only returned on creation
	}, nil
}

// GetAPIKey retrieves an API key by ID
func (s *Service) GetAPIKey(ctx context.Context, id, companyID primitive.ObjectID) (*APIKeyResponse, error) {
	apiKey, err := s.repo.GetAPIKeyByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	response := s.toAPIKeyResponse(apiKey)
	return &response, nil
}

// GetAPIKeys retrieves all API keys for a company
func (s *Service) GetAPIKeys(ctx context.Context, companyID primitive.ObjectID, query APIKeyListQuery) ([]APIKeyResponse, int64, error) {
	apiKeys, total, err := s.repo.GetAPIKeys(ctx, companyID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []APIKeyResponse
	for _, k := range apiKeys {
		response = append(response, s.toAPIKeyResponse(&k))
	}

	return response, total, nil
}

// RevokeAPIKey revokes an API key
func (s *Service) RevokeAPIKey(ctx context.Context, id, companyID primitive.ObjectID) error {
	return s.repo.RevokeAPIKey(ctx, id, companyID)
}

// ValidateAPIKey validates an API key and returns its details
func (s *Service) ValidateAPIKey(ctx context.Context, rawKey string) (*APIKey, error) {
	// Hash the provided key
	hashedKey, err := s.hashAPIKey(rawKey)
	if err != nil {
		return nil, err
	}

	apiKey, err := s.repo.GetAPIKeyByHash(ctx, hashedKey)
	if err != nil {
		return nil, err
	}

	// Update last used timestamp (fire and forget)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.repo.UpdateAPIKeyLastUsed(ctx, apiKey.ID)
	}()

	return apiKey, nil
}

// Webhook delivery

type serviceDeliveryResult struct {
	Success    bool
	StatusCode int
	Response   string
	Duration   int64
	Error      string
}

// deliverWebhook sends a webhook payload to the configured URL
func (s *Service) deliverWebhook(ctx context.Context, webhook *Webhook, payload WebhookPayload) serviceDeliveryResult {
	start := time.Now()

	// Serialize payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return serviceDeliveryResult{
			Success:  false,
			Error:    fmt.Sprintf("failed to serialize payload: %v", err),
			Duration: time.Since(start).Milliseconds(),
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		return serviceDeliveryResult{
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
	signature := s.generateSignature(payloadBytes, webhook.Secret)
	req.Header.Set("X-Webhook-Signature", signature)

	// Send request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return serviceDeliveryResult{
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

	// Check if successful (2xx status)
	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	return serviceDeliveryResult{
		Success:    success,
		StatusCode: resp.StatusCode,
		Response:   responseBody,
		Duration:   duration,
	}
}

// Helper functions

// generateSecret generates a cryptographically secure random secret
func (s *Service) generateSecret(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateAPIKey generates a prefixed API key
func (s *Service) generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Format: prz_<random_hex>
	return fmt.Sprintf("prz_%s", hex.EncodeToString(bytes)), nil
}

// hashAPIKey hashes an API key using bcrypt
func (s *Service) hashAPIKey(key string) (string, error) {
	// Use SHA256 first to ensure consistent length input for bcrypt
	hash := sha256.Sum256([]byte(key))
	hashBytes, err := bcrypt.GenerateFromPassword(hash[:], bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashBytes), nil
}

// generateSignature generates an HMAC-SHA256 signature for webhook payload
func (s *Service) generateSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return fmt.Sprintf("sha256=%s", hex.EncodeToString(mac.Sum(nil)))
}

// VerifySignature verifies a webhook signature
func VerifySignature(payload []byte, signature, secret string) bool {
	expectedSig := fmt.Sprintf("sha256=%s", func() string {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(payload)
		return hex.EncodeToString(mac.Sum(nil))
	}())
	return hmac.Equal([]byte(signature), []byte(expectedSig))
}

// validateEvents validates that all events are valid webhook events
func (s *Service) validateEvents(events []string) error {
	validEvents := make(map[string]bool)
	for _, e := range AllWebhookEvents {
		validEvents[e] = true
	}

	var invalidEvents []string
	for _, event := range events {
		if !validEvents[event] {
			invalidEvents = append(invalidEvents, event)
		}
	}

	if len(invalidEvents) > 0 {
		return fmt.Errorf("invalid events: %s", strings.Join(invalidEvents, ", "))
	}

	return nil
}

// validatePermissions validates that all permissions are valid
func (s *Service) validatePermissions(permissions []string) error {
	validPerms := make(map[string]bool)
	for _, p := range AllAPIKeyPermissions {
		validPerms[p] = true
	}

	var invalidPerms []string
	for _, perm := range permissions {
		if !validPerms[perm] {
			invalidPerms = append(invalidPerms, perm)
		}
	}

	if len(invalidPerms) > 0 {
		return fmt.Errorf("invalid permissions: %s", strings.Join(invalidPerms, ", "))
	}

	return nil
}

// Response transformers

func (s *Service) toWebhookResponse(w *Webhook) WebhookResponse {
	return WebhookResponse{
		ID:        w.ID.Hex(),
		CompanyID: w.CompanyID.Hex(),
		Name:      w.Name,
		URL:       w.URL,
		Events:    w.Events,
		IsActive:  w.IsActive,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func (s *Service) toAPIKeyResponse(k *APIKey) APIKeyResponse {
	return APIKeyResponse{
		ID:          k.ID.Hex(),
		CompanyID:   k.CompanyID.Hex(),
		Name:        k.Name,
		KeyPrefix:   k.KeyPrefix,
		Permissions: k.Permissions,
		LastUsedAt:  k.LastUsedAt,
		ExpiresAt:   k.ExpiresAt,
		IsActive:    k.IsActive,
		CreatedAt:   k.CreatedAt,
	}
}

func (s *Service) toWebhookLogResponse(log *WebhookLog) WebhookLogResponse {
	return WebhookLogResponse{
		ID:         log.ID.Hex(),
		WebhookID:  log.WebhookID.Hex(),
		Event:      log.Event,
		Payload:    log.Payload,
		StatusCode: log.StatusCode,
		Response:   log.Response,
		Success:    log.Success,
		Attempts:   log.Attempts,
		Error:      log.Error,
		DurationMs: log.Duration,
		CreatedAt:  log.CreatedAt,
	}
}

// GetAvailableEvents returns all available webhook events with descriptions
func (s *Service) GetAvailableEvents() []EventInfo {
	return []EventInfo{
		{Name: string(EventTaskCreated), Description: "Disparado quando uma nova tarefa e criada"},
		{Name: string(EventTaskUpdated), Description: "Disparado quando uma tarefa e atualizada"},
		{Name: string(EventTaskCompleted), Description: "Disparado quando uma tarefa e concluida"},
		{Name: string(EventTaskOverdue), Description: "Disparado quando uma tarefa fica atrasada"},
		{Name: string(EventExtensionRequested), Description: "Disparado quando uma prorrogacao e solicitada"},
		{Name: string(EventExtensionApproved), Description: "Disparado quando uma prorrogacao e aprovada"},
		{Name: string(EventExtensionRejected), Description: "Disparado quando uma prorrogacao e rejeitada"},
		{Name: string(EventUserCreated), Description: "Disparado quando um novo usuario e criado"},
		{Name: string(EventUserUpdated), Description: "Disparado quando um usuario e atualizado"},
	}
}

// GetAvailablePermissions returns all available API key permissions with descriptions
func (s *Service) GetAvailablePermissions() []PermissionInfo {
	return []PermissionInfo{
		{Name: string(PermissionTasksRead), Description: "Ler tarefas"},
		{Name: string(PermissionTasksWrite), Description: "Criar e atualizar tarefas"},
		{Name: string(PermissionUsersRead), Description: "Ler usuarios"},
		{Name: string(PermissionUsersWrite), Description: "Criar e atualizar usuarios"},
		{Name: string(PermissionUnitsRead), Description: "Ler unidades"},
		{Name: string(PermissionUnitsWrite), Description: "Criar e atualizar unidades"},
		{Name: string(PermissionReportsRead), Description: "Acessar relatorios"},
		{Name: string(PermissionWebhooksRead), Description: "Ler configuracoes de webhooks"},
	}
}
