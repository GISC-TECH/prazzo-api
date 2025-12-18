package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuditLog representa um log de auditoria do sistema
type AuditLog struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Ação realizada
	Action      string              `bson:"action" json:"action"` // create, update, delete, login, logout, etc
	Entity      string              `bson:"entity" json:"entity"` // user, task, company, etc
	EntityID    *primitive.ObjectID `bson:"entity_id,omitempty" json:"entity_id,omitempty"`
	Description string              `bson:"description,omitempty" json:"description"`

	// Dados da requisição
	IPAddress string `bson:"ip_address,omitempty" json:"ip_address"`
	UserAgent string `bson:"user_agent,omitempty" json:"user_agent"`
	Method    string `bson:"method,omitempty" json:"method"` // GET, POST, PUT, DELETE
	Path      string `bson:"path,omitempty" json:"path"`

	// Dados antes e depois (JSON)
	OldData string `bson:"old_data,omitempty" json:"old_data,omitempty"`
	NewData string `bson:"new_data,omitempty" json:"new_data,omitempty"`

	// Relacionamentos
	UserID    *primitive.ObjectID `bson:"user_id,omitempty" json:"user_id,omitempty"`
	User      *User               `bson:"user,omitempty" json:"user,omitempty"`
	CompanyID *primitive.ObjectID `bson:"company_id,omitempty" json:"company_id,omitempty"`
	Company   *Company            `bson:"company,omitempty" json:"company,omitempty"`
}

// CollectionName especifica o nome da coleção
func (AuditLog) CollectionName() string {
	return "audit_logs"
}

// IsDeleted verifica se o log foi deletado
func (al *AuditLog) IsDeleted() bool {
	return al.DeletedAt != nil
}
