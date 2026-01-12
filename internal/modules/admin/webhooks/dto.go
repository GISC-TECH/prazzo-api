package webhooks

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Webhook represents a webhook endpoint configuration
type Webhook struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID primitive.ObjectID `bson:"company_id" json:"company_id"`
	Name      string             `bson:"name" json:"name"`
	URL       string             `bson:"url" json:"url"`
	Secret    string             `bson:"secret" json:"-"` // Never expose in JSON
	Events    []string           `bson:"events" json:"events"`
	IsActive  bool               `bson:"is_active" json:"is_active"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"-"`
}

// APIKey represents an API key for external access
type APIKey struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID   primitive.ObjectID `bson:"company_id" json:"company_id"`
	Name        string             `bson:"name" json:"name"`
	Key         string             `bson:"key" json:"-"`          // Hashed, never expose
	KeyPrefix   string             `bson:"key_prefix" json:"key_prefix"` // First 8 chars for display
	Permissions []string           `bson:"permissions" json:"permissions"`
	LastUsedAt  *time.Time         `bson:"last_used_at" json:"last_used_at"`
	ExpiresAt   *time.Time         `bson:"expires_at" json:"expires_at"`
	IsActive    bool               `bson:"is_active" json:"is_active"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty" json:"-"`
}

// WebhookLog tracks webhook delivery attempts
type WebhookLog struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WebhookID  primitive.ObjectID `bson:"webhook_id" json:"webhook_id"`
	CompanyID  primitive.ObjectID `bson:"company_id" json:"company_id"`
	Event      string             `bson:"event" json:"event"`
	Payload    string             `bson:"payload" json:"payload"`
	StatusCode int                `bson:"status_code" json:"status_code"`
	Response   string             `bson:"response" json:"response"`
	Success    bool               `bson:"success" json:"success"`
	Attempts   int                `bson:"attempts" json:"attempts"`
	Error      string             `bson:"error,omitempty" json:"error,omitempty"`
	Duration   int64              `bson:"duration_ms" json:"duration_ms"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
}

// WebhookEvent defines the available webhook events
type WebhookEvent string

const (
	EventTaskCreated        WebhookEvent = "task.created"
	EventTaskUpdated        WebhookEvent = "task.updated"
	EventTaskCompleted      WebhookEvent = "task.completed"
	EventTaskOverdue        WebhookEvent = "task.overdue"
	EventExtensionRequested WebhookEvent = "extension.requested"
	EventExtensionApproved  WebhookEvent = "extension.approved"
	EventExtensionRejected  WebhookEvent = "extension.rejected"
	EventUserCreated        WebhookEvent = "user.created"
	EventUserUpdated        WebhookEvent = "user.updated"
)

// AllWebhookEvents returns all valid webhook events
var AllWebhookEvents = []string{
	string(EventTaskCreated),
	string(EventTaskUpdated),
	string(EventTaskCompleted),
	string(EventTaskOverdue),
	string(EventExtensionRequested),
	string(EventExtensionApproved),
	string(EventExtensionRejected),
	string(EventUserCreated),
	string(EventUserUpdated),
}

// APIKeyPermission defines available API key permissions
type APIKeyPermission string

const (
	PermissionTasksRead    APIKeyPermission = "tasks:read"
	PermissionTasksWrite   APIKeyPermission = "tasks:write"
	PermissionUsersRead    APIKeyPermission = "users:read"
	PermissionUsersWrite   APIKeyPermission = "users:write"
	PermissionUnitsRead    APIKeyPermission = "units:read"
	PermissionUnitsWrite   APIKeyPermission = "units:write"
	PermissionReportsRead  APIKeyPermission = "reports:read"
	PermissionWebhooksRead APIKeyPermission = "webhooks:read"
)

// AllAPIKeyPermissions returns all valid API key permissions
var AllAPIKeyPermissions = []string{
	string(PermissionTasksRead),
	string(PermissionTasksWrite),
	string(PermissionUsersRead),
	string(PermissionUsersWrite),
	string(PermissionUnitsRead),
	string(PermissionUnitsWrite),
	string(PermissionReportsRead),
	string(PermissionWebhooksRead),
}

// Request DTOs

// CreateWebhookRequest represents a request to create a webhook
type CreateWebhookRequest struct {
	Name   string   `json:"name" binding:"required,min=3,max=100"`
	URL    string   `json:"url" binding:"required,url"`
	Events []string `json:"events" binding:"required,min=1"`
}

// UpdateWebhookRequest represents a request to update a webhook
type UpdateWebhookRequest struct {
	Name     *string  `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	URL      *string  `json:"url,omitempty" binding:"omitempty,url"`
	Events   []string `json:"events,omitempty"`
	IsActive *bool    `json:"is_active,omitempty"`
}

// CreateAPIKeyRequest represents a request to create an API key
type CreateAPIKeyRequest struct {
	Name        string     `json:"name" binding:"required,min=3,max=100"`
	Permissions []string   `json:"permissions" binding:"required,min=1"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// WebhookListQuery represents query parameters for listing webhooks
type WebhookListQuery struct {
	IsActive *bool `form:"is_active"`
	Page     int   `form:"page"`
	Limit    int   `form:"limit"`
}

// APIKeyListQuery represents query parameters for listing API keys
type APIKeyListQuery struct {
	IsActive *bool `form:"is_active"`
	Page     int   `form:"page"`
	Limit    int   `form:"limit"`
}

// WebhookLogListQuery represents query parameters for listing webhook logs
type WebhookLogListQuery struct {
	Event   string `form:"event"`
	Success *bool  `form:"success"`
	Page    int    `form:"page"`
	Limit   int    `form:"limit"`
}

// Response DTOs

// WebhookResponse represents a webhook in API responses
type WebhookResponse struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookWithSecretResponse includes the secret (only on creation)
type WebhookWithSecretResponse struct {
	WebhookResponse
	Secret string `json:"secret"`
}

// APIKeyResponse represents an API key in API responses
type APIKeyResponse struct {
	ID          string     `json:"id"`
	CompanyID   string     `json:"company_id"`
	Name        string     `json:"name"`
	KeyPrefix   string     `json:"key_prefix"`
	Permissions []string   `json:"permissions"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
}

// APIKeyWithKeyResponse includes the full key (only on creation)
type APIKeyWithKeyResponse struct {
	APIKeyResponse
	Key string `json:"key"`
}

// WebhookLogResponse represents a webhook log in API responses
type WebhookLogResponse struct {
	ID         string    `json:"id"`
	WebhookID  string    `json:"webhook_id"`
	Event      string    `json:"event"`
	Payload    string    `json:"payload"`
	StatusCode int       `json:"status_code"`
	Response   string    `json:"response"`
	Success    bool      `json:"success"`
	Attempts   int       `json:"attempts"`
	Error      string    `json:"error,omitempty"`
	DurationMs int64     `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

// TestWebhookRequest represents a request to test a webhook
type TestWebhookRequest struct {
	Event   string                 `json:"event" binding:"required"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// TestWebhookResponse represents the result of a webhook test
type TestWebhookResponse struct {
	Success    bool   `json:"success"`
	StatusCode int    `json:"status_code"`
	Response   string `json:"response"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

// WebhookPayload represents the standard webhook payload structure
type WebhookPayload struct {
	Event     string                 `json:"event"`
	Timestamp time.Time              `json:"timestamp"`
	CompanyID string                 `json:"company_id"`
	Data      map[string]interface{} `json:"data"`
}

// AvailableEventsResponse lists available webhook events
type AvailableEventsResponse struct {
	Events []EventInfo `json:"events"`
}

// EventInfo provides information about a webhook event
type EventInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AvailablePermissionsResponse lists available API key permissions
type AvailablePermissionsResponse struct {
	Permissions []PermissionInfo `json:"permissions"`
}

// PermissionInfo provides information about an API key permission
type PermissionInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
