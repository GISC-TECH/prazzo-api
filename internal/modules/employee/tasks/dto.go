package tasks

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TaskListQuery representa os parâmetros de query para listar tarefas
type TaskListQuery struct {
	Status string `form:"status"` // pending, overdue, all
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

// CompleteTaskRequest representa o request para completar uma tarefa
type CompleteTaskRequest struct {
	Note string `json:"note"`
}

// UploadPhotoRequest representa o request para upload de foto
type UploadPhotoRequest struct {
	Base64Data string `json:"base64_data" binding:"required"`
	FileName   string `json:"file_name" binding:"required"`
}

// ExtendTaskRequest representa o request para solicitar prorrogação
type ExtendTaskRequest struct {
	Reason  string    `json:"reason" binding:"required,min=10"`
	NewDate time.Time `json:"new_date" binding:"required"`
}

// TaskResponse representa a resposta de uma tarefa
type TaskResponse struct {
	ID               primitive.ObjectID  `json:"id"`
	Title            string              `json:"title"`
	Description      string              `json:"description"`
	OccurrenceType   string              `json:"occurrence_type"`
	DueDate          *time.Time          `json:"due_date,omitempty"`
	DueTime          string              `json:"due_time,omitempty"`
	DaysInterval     int                 `json:"days_interval"`
	Priority         string              `json:"priority"`
	Category         string              `json:"category"`
	RequirePhoto     bool                `json:"require_photo"`
	RequireNote      bool                `json:"require_note"`
	IsRecurring      bool                `json:"is_recurring"`
	Status           string              `json:"status"`
	AssignedToID     *primitive.ObjectID `json:"assigned_to_id,omitempty"`
	CreatedAt        time.Time           `json:"created_at"`
	ExecutionStatus  string              `json:"execution_status,omitempty"`  // pending, completed
	CompletedAt      *time.Time          `json:"completed_at,omitempty"`
	IsOverdue        bool                `json:"is_overdue"`
}

// TaskDetailResponse representa os detalhes completos de uma tarefa
type TaskDetailResponse struct {
	TaskResponse
	Execution *TaskExecutionResponse `json:"execution,omitempty"`
}

// TaskExecutionResponse representa uma execução de tarefa
type TaskExecutionResponse struct {
	ID                  primitive.ObjectID `json:"id"`
	Status              string             `json:"status"`
	CompletedAt         *time.Time         `json:"completed_at,omitempty"`
	Note                string             `json:"note"`
	ExtensionRequested  bool               `json:"extension_requested"`
	ExtensionReason     string             `json:"extension_reason,omitempty"`
	ExtensionNewDate    *time.Time         `json:"extension_new_date,omitempty"`
	ExtensionStatus     string             `json:"extension_status,omitempty"`
	PhotoCount          int                `json:"photo_count"`
	Photos              []TaskPhotoResponse `json:"photos,omitempty"`
}

// TaskPhotoResponse representa uma foto de tarefa
type TaskPhotoResponse struct {
	ID        primitive.ObjectID `json:"id"`
	URL       string             `json:"url"`
	FileName  string             `json:"file_name"`
	FileSize  int64              `json:"file_size"`
	CreatedAt time.Time          `json:"created_at"`
}

// TaskHistoryResponse representa o histórico de tarefas
type TaskHistoryResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Title       string             `json:"title"`
	Priority    string             `json:"priority"`
	CompletedAt time.Time          `json:"completed_at"`
	Status      string             `json:"status"` // completed, late
	PhotoCount  int                `json:"photo_count"`
}
