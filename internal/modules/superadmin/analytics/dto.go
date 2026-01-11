package analytics

import "time"

// AnalyticsOverviewResponse represents global analytics overview
type AnalyticsOverviewResponse struct {
	TotalCompanies    int64              `json:"total_companies"`
	TotalUsers        int64              `json:"total_users"`
	TotalTasks        int64              `json:"total_tasks"`
	CompletionRate    float64            `json:"completion_rate"`
	ActiveUsersToday  int64              `json:"active_users_today"`
	TasksCreatedToday int64              `json:"tasks_created_today"`
	GrowthMetrics     GrowthMetrics      `json:"growth_metrics"`
	UsageByCompany    []CompanyUsageDTO  `json:"usage_by_company"`
	TasksByStatus     []TaskStatusDTO    `json:"tasks_by_status"`
	UserActivity      []UserActivityDTO  `json:"user_activity"`
}

// GrowthMetrics represents growth metrics
type GrowthMetrics struct {
	CompaniesGrowth float64 `json:"companies_growth"` // Percentage
	UsersGrowth     float64 `json:"users_growth"`     // Percentage
	TasksGrowth     float64 `json:"tasks_growth"`     // Percentage
	RevenueGrowth   float64 `json:"revenue_growth"`   // Percentage
}

// CompanyUsageDTO represents usage metrics per company
type CompanyUsageDTO struct {
	CompanyID      string  `json:"company_id"`
	CompanyName    string  `json:"company_name"`
	UsersCount     int64   `json:"users_count"`
	TasksCount     int64   `json:"tasks_count"`
	CompletionRate float64 `json:"completion_rate"`
}

// TaskStatusDTO represents task count by status
type TaskStatusDTO struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// UserActivityDTO represents user activity metrics
type UserActivityDTO struct {
	Date        time.Time `json:"date"`
	ActiveUsers int64     `json:"active_users"`
	NewUsers    int64     `json:"new_users"`
}
