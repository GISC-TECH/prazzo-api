package analytics

// OverviewResponse representa overview geral de analytics
type OverviewResponse struct {
	TotalTasks            int64   `json:"total_tasks"`
	CompletedTasks        int64   `json:"completed_tasks"`
	PendingTasks          int64   `json:"pending_tasks"`
	OverdueTasks          int64   `json:"overdue_tasks"`
	CompletionRate        float64 `json:"completion_rate"`
	OnTimeRate            float64 `json:"on_time_rate"`
	AverageCompletionTime float64 `json:"average_completion_time"`
	TotalEmployees        int64   `json:"total_employees"`
	ActiveEmployees       int64   `json:"active_employees"`
}

// CompletionRatePoint representa um ponto de dados de conclusão (formato que o frontend espera)
type CompletionRatePoint struct {
	Date      string `json:"date"`
	Completed int64  `json:"completed"`
	Total     int64  `json:"total"`
}

// DelayTrendPoint representa um ponto de dados de atraso (formato que o frontend espera)
type DelayTrendPoint struct {
	Date         string `json:"date"`
	OverdueCount int64  `json:"overdue_count"`
}

// EmployeeRankItem representa um colaborador no ranking (formato que o frontend espera)
type EmployeeRankItem struct {
	UserID         string  `json:"user_id"`
	UserName       string  `json:"user_name"`
	TasksCompleted int64   `json:"tasks_completed"`
	OnTimeRate     float64 `json:"on_time_rate"`
	AverageTime    float64 `json:"average_time"`
}

// AnalyticsQuery representa parâmetros de query para analytics
type AnalyticsQuery struct {
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
	UnitID    string `form:"unit_id"`
	Period    string `form:"period"` // daily, weekly, monthly
	Limit     int    `form:"limit"`  // Para limitar resultados
}
