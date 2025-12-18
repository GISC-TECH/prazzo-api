package team

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MemberListQuery representa parâmetros de query para listar membros
type MemberListQuery struct {
	UnitID string `form:"unit_id"`
	Role   string `form:"role"`
	Status string `form:"status"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

// MemberResponse representa um membro da equipe
type MemberResponse struct {
	ID              primitive.ObjectID `json:"id"`
	Name            string             `json:"name"`
	Email           string             `json:"email"`
	Phone           string             `json:"phone,omitempty"`
	Avatar          string             `json:"avatar,omitempty"`
	Role            string             `json:"role"`
	Status          string             `json:"status"`
	UnitID          primitive.ObjectID `json:"unit_id"`
	UnitName        string             `json:"unit_name,omitempty"`
	LastLoginAt     *time.Time         `json:"last_login_at,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	TasksAssigned   int64              `json:"tasks_assigned"`
	TasksCompleted  int64              `json:"tasks_completed"`
	CompletionRate  float64            `json:"completion_rate"`
}

// PerformanceResponse representa a performance de um colaborador
type PerformanceResponse struct {
	UserID              primitive.ObjectID `json:"user_id"`
	UserName            string             `json:"user_name"`
	TotalTasks          int64              `json:"total_tasks"`
	CompletedTasks      int64              `json:"completed_tasks"`
	LateTasks           int64              `json:"late_tasks"`
	PendingTasks        int64              `json:"pending_tasks"`
	CompletionRate      float64            `json:"completion_rate"`
	OnTimeRate          float64            `json:"on_time_rate"`
	AverageCompletionTime float64          `json:"average_completion_time_hours"`
	LastCompletedTask   *time.Time         `json:"last_completed_task,omitempty"`
	RecentTasks         []RecentTaskItem   `json:"recent_tasks"`
}

// RecentTaskItem representa uma tarefa recente
type RecentTaskItem struct {
	ID          primitive.ObjectID `json:"id"`
	Title       string             `json:"title"`
	Status      string             `json:"status"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
	Priority    string             `json:"priority"`
}

// CreateReviewRequest representa o request para criar avaliação
type CreateReviewRequest struct {
	UserID   primitive.ObjectID `json:"user_id" binding:"required"`
	Rating   int                `json:"rating" binding:"required,min=1,max=5"`
	Comment  string             `json:"comment" binding:"required,min=10"`
	Period   string             `json:"period"` // weekly, monthly, quarterly
}

// ReviewResponse representa uma avaliação de desempenho
type ReviewResponse struct {
	ID          primitive.ObjectID `json:"id"`
	UserID      primitive.ObjectID `json:"user_id"`
	UserName    string             `json:"user_name,omitempty"`
	ReviewedBy  primitive.ObjectID `json:"reviewed_by"`
	ReviewerName string            `json:"reviewer_name,omitempty"`
	Rating      int                `json:"rating"`
	Comment     string             `json:"comment"`
	Period      string             `json:"period"`
	CreatedAt   time.Time          `json:"created_at"`
}

// UserTasksQuery representa parâmetros para listar tarefas de um usuário
type UserTasksQuery struct {
	Status string `form:"status"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}
