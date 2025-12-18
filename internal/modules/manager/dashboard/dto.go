package dashboard

import "go.mongodb.org/mongo-driver/bson/primitive"

// StatsResponse representa as estatísticas do dashboard do gestor
type StatsResponse struct {
	TotalTasks       int64               `json:"total_tasks"`
	ActiveTasks      int64               `json:"active_tasks"`
	CompletedTasks   int64               `json:"completed_tasks"`
	OverdueTasks     int64               `json:"overdue_tasks"`
	PendingTasks     int64               `json:"pending_tasks"`
	TotalUnits       int64               `json:"total_units"`
	TotalEmployees   int64               `json:"total_employees"`
	CompletionRate   float64             `json:"completion_rate"`
	TasksByStatus    []TaskStatusCount   `json:"tasks_by_status"`
	TasksByPriority  []TaskPriorityCount `json:"tasks_by_priority"`
	RecentActivity   []RecentActivity    `json:"recent_activity"`
	PendingExtensions int64              `json:"pending_extensions"`
}

// TaskStatusCount representa contagem de tarefas por status
type TaskStatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// TaskPriorityCount representa contagem de tarefas por prioridade
type TaskPriorityCount struct {
	Priority string `json:"priority"`
	Count    int64  `json:"count"`
}

// RecentActivity representa atividades recentes
type RecentActivity struct {
	ID          primitive.ObjectID `json:"id"`
	Type        string             `json:"type"` // task_completed, task_created, extension_requested
	Description string             `json:"description"`
	UserName    string             `json:"user_name"`
	TaskTitle   string             `json:"task_title,omitempty"`
	CreatedAt   string             `json:"created_at"`
}

// RecentTaskResponse representa uma tarefa recente
type RecentTaskResponse struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	Priority     string `json:"priority"`
	DueDate      string `json:"due_date"`
	DueTime      string `json:"due_time,omitempty"`
	UnitName     string `json:"unit_name"`
	AssignedTo   string `json:"assigned_to,omitempty"`
	CompletedAt  string `json:"completed_at,omitempty"`
}

// TeamPerformanceResponse representa performance de um membro da equipe
type TeamPerformanceResponse struct {
	UserID          string  `json:"user_id"`
	UserName        string  `json:"user_name"`
	UserEmail       string  `json:"user_email"`
	TotalTasks      int64   `json:"total_tasks"`
	CompletedTasks  int64   `json:"completed_tasks"`
	PendingTasks    int64   `json:"pending_tasks"`
	OverdueTasks    int64   `json:"overdue_tasks"`
	CompletionRate  float64 `json:"completion_rate"`
	OnTimeRate      float64 `json:"on_time_rate"`
}
