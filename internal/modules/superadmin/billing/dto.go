package billing

import "time"

// ============================================
// BILLING OVERVIEW (existing)
// ============================================

// BillingOverviewResponse represents global billing overview
type BillingOverviewResponse struct {
	TotalMRR            float64            `json:"total_mrr"`
	TotalARR            float64            `json:"total_arr"`
	ActiveSubscriptions int64              `json:"active_subscriptions"`
	PendingPayments     int64              `json:"pending_payments"`
	OverduePayments     int64              `json:"overdue_payments"`
	RevenueByMonth      []MonthlyRevenue   `json:"revenue_by_month"`
	RevenueByPlan       []PlanRevenue      `json:"revenue_by_plan"`
	TopPayingCompanies  []TopPayingCompany `json:"top_paying_companies"`
}

// MonthlyRevenue represents revenue per month
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}

// PlanRevenue represents revenue per plan
type PlanRevenue struct {
	Plan      string  `json:"plan"`
	Revenue   float64 `json:"revenue"`
	Companies int64   `json:"companies"`
}

// TopPayingCompany represents top paying companies
type TopPayingCompany struct {
	CompanyID    string    `json:"company_id"`
	CompanyName  string    `json:"company_name"`
	Plan         string    `json:"plan"`
	MonthlyPrice float64   `json:"monthly_price"`
	SubscribedAt time.Time `json:"subscribed_at"`
}

// ============================================
// BILLING STATS
// ============================================

// BillingStatsResponse represents billing statistics
type BillingStatsResponse struct {
	MRR                 float64 `json:"mrr"`
	ARR                 float64 `json:"arr"`
	ChurnRate           float64 `json:"churn_rate"`
	ActiveSubscriptions int64   `json:"active_subscriptions"`
	PendingInvoices     int64   `json:"pending_invoices"`
	OverdueInvoices     int64   `json:"overdue_invoices"`
	TotalRevenue        float64 `json:"total_revenue"`
	AverageTicket       float64 `json:"average_ticket"`
}

// ============================================
// PLANS
// ============================================

// PlanFeature represents a feature in a plan
type PlanFeature struct {
	Name        string `json:"name" bson:"name"`
	Description string `json:"description" bson:"description"`
	Enabled     bool   `json:"enabled" bson:"enabled"`
}

// PlanLimits represents resource limits for a plan
type PlanLimits struct {
	MaxUsers      int `json:"max_users" bson:"max_users"`
	MaxUnits      int `json:"max_units" bson:"max_units"`
	MaxTasks      int `json:"max_tasks" bson:"max_tasks"`
	MaxStorage    int `json:"max_storage_gb" bson:"max_storage_gb"`
	MaxApiCalls   int `json:"max_api_calls" bson:"max_api_calls"`
}

// PlanResponse represents a billing plan
type PlanResponse struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Price       float64       `json:"price"`
	Currency    string        `json:"currency"`
	Interval    string        `json:"interval"` // monthly, yearly
	Features    []PlanFeature `json:"features"`
	Limits      PlanLimits    `json:"limits"`
	Status      string        `json:"status"` // active, inactive, deprecated
	IsPopular   bool          `json:"is_popular"`
	TrialDays   int           `json:"trial_days"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// CreatePlanRequest represents request to create a plan
type CreatePlanRequest struct {
	Name        string        `json:"name" binding:"required"`
	Description string        `json:"description"`
	Price       float64       `json:"price" binding:"required,gte=0"`
	Currency    string        `json:"currency" binding:"required"`
	Interval    string        `json:"interval" binding:"required,oneof=monthly yearly"`
	Features    []PlanFeature `json:"features"`
	Limits      PlanLimits    `json:"limits"`
	IsPopular   bool          `json:"is_popular"`
	TrialDays   int           `json:"trial_days"`
}

// UpdatePlanRequest represents request to update a plan
type UpdatePlanRequest struct {
	Name        *string        `json:"name"`
	Description *string        `json:"description"`
	Price       *float64       `json:"price"`
	Currency    *string        `json:"currency"`
	Interval    *string        `json:"interval"`
	Features    *[]PlanFeature `json:"features"`
	Limits      *PlanLimits    `json:"limits"`
	Status      *string        `json:"status"`
	IsPopular   *bool          `json:"is_popular"`
	TrialDays   *int           `json:"trial_days"`
}

// PlanListQuery represents query for listing plans
type PlanListQuery struct {
	Status string `form:"status"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

// ============================================
// SUBSCRIPTIONS
// ============================================

// SubscriptionResponse represents a company subscription
type SubscriptionResponse struct {
	ID              string     `json:"id"`
	CompanyID       string     `json:"company_id"`
	CompanyName     string     `json:"company_name"`
	PlanID          string     `json:"plan_id"`
	PlanName        string     `json:"plan_name"`
	Status          string     `json:"status"` // active, canceled, past_due, trialing, paused
	StartDate       time.Time  `json:"start_date"`
	EndDate         *time.Time `json:"end_date,omitempty"`
	TrialEndDate    *time.Time `json:"trial_end_date,omitempty"`
	CurrentPeriodStart time.Time `json:"current_period_start"`
	CurrentPeriodEnd   time.Time `json:"current_period_end"`
	CanceledAt      *time.Time `json:"canceled_at,omitempty"`
	CancelReason    string     `json:"cancel_reason,omitempty"`
	PaymentMethod   string     `json:"payment_method"`
	AutoRenew       bool       `json:"auto_renew"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CreateSubscriptionRequest represents request to create a subscription
type CreateSubscriptionRequest struct {
	CompanyID     string `json:"company_id" binding:"required"`
	PlanID        string `json:"plan_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
	StartTrial    bool   `json:"start_trial"`
	AutoRenew     bool   `json:"auto_renew"`
}

// UpdateSubscriptionRequest represents request to update a subscription
type UpdateSubscriptionRequest struct {
	PlanID        *string `json:"plan_id"`
	PaymentMethod *string `json:"payment_method"`
	AutoRenew     *bool   `json:"auto_renew"`
	Status        *string `json:"status"`
}

// CancelSubscriptionRequest represents request to cancel a subscription
type CancelSubscriptionRequest struct {
	Reason      string `json:"reason"`
	Immediate   bool   `json:"immediate"` // Cancel immediately or at period end
}

// UpgradeSubscriptionRequest represents request to upgrade/downgrade a subscription
type UpgradeSubscriptionRequest struct {
	NewPlanID string `json:"new_plan_id" binding:"required"`
	Prorate   bool   `json:"prorate"`
}

// SubscriptionListQuery represents query for listing subscriptions
type SubscriptionListQuery struct {
	CompanyID string `form:"company_id"`
	PlanID    string `form:"plan_id"`
	Status    string `form:"status"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// ============================================
// INVOICES
// ============================================

// InvoiceItem represents an item in an invoice
type InvoiceItem struct {
	Description string  `json:"description" bson:"description"`
	Quantity    int     `json:"quantity" bson:"quantity"`
	UnitPrice   float64 `json:"unit_price" bson:"unit_price"`
	Total       float64 `json:"total" bson:"total"`
}

// InvoiceResponse represents an invoice
type InvoiceResponse struct {
	ID             string        `json:"id"`
	InvoiceNumber  string        `json:"invoice_number"`
	CompanyID      string        `json:"company_id"`
	CompanyName    string        `json:"company_name"`
	SubscriptionID string        `json:"subscription_id"`
	Amount         float64       `json:"amount"`
	Tax            float64       `json:"tax"`
	Total          float64       `json:"total"`
	Currency       string        `json:"currency"`
	Status         string        `json:"status"` // draft, pending, paid, overdue, canceled, refunded
	DueDate        time.Time     `json:"due_date"`
	PaidAt         *time.Time    `json:"paid_at,omitempty"`
	Items          []InvoiceItem `json:"items"`
	Notes          string        `json:"notes,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// InvoiceListQuery represents query for listing invoices
type InvoiceListQuery struct {
	CompanyID      string `form:"company_id"`
	SubscriptionID string `form:"subscription_id"`
	Status         string `form:"status"`
	StartDate      string `form:"start_date"`
	EndDate        string `form:"end_date"`
	Page           int    `form:"page"`
	Limit          int    `form:"limit"`
}

// GenerateInvoiceRequest represents request to generate an invoice
type GenerateInvoiceRequest struct {
	CompanyID      string        `json:"company_id" binding:"required"`
	SubscriptionID string        `json:"subscription_id"`
	Items          []InvoiceItem `json:"items" binding:"required,min=1"`
	DueDate        string        `json:"due_date" binding:"required"`
	Tax            float64       `json:"tax"`
	Notes          string        `json:"notes"`
}

// MarkInvoicePaidRequest represents request to mark invoice as paid
type MarkInvoicePaidRequest struct {
	PaymentMethod string  `json:"payment_method" binding:"required"`
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Notes         string  `json:"notes"`
}

// ============================================
// PAYMENTS
// ============================================

// PaymentResponse represents a payment
type PaymentResponse struct {
	ID            string     `json:"id"`
	InvoiceID     string     `json:"invoice_id"`
	InvoiceNumber string     `json:"invoice_number"`
	CompanyID     string     `json:"company_id"`
	CompanyName   string     `json:"company_name"`
	Amount        float64    `json:"amount"`
	Currency      string     `json:"currency"`
	Method        string     `json:"method"` // credit_card, bank_transfer, pix, boleto
	Status        string     `json:"status"` // pending, processing, completed, failed, refunded
	TransactionID string     `json:"transaction_id,omitempty"`
	FailureReason string     `json:"failure_reason,omitempty"`
	RefundedAt    *time.Time `json:"refunded_at,omitempty"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ProcessPaymentRequest represents request to process a payment
type ProcessPaymentRequest struct {
	InvoiceID     string  `json:"invoice_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Method        string  `json:"method" binding:"required"`
	TransactionID string  `json:"transaction_id"`
}

// PaymentListQuery represents query for listing payments
type PaymentListQuery struct {
	CompanyID string `form:"company_id"`
	InvoiceID string `form:"invoice_id"`
	Status    string `form:"status"`
	Method    string `form:"method"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// ============================================
// REVENUE REPORT
// ============================================

// RevenueReportQuery represents query for revenue report
type RevenueReportQuery struct {
	StartDate   string `form:"start_date"`
	EndDate     string `form:"end_date"`
	GroupBy     string `form:"group_by"` // day, week, month
	IncludeTax  bool   `form:"include_tax"`
}

// RevenueReportResponse represents revenue report
type RevenueReportResponse struct {
	Period           string               `json:"period"`
	TotalRevenue     float64              `json:"total_revenue"`
	TotalTax         float64              `json:"total_tax"`
	NetRevenue       float64              `json:"net_revenue"`
	InvoicesCount    int64                `json:"invoices_count"`
	PaymentsCount    int64                `json:"payments_count"`
	AverageInvoice   float64              `json:"average_invoice"`
	RevenueByPlan    []PlanRevenue        `json:"revenue_by_plan"`
	RevenueByMonth   []MonthlyRevenue     `json:"revenue_by_month"`
	RevenueByMethod  []PaymentMethodStat  `json:"revenue_by_method"`
	TopCompanies     []TopPayingCompany   `json:"top_companies"`
}

// PaymentMethodStat represents revenue by payment method
type PaymentMethodStat struct {
	Method  string  `json:"method"`
	Amount  float64 `json:"amount"`
	Count   int64   `json:"count"`
	Percent float64 `json:"percent"`
}
