package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Task representa um prazo/tarefa do sistema
type Task struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Dados da tarefa
	Title       string `bson:"title" json:"title"`
	Description string `bson:"description,omitempty" json:"description,omitempty"`

	// Tipo de recorrência
	OccurrenceType string `bson:"occurrence_type" json:"occurrence_type"` // date, days

	// Prazo (quando occurrence_type = date)
	DueDate *time.Time `bson:"due_date,omitempty" json:"due_date,omitempty"`
	DueTime string     `bson:"due_time,omitempty" json:"due_time,omitempty"` // HH:MM

	// Periodicidade em dias (quando occurrence_type = days)
	DaysInterval int `bson:"days_interval" json:"days_interval"`

	// Prioridade e categoria
	Priority string `bson:"priority" json:"priority"` // low, medium, high, urgent
	Category string `bson:"category,omitempty" json:"category,omitempty"`

	// Configurações
	RequirePhoto bool `bson:"require_photo" json:"require_photo"`
	RequireNote  bool `bson:"require_note" json:"require_note"`
	IsRecurring  bool `bson:"is_recurring" json:"is_recurring"`

	// Status
	Status string `bson:"status" json:"status"` // active, completed, cancelled, overdue

	// Relacionamentos (ObjectID)
	CompanyID    primitive.ObjectID  `bson:"company_id" json:"company_id"`
	UnitID       primitive.ObjectID  `bson:"unit_id" json:"unit_id"`
	AssignedToID *primitive.ObjectID `bson:"assigned_to_id,omitempty" json:"assigned_to_id,omitempty"`
	CreatedByID  primitive.ObjectID  `bson:"created_by_id" json:"created_by_id"`
}

// CollectionName retorna o nome da collection
func (Task) CollectionName() string {
	return "tasks"
}

// IsActive verifica se a tarefa está ativa
func (t *Task) IsActive() bool {
	return t.Status == "active"
}

// IsOverdue verifica se a tarefa está atrasada
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil {
		return false
	}
	return time.Now().After(*t.DueDate) && t.Status != "completed"
}

// IsCompleted verifica se a tarefa está completa
func (t *Task) IsCompleted() bool {
	return t.Status == "completed"
}

// IsDeleted verifica se foi deletado (soft delete)
func (t *Task) IsDeleted() bool {
	return t.DeletedAt != nil
}
