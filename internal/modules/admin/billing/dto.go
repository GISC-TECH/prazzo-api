package billing

import "time"

// InvoiceListQuery represents query parameters for listing invoices
type InvoiceListQuery struct {
	CompanyID string `form:"company_id"`
	Status    string `form:"status"`
	Month     int    `form:"month"`
	Year      int    `form:"year"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// InvoiceResponse represents an invoice in list view
type InvoiceResponse struct {
	ID          string    `json:"id"`
	CompanyID   string    `json:"company_id"`
	CompanyName string    `json:"company_name"`
	InvoiceNumber string  `json:"invoice_number"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"`
	DueDate     time.Time `json:"due_date"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// InvoiceDetailResponse represents detailed invoice information
type InvoiceDetailResponse struct {
	ID            string         `json:"id"`
	CompanyID     string         `json:"company_id"`
	CompanyName   string         `json:"company_name"`
	InvoiceNumber string         `json:"invoice_number"`
	Amount        float64        `json:"amount"`
	Tax           float64        `json:"tax"`
	Total         float64        `json:"total"`
	Status        string         `json:"status"`
	Items         []InvoiceItem  `json:"items"`
	DueDate       time.Time      `json:"due_date"`
	PaidAt        *time.Time     `json:"paid_at,omitempty"`
	PaymentMethod string         `json:"payment_method"`
	Notes         string         `json:"notes"`
	CreatedAt     time.Time      `json:"created_at"`
}

// InvoiceItem represents an item in an invoice
type InvoiceItem struct {
	Description string  `json:"description" bson:"description"`
	Quantity    int     `json:"quantity" bson:"quantity"`
	UnitPrice   float64 `json:"unit_price" bson:"unit_price"`
	Total       float64 `json:"total" bson:"total"`
}

// BillingStatsResponse represents billing statistics
type BillingStatsResponse struct {
	TotalInvoices    int64   `json:"total_invoices"`
	PaidInvoices     int64   `json:"paid_invoices"`
	PendingInvoices  int64   `json:"pending_invoices"`
	OverdueInvoices  int64   `json:"overdue_invoices"`
	TotalRevenue     float64 `json:"total_revenue"`
	PendingRevenue   float64 `json:"pending_revenue"`
	MonthlyRevenue   []MonthlyRevenue `json:"monthly_revenue"`
}

// MonthlyRevenue represents revenue per month
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
	Count   int64   `json:"count"`
}
