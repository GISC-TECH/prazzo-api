package analytics

// OverviewResponse represents SaaS overview metrics
type OverviewResponse struct {
	MRR               float64 `json:"mrr"`
	MRRChange         float64 `json:"mrr_change"`
	ARR               float64 `json:"arr"`
	ActiveUsers       int64   `json:"active_users"`
	ActiveUsersChange float64 `json:"active_users_change"`
	ChurnRate         float64 `json:"churn_rate"`
	ChurnRateChange   float64 `json:"churn_rate_change"`
	TotalCompanies    int64   `json:"total_companies"`
	GrowthRate        float64 `json:"growth_rate"`
	NewSignups        int64   `json:"new_signups"`
	NewSignupsChange  float64 `json:"new_signups_change"`
}

// UsageResponse represents usage statistics per company
type UsageResponse struct {
	CompanyID      string  `json:"company_id"`
	CompanyName    string  `json:"company_name"`
	StorageUsed    int64   `json:"storage_used_mb"`
	TasksCount     int64   `json:"tasks_count"`
	UsersCount     int64   `json:"users_count"`
	UnitsCount     int64   `json:"units_count"`
	StoragePercent float64 `json:"storage_percent"`
}

// UsageDataResponse represents daily usage data for charts
type UsageDataResponse struct {
	Date           string `json:"date"`
	ActiveUsers    int64  `json:"active_users"`
	TasksCreated   int64  `json:"tasks_created"`
	TasksCompleted int64  `json:"tasks_completed"`
}

// RevenueAnalysisResponse represents revenue analytics
type RevenueAnalysisResponse struct {
	MRR            float64         `json:"mrr"`
	ARR            float64         `json:"arr"`
	ChurnRate      float64         `json:"churn_rate"`
	AverageRevenue float64         `json:"average_revenue_per_company"`
	RevenueByPlan  []PlanRevenue   `json:"revenue_by_plan"`
	MonthlyGrowth  []MonthlyGrowth `json:"monthly_growth"`
}

// RevenueDataResponse represents monthly revenue data for charts
type RevenueDataResponse struct {
	Month         string        `json:"month"`
	Revenue       float64       `json:"revenue"`
	PlanBreakdown []PlanRevenue `json:"plan_breakdown"`
}

// PlanRevenue represents revenue grouped by plan
type PlanRevenue struct {
	Plan    string  `json:"plan"`
	Count   int64   `json:"count"`
	Revenue float64 `json:"revenue"`
}

// MonthlyGrowth represents growth metrics per month
type MonthlyGrowth struct {
	Month        string  `json:"month"`
	NewCompanies int64   `json:"new_companies"`
	Churn        int64   `json:"churn"`
	GrowthRate   float64 `json:"growth_rate"`
}
