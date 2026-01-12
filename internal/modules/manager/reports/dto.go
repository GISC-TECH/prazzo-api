package reports

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ReportType define os tipos de relatorio disponiveis
type ReportType string

const (
	ReportTypeTasks      ReportType = "tasks"
	ReportTypeExtensions ReportType = "extensions"
	ReportTypeUsers      ReportType = "users"
	ReportTypeAnalytics  ReportType = "analytics"
	ReportTypeCompliance ReportType = "compliance"
)

// ReportFormat define os formatos de exportacao
type ReportFormat string

const (
	FormatPDF   ReportFormat = "pdf"
	FormatExcel ReportFormat = "excel"
)

// ReportQuery representa parâmetros para gerar relatórios
type ReportQuery struct {
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
	UnitID    string `form:"unit_id"`
	UserID    string `form:"user_id"`
	Status    string `form:"status"`
	Priority  string `form:"priority"`
}

// GenerateReportRequest representa request para gerar relatorio
type GenerateReportRequest struct {
	Type      ReportType             `json:"type" binding:"required"`
	Format    ReportFormat           `json:"format" binding:"required"`
	StartDate string                 `json:"start_date" binding:"required"`
	EndDate   string                 `json:"end_date" binding:"required"`
	Filters   map[string]interface{} `json:"filters,omitempty"`
}

// TasksReportResponse representa relatório de tarefas
type TasksReportResponse struct {
	Period         string             `json:"period"`
	TotalTasks     int64              `json:"total_tasks"`
	CompletedTasks int64              `json:"completed_tasks"`
	LateTasks      int64              `json:"late_tasks"`
	PendingTasks   int64              `json:"pending_tasks"`
	OverdueTasks   int64              `json:"overdue_tasks"`
	CompletionRate float64            `json:"completion_rate"`
	ByPriority     []PriorityCount    `json:"by_priority"`
	ByStatus       []StatusCount      `json:"by_status"`
	ByUnit         []UnitCount        `json:"by_unit"`
	TopPerformers  []PerformerSummary `json:"top_performers"`
}

// ComplianceReportResponse representa relatório de compliance
type ComplianceReportResponse struct {
	Period              string  `json:"period"`
	TotalTasks          int64   `json:"total_tasks"`
	OnTimeTasks         int64   `json:"on_time_tasks"`
	LateTasks           int64   `json:"late_tasks"`
	ComplianceRate      float64 `json:"compliance_rate"`
	WithPhotoRequired   int64   `json:"with_photo_required"`
	WithPhotoProvided   int64   `json:"with_photo_provided"`
	PhotoComplianceRate float64 `json:"photo_compliance_rate"`
}

// ExportRequest representa request para exportar relatório (legacy)
type ExportRequest struct {
	ReportType string `json:"report_type" binding:"required,oneof=tasks compliance extensions users analytics"`
	Format     string `json:"format" binding:"required,oneof=pdf excel"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	UnitID     string `json:"unit_id"`
}

// ExportResponse representa resposta de export
type ExportResponse struct {
	ExportID  string    `json:"export_id"`
	URL       string    `json:"url"`
	Format    string    `json:"format"`
	CreatedAt time.Time `json:"created_at"`
}

// PriorityCount representa contagem por prioridade
type PriorityCount struct {
	Priority string `json:"priority"`
	Count    int64  `json:"count"`
}

// StatusCount representa contagem por status
type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// UnitCount representa contagem por unidade
type UnitCount struct {
	UnitID   string `json:"unit_id"`
	UnitName string `json:"unit_name"`
	Count    int64  `json:"count"`
}

// PerformerSummary representa resumo de desempenho
type PerformerSummary struct {
	UserID         string  `json:"user_id"`
	UserName       string  `json:"user_name"`
	Completed      int64   `json:"completed"`
	CompletionRate float64 `json:"completion_rate"`
}

// TaskReportItem representa uma tarefa no relatorio
type TaskReportItem struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Priority     string     `json:"priority"`
	Status       string     `json:"status"`
	UnitName     string     `json:"unit_name"`
	AssignedTo   string     `json:"assigned_to"`
	DueDate      *time.Time `json:"due_date"`
	CompletedAt  *time.Time `json:"completed_at"`
	IsOverdue    bool       `json:"is_overdue"`
	RequirePhoto bool       `json:"require_photo"`
	HasPhoto     bool       `json:"has_photo"`
}

// ExtensionReportItem representa uma prorrogacao no relatorio
type ExtensionReportItem struct {
	ID            string    `json:"id"`
	TaskTitle     string    `json:"task_title"`
	RequestedBy   string    `json:"requested_by"`
	ApprovedBy    string    `json:"approved_by,omitempty"`
	OriginalDate  time.Time `json:"original_date"`
	NewDate       time.Time `json:"new_date"`
	Reason        string    `json:"reason"`
	Status        string    `json:"status"` // pending, approved, rejected
	RequestedAt   time.Time `json:"requested_at"`
	ProcessedAt   time.Time `json:"processed_at,omitempty"`
	DaysExtended  int       `json:"days_extended"`
}

// UserReportItem representa um usuario no relatorio
type UserReportItem struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	UnitName       string    `json:"unit_name"`
	Status         string    `json:"status"`
	TasksCompleted int64     `json:"tasks_completed"`
	TasksPending   int64     `json:"tasks_pending"`
	ComplianceRate float64   `json:"compliance_rate"`
	LastLoginAt    time.Time `json:"last_login_at,omitempty"`
}

// AnalyticsReportData representa dados para relatorio de analytics
type AnalyticsReportData struct {
	Period              string                   `json:"period"`
	CompanyName         string                   `json:"company_name"`
	TotalTasks          int64                    `json:"total_tasks"`
	CompletedTasks      int64                    `json:"completed_tasks"`
	OverdueTasks        int64                    `json:"overdue_tasks"`
	CompletionRate      float64                  `json:"completion_rate"`
	AvgCompletionTime   float64                  `json:"avg_completion_time_hours"`
	TasksByMonth        []MonthlyCount           `json:"tasks_by_month"`
	TasksByPriority     []PriorityCount          `json:"tasks_by_priority"`
	TasksByUnit         []UnitCount              `json:"tasks_by_unit"`
	TopPerformers       []PerformerSummary       `json:"top_performers"`
	ComplianceTrend     []ComplianceTrendItem    `json:"compliance_trend"`
}

// MonthlyCount representa contagem mensal
type MonthlyCount struct {
	Month     string `json:"month"` // YYYY-MM
	MonthName string `json:"month_name"`
	Count     int64  `json:"count"`
	Completed int64  `json:"completed"`
}

// ComplianceTrendItem representa item de tendencia de compliance
type ComplianceTrendItem struct {
	Date           string  `json:"date"`
	ComplianceRate float64 `json:"compliance_rate"`
}

// TasksReportData dados completos para geracao de relatorio de tarefas
type TasksReportData struct {
	CompanyName string           `json:"company_name"`
	CompanyLogo string           `json:"company_logo"`
	Period      string           `json:"period"`
	StartDate   time.Time        `json:"start_date"`
	EndDate     time.Time        `json:"end_date"`
	Summary     TasksReportResponse `json:"summary"`
	Tasks       []TaskReportItem `json:"tasks"`
	GeneratedAt time.Time        `json:"generated_at"`
	GeneratedBy string           `json:"generated_by"`
}

// ExtensionsReportData dados completos para geracao de relatorio de prorrogacoes
type ExtensionsReportData struct {
	CompanyName     string                `json:"company_name"`
	CompanyLogo     string                `json:"company_logo"`
	Period          string                `json:"period"`
	StartDate       time.Time             `json:"start_date"`
	EndDate         time.Time             `json:"end_date"`
	TotalRequests   int64                 `json:"total_requests"`
	Approved        int64                 `json:"approved"`
	Rejected        int64                 `json:"rejected"`
	Pending         int64                 `json:"pending"`
	ApprovalRate    float64               `json:"approval_rate"`
	AvgDaysExtended float64               `json:"avg_days_extended"`
	Extensions      []ExtensionReportItem `json:"extensions"`
	GeneratedAt     time.Time             `json:"generated_at"`
	GeneratedBy     string                `json:"generated_by"`
}

// UsersReportData dados completos para geracao de relatorio de usuarios
type UsersReportData struct {
	CompanyName   string           `json:"company_name"`
	CompanyLogo   string           `json:"company_logo"`
	Period        string           `json:"period"`
	StartDate     time.Time        `json:"start_date"`
	EndDate       time.Time        `json:"end_date"`
	TotalUsers    int64            `json:"total_users"`
	ActiveUsers   int64            `json:"active_users"`
	InactiveUsers int64            `json:"inactive_users"`
	ByRole        map[string]int64 `json:"by_role"`
	Users         []UserReportItem `json:"users"`
	GeneratedAt   time.Time        `json:"generated_at"`
	GeneratedBy   string           `json:"generated_by"`
}

// ScheduledReport representa um relatorio agendado
type ScheduledReport struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID   primitive.ObjectID `bson:"company_id" json:"company_id"`
	UserID      primitive.ObjectID `bson:"user_id" json:"user_id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	Type        ReportType         `bson:"type" json:"type"`
	Format      ReportFormat       `bson:"format" json:"format"`
	Schedule    string             `bson:"schedule" json:"schedule"` // cron expression
	Recipients  []string           `bson:"recipients" json:"recipients"` // emails
	Filters     map[string]interface{} `bson:"filters,omitempty" json:"filters,omitempty"`
	LastRunAt   *time.Time         `bson:"last_run_at,omitempty" json:"last_run_at,omitempty"`
	NextRunAt   time.Time          `bson:"next_run_at" json:"next_run_at"`
	IsActive    bool               `bson:"is_active" json:"is_active"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// CreateScheduledReportRequest request para criar relatorio agendado
type CreateScheduledReportRequest struct {
	Name        string                 `json:"name" binding:"required,min=3,max=100"`
	Description string                 `json:"description,omitempty"`
	Type        ReportType             `json:"type" binding:"required"`
	Format      ReportFormat           `json:"format" binding:"required"`
	Schedule    string                 `json:"schedule" binding:"required"` // cron expression
	Recipients  []string               `json:"recipients" binding:"required,min=1,dive,email"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
}

// UpdateScheduledReportRequest request para atualizar relatorio agendado
type UpdateScheduledReportRequest struct {
	Name        *string                `json:"name,omitempty"`
	Description *string                `json:"description,omitempty"`
	Schedule    *string                `json:"schedule,omitempty"`
	Recipients  []string               `json:"recipients,omitempty"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
	IsActive    *bool                  `json:"is_active,omitempty"`
}

// ScheduledReportResponse resposta com dados do relatorio agendado
type ScheduledReportResponse struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Type        ReportType             `json:"type"`
	Format      ReportFormat           `json:"format"`
	Schedule    string                 `json:"schedule"`
	Recipients  []string               `json:"recipients"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
	LastRunAt   *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt   time.Time              `json:"next_run_at"`
	IsActive    bool                   `json:"is_active"`
	CreatedAt   time.Time              `json:"created_at"`
}

// ReportTemplate representa um template de relatorio disponivel
type ReportTemplate struct {
	Type        ReportType   `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Formats     []ReportFormat `json:"formats"`
	Filters     []FilterOption `json:"filters"`
}

// FilterOption representa uma opcao de filtro disponivel
type FilterOption struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // text, select, date, number
	Options     []string `json:"options,omitempty"`
	Required    bool     `json:"required"`
}
