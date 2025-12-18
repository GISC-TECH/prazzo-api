package notifications

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// NotificationListQuery representa parâmetros de query
type NotificationListQuery struct {
	Type   string `form:"type"`
	IsRead string `form:"is_read"` // true, false, all
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

// NotificationResponse representa uma notificação
type NotificationResponse struct {
	ID            primitive.ObjectID  `json:"id"`
	Title         string              `json:"title"`
	Message       string              `json:"message"`
	Type          string              `json:"type"`
	IsRead        bool                `json:"is_read"`
	ReadAt        *time.Time          `json:"read_at,omitempty"`
	Link          string              `json:"link,omitempty"`
	ReferenceType string              `json:"reference_type,omitempty"`
	ReferenceID   *primitive.ObjectID `json:"reference_id,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}
