package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Notification representa uma notificação do sistema
type Notification struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Conteúdo
	Title   string `bson:"title" json:"title"`
	Message string `bson:"message" json:"message"`
	Type    string `bson:"type" json:"type"` // info, warning, error, success, task, reminder

	// Status
	IsRead bool       `bson:"is_read" json:"is_read"`
	ReadAt *time.Time `bson:"read_at,omitempty" json:"read_at,omitempty"`

	// Link relacionado (opcional)
	Link string `bson:"link,omitempty" json:"link"`

	// Relacionamentos
	UserID primitive.ObjectID `bson:"user_id" json:"user_id"`
	User   *User              `bson:"user,omitempty" json:"user,omitempty"`

	// Referência (opcional - para identificar o que gerou a notificação)
	ReferenceType string              `bson:"reference_type,omitempty" json:"reference_type"` // task, task_execution, company, etc
	ReferenceID   *primitive.ObjectID `bson:"reference_id,omitempty" json:"reference_id,omitempty"`
}

// CollectionName especifica o nome da coleção
func (Notification) CollectionName() string {
	return "notifications"
}

// IsDeleted verifica se a notificação foi deletada
func (n *Notification) IsDeleted() bool {
	return n.DeletedAt != nil
}

// MarkAsRead marca a notificação como lida
func (n *Notification) MarkAsRead() {
	n.IsRead = true
	now := time.Now()
	n.ReadAt = &now
}
