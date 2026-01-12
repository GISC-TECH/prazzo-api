package webhooks

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Repository handles database operations for webhooks and API keys
type Repository struct {
	db *mongo.Database
}

// NewRepository creates a new webhooks repository
func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// Webhook operations

// CreateWebhook creates a new webhook
func (r *Repository) CreateWebhook(ctx context.Context, webhook *Webhook) error {
	col := r.db.Collection("webhooks")
	webhook.CreatedAt = time.Now()
	webhook.UpdatedAt = time.Now()
	webhook.IsActive = true

	result, err := col.InsertOne(ctx, webhook)
	if err != nil {
		return err
	}

	webhook.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetWebhookByID retrieves a webhook by ID
func (r *Repository) GetWebhookByID(ctx context.Context, id, companyID primitive.ObjectID) (*Webhook, error) {
	col := r.db.Collection("webhooks")
	var webhook Webhook

	filter := bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}

	err := col.FindOne(ctx, filter).Decode(&webhook)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("webhook not found")
		}
		return nil, err
	}

	return &webhook, nil
}

// GetWebhooks retrieves all webhooks for a company with pagination
func (r *Repository) GetWebhooks(ctx context.Context, companyID primitive.ObjectID, query WebhookListQuery) ([]Webhook, int64, error) {
	col := r.db.Collection("webhooks")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}

	if query.IsActive != nil {
		filter["is_active"] = *query.IsActive
	}

	// Count total
	total, err := col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var webhooks []Webhook
	if err := cursor.All(ctx, &webhooks); err != nil {
		return nil, 0, err
	}

	return webhooks, total, nil
}

// GetActiveWebhooksByEvent retrieves all active webhooks for a specific event
func (r *Repository) GetActiveWebhooksByEvent(ctx context.Context, companyID primitive.ObjectID, event string) ([]Webhook, error) {
	col := r.db.Collection("webhooks")

	filter := bson.M{
		"company_id": companyID,
		"is_active":  true,
		"events":     event,
		"deleted_at": nil,
	}

	cursor, err := col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var webhooks []Webhook
	if err := cursor.All(ctx, &webhooks); err != nil {
		return nil, err
	}

	return webhooks, nil
}

// UpdateWebhook updates a webhook
func (r *Repository) UpdateWebhook(ctx context.Context, id, companyID primitive.ObjectID, update bson.M) error {
	col := r.db.Collection("webhooks")

	filter := bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}

	update["updated_at"] = time.Now()

	result, err := col.UpdateOne(ctx, filter, bson.M{"$set": update})
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("webhook not found")
	}

	return nil
}

// DeleteWebhook soft deletes a webhook
func (r *Repository) DeleteWebhook(ctx context.Context, id, companyID primitive.ObjectID) error {
	col := r.db.Collection("webhooks")

	filter := bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}

	update := bson.M{
		"$set": bson.M{
			"deleted_at": time.Now(),
			"updated_at": time.Now(),
		},
	}

	result, err := col.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("webhook not found")
	}

	return nil
}

// API Key operations

// CreateAPIKey creates a new API key
func (r *Repository) CreateAPIKey(ctx context.Context, apiKey *APIKey) error {
	col := r.db.Collection("api_keys")
	apiKey.CreatedAt = time.Now()
	apiKey.IsActive = true

	result, err := col.InsertOne(ctx, apiKey)
	if err != nil {
		return err
	}

	apiKey.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetAPIKeyByID retrieves an API key by ID
func (r *Repository) GetAPIKeyByID(ctx context.Context, id, companyID primitive.ObjectID) (*APIKey, error) {
	col := r.db.Collection("api_keys")
	var apiKey APIKey

	filter := bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}

	err := col.FindOne(ctx, filter).Decode(&apiKey)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("API key not found")
		}
		return nil, err
	}

	return &apiKey, nil
}

// GetAPIKeys retrieves all API keys for a company with pagination
func (r *Repository) GetAPIKeys(ctx context.Context, companyID primitive.ObjectID, query APIKeyListQuery) ([]APIKey, int64, error) {
	col := r.db.Collection("api_keys")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}

	if query.IsActive != nil {
		filter["is_active"] = *query.IsActive
	}

	// Count total
	total, err := col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var apiKeys []APIKey
	if err := cursor.All(ctx, &apiKeys); err != nil {
		return nil, 0, err
	}

	return apiKeys, total, nil
}

// GetAPIKeyByHash retrieves an API key by its hashed value
func (r *Repository) GetAPIKeyByHash(ctx context.Context, keyHash string) (*APIKey, error) {
	col := r.db.Collection("api_keys")
	var apiKey APIKey

	filter := bson.M{
		"key":        keyHash,
		"is_active":  true,
		"deleted_at": nil,
	}

	err := col.FindOne(ctx, filter).Decode(&apiKey)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("API key not found")
		}
		return nil, err
	}

	// Check expiration
	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("API key expired")
	}

	return &apiKey, nil
}

// UpdateAPIKeyLastUsed updates the last used timestamp for an API key
func (r *Repository) UpdateAPIKeyLastUsed(ctx context.Context, id primitive.ObjectID) error {
	col := r.db.Collection("api_keys")

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"last_used_at": now,
		},
	}

	_, err := col.UpdateByID(ctx, id, update)
	return err
}

// RevokeAPIKey deactivates an API key (soft delete)
func (r *Repository) RevokeAPIKey(ctx context.Context, id, companyID primitive.ObjectID) error {
	col := r.db.Collection("api_keys")

	filter := bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}

	update := bson.M{
		"$set": bson.M{
			"is_active":  false,
			"deleted_at": time.Now(),
		},
	}

	result, err := col.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("API key not found")
	}

	return nil
}

// Webhook Log operations

// CreateWebhookLog creates a new webhook log entry
func (r *Repository) CreateWebhookLog(ctx context.Context, log *WebhookLog) error {
	col := r.db.Collection("webhook_logs")
	log.CreatedAt = time.Now()

	result, err := col.InsertOne(ctx, log)
	if err != nil {
		return err
	}

	log.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetWebhookLogs retrieves webhook logs for a specific webhook
func (r *Repository) GetWebhookLogs(ctx context.Context, webhookID, companyID primitive.ObjectID, query WebhookLogListQuery) ([]WebhookLog, int64, error) {
	col := r.db.Collection("webhook_logs")

	filter := bson.M{
		"webhook_id": webhookID,
		"company_id": companyID,
	}

	if query.Event != "" {
		filter["event"] = query.Event
	}

	if query.Success != nil {
		filter["success"] = *query.Success
	}

	// Count total
	total, err := col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var logs []WebhookLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// UpdateWebhookLogAttempt updates a webhook log after a retry attempt
func (r *Repository) UpdateWebhookLogAttempt(ctx context.Context, id primitive.ObjectID, statusCode int, response string, success bool, attempts int, duration int64, err string) error {
	col := r.db.Collection("webhook_logs")

	update := bson.M{
		"$set": bson.M{
			"status_code":  statusCode,
			"response":     response,
			"success":      success,
			"attempts":     attempts,
			"duration_ms":  duration,
			"error":        err,
		},
	}

	_, updateErr := col.UpdateByID(ctx, id, update)
	return updateErr
}

// CleanupOldWebhookLogs removes webhook logs older than the specified duration
func (r *Repository) CleanupOldWebhookLogs(ctx context.Context, companyID primitive.ObjectID, olderThan time.Duration) (int64, error) {
	col := r.db.Collection("webhook_logs")

	cutoff := time.Now().Add(-olderThan)
	filter := bson.M{
		"company_id": companyID,
		"created_at": bson.M{"$lt": cutoff},
	}

	result, err := col.DeleteMany(ctx, filter)
	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}

// Helper types for lookups

// User represents a minimal user for lookups
type User struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Name  string             `bson:"name"`
	Email string             `bson:"email"`
}

// Company represents a minimal company for lookups
type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}

// GetCompanyByID retrieves a company by ID
func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	col := r.db.Collection("companies")
	var company Company

	err := col.FindOne(ctx, bson.M{"_id": companyID, "deleted_at": nil}).Decode(&company)
	if err != nil {
		return nil, err
	}

	return &company, nil
}
