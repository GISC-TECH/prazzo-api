package dashboard

import "time"

// DashboardStatsResponse represents SaaS-level statistics
type DashboardStatsResponse struct {
	TotalCompanies    int64                `json:"total_companies"`
	ActiveCompanies   int64                `json:"active_companies"`
	InactiveCompanies int64                `json:"inactive_companies"`
	TotalUsers        int64                `json:"total_users"`
	ActiveUsers       int64                `json:"active_users"`
	TotalRevenue      float64              `json:"total_revenue"`
	MRR               float64              `json:"mrr"` // Monthly Recurring Revenue
	NewCompaniesMonth int64                `json:"new_companies_month"`
	NewUsersMonth     int64                `json:"new_users_month"`
	CompaniesByPlan   []CompanyPlanStats   `json:"companies_by_plan"`
	CompaniesByStatus []CompanyStatusStats `json:"companies_by_status"`
	RevenueByMonth    []MonthlyRevenue     `json:"revenue_by_month"`
	TopCompanies      []TopCompany         `json:"top_companies"`
	SystemHealth      SystemHealth         `json:"system_health"`
}

// CompanyPlanStats represents company count by plan
type CompanyPlanStats struct {
	Plan  string `json:"plan"`
	Count int64  `json:"count"`
}

// CompanyStatusStats represents company count by status
type CompanyStatusStats struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// MonthlyRevenue represents revenue per month
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
	Count   int64   `json:"count"`
}

// TopCompany represents top companies by revenue
type TopCompany struct {
	CompanyID   string  `json:"company_id"`
	CompanyName string  `json:"company_name"`
	Plan        string  `json:"plan"`
	Revenue     float64 `json:"revenue"`
	Users       int64   `json:"users"`
}

// SystemHealth represents system health metrics
type SystemHealth struct {
	DatabaseStatus string    `json:"database_status"`
	APIStatus      string    `json:"api_status"`
	StorageUsed    int64     `json:"storage_used_mb"`
	LastBackup     time.Time `json:"last_backup"`
}
