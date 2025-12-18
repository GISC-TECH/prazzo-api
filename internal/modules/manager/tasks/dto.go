package tasks

import (
	"encoding/json"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FlexibleDate é um tipo customizado que aceita múltiplos formatos de data
type FlexibleDate struct {
	time.Time
}

// UnmarshalJSON implementa json.Unmarshaler para aceitar múltiplos formatos
func (fd *FlexibleDate) UnmarshalJSON(data []byte) error {
	// Remove aspas
	str := strings.Trim(string(data), `"`)
	if str == "" || str == "null" {
		return nil
	}

	// Tenta diferentes formatos
	formats := []string{
		time.RFC3339,           // 2006-01-02T15:04:05Z07:00
		"2006-01-02T15:04:05Z", // 2006-01-02T15:04:05Z
		"2006-01-02T15:04:05",  // 2006-01-02T15:04:05
		"2006-01-02",           // 2006-01-02
	}

	var parseErr error
	for _, format := range formats {
		t, err := time.Parse(format, str)
		if err == nil {
			fd.Time = t
			return nil
		}
		parseErr = err
	}
	return parseErr
}

// MarshalJSON implementa json.Marshaler
func (fd FlexibleDate) MarshalJSON() ([]byte, error) {
	if fd.Time.IsZero() {
		return json.Marshal(nil)
	}
	return json.Marshal(fd.Time)
}

// ToTimePtr converte para *time.Time
func (fd *FlexibleDate) ToTimePtr() *time.Time {
	if fd == nil || fd.Time.IsZero() {
		return nil
	}
	return &fd.Time
}

// TaskListQuery representa parâmetros de query para listar tarefas
type TaskListQuery struct {
	Status    string `form:"status"`     // active, completed, cancelled, overdue, all
	UnitID    string `form:"unit_id"`    // Filtrar por unidade
	Priority  string `form:"priority"`   // low, medium, high, urgent
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// CreateTaskRequest representa o request para criar tarefa
type CreateTaskRequest struct {
	Title          string              `json:"title" binding:"required,min=3"`
	Description    string              `json:"description"`
	OccurrenceType string              `json:"occurrence_type" binding:"required,oneof=date days"`
	DueDate        *FlexibleDate       `json:"due_date"`
	DueTime        string              `json:"due_time"`
	DaysInterval   int                 `json:"days_interval"`
	Priority       string              `json:"priority" binding:"required,oneof=low medium high urgent"`
	Category       string              `json:"category"`
	RequirePhoto   bool                `json:"require_photo"`
	RequireNote    bool                `json:"require_note"`
	IsRecurring    bool                `json:"is_recurring"`
	UnitID         primitive.ObjectID  `json:"unit_id" binding:"required"`
	AssignedToID   *primitive.ObjectID `json:"assigned_to_id"`
}

// GetDueDate retorna a data como *time.Time
func (r *CreateTaskRequest) GetDueDate() *time.Time {
	if r.DueDate == nil || r.DueDate.Time.IsZero() {
		return nil
	}
	return &r.DueDate.Time
}

// UpdateTaskRequest representa o request para editar tarefa
type UpdateTaskRequest struct {
	Title          string              `json:"title" binding:"omitempty,min=3"`
	Description    string              `json:"description"`
	OccurrenceType string              `json:"occurrence_type" binding:"omitempty,oneof=date days"`
	DueDate        *FlexibleDate       `json:"due_date"`
	DueTime        string              `json:"due_time"`
	DaysInterval   int                 `json:"days_interval"`
	Priority       string              `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	Category       string              `json:"category"`
	RequirePhoto   bool                `json:"require_photo"`
	RequireNote    bool                `json:"require_note"`
	IsRecurring    bool                `json:"is_recurring"`
	UnitID         primitive.ObjectID  `json:"unit_id"`
	AssignedToID   *primitive.ObjectID `json:"assigned_to_id"`
	Status         string              `json:"status" binding:"omitempty,oneof=active completed cancelled"`
}

// GetDueDate retorna a data como *time.Time
func (r *UpdateTaskRequest) GetDueDate() *time.Time {
	if r.DueDate == nil || r.DueDate.Time.IsZero() {
		return nil
	}
	return &r.DueDate.Time
}

// SendReminderRequest representa o request para enviar lembrete
type SendReminderRequest struct {
	Message string `json:"message" binding:"required,min=10"`
}

// ReviewExtensionRequest representa o request para aprovar/rejeitar prorrogação
type ReviewExtensionRequest struct {
	Action string `json:"action" binding:"required,oneof=approve reject"`
	Note   string `json:"note"`
}

// TaskResponse representa a resposta de uma tarefa
type TaskResponse struct {
	ID             primitive.ObjectID  `json:"id"`
	Title          string              `json:"title"`
	Description    string              `json:"description"`
	OccurrenceType string              `json:"occurrence_type"`
	DueDate        *time.Time          `json:"due_date,omitempty"`
	DueTime        string              `json:"due_time,omitempty"`
	DaysInterval   int                 `json:"days_interval"`
	Priority       string              `json:"priority"`
	Category       string              `json:"category"`
	RequirePhoto   bool                `json:"require_photo"`
	RequireNote    bool                `json:"require_note"`
	IsRecurring    bool                `json:"is_recurring"`
	Status         string              `json:"status"`
	UnitID         primitive.ObjectID  `json:"unit_id"`
	UnitName       string              `json:"unit_name,omitempty"`
	AssignedToID   *primitive.ObjectID `json:"assigned_to_id,omitempty"`
	AssignedToName string              `json:"assigned_to_name,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
	IsOverdue      bool                `json:"is_overdue"`
}

// TaskDetailResponse representa os detalhes completos de uma tarefa
type TaskDetailResponse struct {
	TaskResponse
	Executions []TaskExecutionResponse `json:"executions"`
}

// TaskExecutionResponse representa uma execução de tarefa
type TaskExecutionResponse struct {
	ID                   primitive.ObjectID `json:"id"`
	Status               string             `json:"status"`
	CompletedAt          *time.Time         `json:"completed_at,omitempty"`
	Note                 string             `json:"note"`
	ExtensionRequested   bool               `json:"extension_requested"`
	ExtensionReason      string             `json:"extension_reason,omitempty"`
	ExtensionNewDate     *time.Time         `json:"extension_new_date,omitempty"`
	ExtensionStatus      string             `json:"extension_status,omitempty"`
	ExtensionReviewedAt  *time.Time         `json:"extension_reviewed_at,omitempty"`
	CompletedByID        *primitive.ObjectID `json:"completed_by_id,omitempty"`
	CompletedByName      string             `json:"completed_by_name,omitempty"`
	PhotoCount           int                `json:"photo_count"`
	CreatedAt            time.Time          `json:"created_at"`
}

// TimelineResponse representa um item da timeline
type TimelineResponse struct {
	ID              primitive.ObjectID `json:"id"`
	Status          string             `json:"status"`
	CompletedAt     *time.Time         `json:"completed_at,omitempty"`
	CompletedByName string             `json:"completed_by_name,omitempty"`
	Note            string             `json:"note"`
	PhotoCount      int                `json:"photo_count"`
	CreatedAt       time.Time          `json:"created_at"`
}

// TaskPhotoResponse representa uma foto de tarefa
type TaskPhotoResponse struct {
	ID        primitive.ObjectID `json:"id"`
	URL       string             `json:"url"`
	FileName  string             `json:"file_name"`
	FileSize  int64              `json:"file_size"`
	CreatedAt time.Time          `json:"created_at"`
}

// ExtensionRequestResponse representa uma solicitação de prorrogação
type ExtensionRequestResponse struct {
	ID               primitive.ObjectID `json:"id"`
	TaskID           primitive.ObjectID `json:"task_id"`
	TaskTitle        string             `json:"task_title"`
	RequestedByID    primitive.ObjectID `json:"requested_by_id"`
	RequestedByName  string             `json:"requested_by_name"`
	Reason           string             `json:"reason"`
	CurrentDueDate   *time.Time         `json:"current_due_date,omitempty"`
	NewDueDate       *time.Time         `json:"new_due_date,omitempty"`
	Status           string             `json:"status"`
	RequestedAt      time.Time          `json:"requested_at"`
}
