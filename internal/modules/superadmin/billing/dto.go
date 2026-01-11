package billing

import "time"

// BillingOverviewResponse represents global billing overview
type BillingOverviewResponse struct {
	TotalMRR           float64           `json:"total_mrr"`
	TotalARR           float64           `json:"total_arr"`
	ActiveSubscriptions int64            `json:"active_subscriptions"`
	PendingPayments    int64             `json:"pending_payments"`
	OverduePayments    int64             `json:"overdue_payments"`
	RevenueByMonth     []MonthlyRevenue  `json:"revenue_by_month"`
	RevenueByPlan      []PlanRevenue     `json:"revenue_by_plan"`
	TopPayingCompanies []TopPayingCompany `json:"top_paying_companies"`
}

// MonthlyRevenue represents revenue per month
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}

// PlanRevenue represents revenue per plan
type PlanRevenue struct {
	Plan     string  `json:"plan"`
	Revenue  float64 `json:"revenue"`
	Companies int64  `json:"companies"`
}

// TopPayingCompany represents top paying companies
type TopPayingCompany struct {
	CompanyID     string    `json:"company_id"`
	CompanyName   string    `json:"company_name"`
	Plan          string    `json:"plan"`
	MonthlyPrice  float64   `json:"monthly_price"`
	SubscribedAt  time.Time `json:"subscribed_at"`
}

// InvoiceListQuery represents query for listing invoices
type InvoiceListQuery struct {
	CompanyID string `form:"company_id"`
	Status    string `form:"status"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// InvoiceResponse represents an invoice
type InvoiceResponse struct {
	ID          string    `json:"id"`
	CompanyID   string    `json:"company_id"`
	CompanyName string    `json:"company_name"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"`
	DueDate     time.Time `json:"due_date"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
