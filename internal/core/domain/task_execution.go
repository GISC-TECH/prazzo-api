package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TaskExecution representa uma execução/conclusão de uma tarefa
type TaskExecution struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Status da execução
	Status string `bson:"status" json:"status"` // pending, completed, late

	// Quando foi completada
	CompletedAt *time.Time `bson:"completed_at,omitempty" json:"completed_at,omitempty"`

	// Notas e observações
	Note string `bson:"note,omitempty" json:"note"`

	// Extensão de prazo
	ExtensionRequested  bool                `bson:"extension_requested" json:"extension_requested"`
	ExtensionReason     string              `bson:"extension_reason,omitempty" json:"extension_reason"`
	ExtensionNewDate    *time.Time          `bson:"extension_new_date,omitempty" json:"extension_new_date,omitempty"`
	ExtensionStatus     string              `bson:"extension_status,omitempty" json:"extension_status"` // pending, approved, rejected
	ExtensionReviewedBy *primitive.ObjectID `bson:"extension_reviewed_by,omitempty" json:"extension_reviewed_by,omitempty"`
	ExtensionReviewedAt *time.Time          `bson:"extension_reviewed_at,omitempty" json:"extension_reviewed_at,omitempty"`

	// Relacionamentos
	TaskID primitive.ObjectID `bson:"task_id" json:"task_id"`
	Task   *Task              `bson:"task,omitempty" json:"task,omitempty"`

	CompletedByID *primitive.ObjectID `bson:"completed_by_id,omitempty" json:"completed_by_id,omitempty"`
	CompletedBy   *User               `bson:"completed_by,omitempty" json:"completed_by,omitempty"`

	// Fotos da execução
	Photos []TaskPhoto `bson:"photos,omitempty" json:"photos,omitempty"`
}

// CollectionName especifica o nome da coleção
func (TaskExecution) CollectionName() string {
	return "task_executions"
}

// IsDeleted verifica se a execução foi deletada
func (te *TaskExecution) IsDeleted() bool {
	return te.DeletedAt != nil
}

// IsCompleted verifica se a execução foi completada
func (te *TaskExecution) IsCompleted() bool {
	return te.Status == "completed"
}

// IsLate verifica se a execução foi completada com atraso
func (te *TaskExecution) IsLate() bool {
	return te.Status == "late"
}

// HasExtensionRequest verifica se há solicitação de prorrogação
func (te *TaskExecution) HasExtensionRequest() bool {
	return te.ExtensionRequested && te.ExtensionStatus == "pending"
}
