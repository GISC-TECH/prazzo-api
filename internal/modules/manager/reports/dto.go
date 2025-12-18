package reports

import "time"

// ReportQuery representa parâmetros para gerar relatórios
type ReportQuery struct {
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
	UnitID    string `form:"unit_id"`
	UserID    string `form:"user_id"`
	Status    string `form:"status"`
	Priority  string `form:"priority"`
}

// TasksReportResponse representa relatório de tarefas
type TasksReportResponse struct {
	Period         string              `json:"period"`
	TotalTasks     int64               `json:"total_tasks"`
	CompletedTasks int64               `json:"completed_tasks"`
	LateTasks      int64               `json:"late_tasks"`
	PendingTasks   int64               `json:"pending_tasks"`
	OverdueTasks   int64               `json:"overdue_tasks"`
	CompletionRate float64             `json:"completion_rate"`
	ByPriority     []PriorityCount     `json:"by_priority"`
	ByStatus       []StatusCount       `json:"by_status"`
	ByUnit         []UnitCount         `json:"by_unit"`
	TopPerformers  []PerformerSummary  `json:"top_performers"`
}

// ComplianceReportResponse representa relatório de compliance
type ComplianceReportResponse struct {
	Period             string  `json:"period"`
	TotalTasks         int64   `json:"total_tasks"`
	OnTimeTasks        int64   `json:"on_time_tasks"`
	LateTasks          int64   `json:"late_tasks"`
	ComplianceRate     float64 `json:"compliance_rate"`
	WithPhotoRequired  int64   `json:"with_photo_required"`
	WithPhotoProvided  int64   `json:"with_photo_provided"`
	PhotoComplianceRate float64 `json:"photo_compliance_rate"`
}

// ExportRequest representa request para exportar relatório
type ExportRequest struct {
	ReportType string `json:"report_type" binding:"required,oneof=tasks compliance"`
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
