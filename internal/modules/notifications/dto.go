package notifications

import "time"

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeTaskAssigned   NotificationType = "task_assigned"
	NotificationTypeTaskCompleted  NotificationType = "task_completed"
	NotificationTypeTaskOverdue    NotificationType = "task_overdue"
	NotificationTypeTaskReminder   NotificationType = "task_reminder"
	NotificationTypeTicketReply    NotificationType = "ticket_reply"
	NotificationTypeTicketStatus   NotificationType = "ticket_status"
	NotificationTypeSystemAlert    NotificationType = "system_alert"
	NotificationTypeBroadcast      NotificationType = "broadcast"
	NotificationTypeWelcome        NotificationType = "welcome"
	NotificationTypePasswordReset  NotificationType = "password_reset"
)

// NotificationResponse represents a notification in API responses
type NotificationResponse struct {
	ID        string                 `json:"id"`
	UserID    string                 `json:"user_id"`
	Type      NotificationType       `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Read      bool                   `json:"read"`
	ReadAt    *time.Time             `json:"read_at,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

// CreateNotificationRequest represents a request to create a notification
type CreateNotificationRequest struct {
	UserID  string                 `json:"user_id" binding:"required"`
	Type    NotificationType       `json:"type" binding:"required"`
	Title   string                 `json:"title" binding:"required,min=1,max=200"`
	Message string                 `json:"message" binding:"required,min=1,max=1000"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// NotificationPreferences represents user notification preferences
type NotificationPreferences struct {
	UserID           string          `json:"user_id" bson:"user_id"`
	EmailEnabled     bool            `json:"email_enabled" bson:"email_enabled"`
	PushEnabled      bool            `json:"push_enabled" bson:"push_enabled"`
	InAppEnabled     bool            `json:"in_app_enabled" bson:"in_app_enabled"`
	Types            map[string]bool `json:"types" bson:"types"`
	QuietHoursStart  *string         `json:"quiet_hours_start,omitempty" bson:"quiet_hours_start,omitempty"`
	QuietHoursEnd    *string         `json:"quiet_hours_end,omitempty" bson:"quiet_hours_end,omitempty"`
	UpdatedAt        time.Time       `json:"updated_at" bson:"updated_at"`
}

// UpdatePreferencesRequest represents a request to update notification preferences
type UpdatePreferencesRequest struct {
	EmailEnabled    *bool           `json:"email_enabled,omitempty"`
	PushEnabled     *bool           `json:"push_enabled,omitempty"`
	InAppEnabled    *bool           `json:"in_app_enabled,omitempty"`
	Types           map[string]bool `json:"types,omitempty"`
	QuietHoursStart *string         `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   *string         `json:"quiet_hours_end,omitempty"`
}

// EmailTemplate represents an email template
type EmailTemplate struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	Name      string    `json:"name" bson:"name"`
	Subject   string    `json:"subject" bson:"subject"`
	Body      string    `json:"body" bson:"body"`
	Variables []string  `json:"variables" bson:"variables"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// BroadcastRequest represents a request to broadcast a notification
type BroadcastRequest struct {
	Type            NotificationType `json:"type" binding:"required"`
	Title           string           `json:"title" binding:"required,min=1,max=200"`
	Message         string           `json:"message" binding:"required,min=1,max=1000"`
	TargetRoles     []string         `json:"target_roles,omitempty"`
	TargetCompanies []string         `json:"target_companies,omitempty"`
	SendEmail       bool             `json:"send_email"`
}

// BroadcastResponse represents the response after broadcasting
type BroadcastResponse struct {
	TotalRecipients int      `json:"total_recipients"`
	NotificationIDs []string `json:"notification_ids"`
}

// NotificationListQuery represents query parameters for listing notifications
type NotificationListQuery struct {
	UnreadOnly bool   `form:"unread_only"`
	Type       string `form:"type"`
	Page       int    `form:"page"`
	Limit      int    `form:"limit"`
}

// UnreadCountResponse represents the unread notification count
type UnreadCountResponse struct {
	Count int64 `json:"count"`
}

// WebSocketMessage represents a message sent via WebSocket
type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// WebSocketNotification represents a notification sent via WebSocket
type WebSocketNotification struct {
	ID        string                 `json:"id"`
	Type      NotificationType       `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}
