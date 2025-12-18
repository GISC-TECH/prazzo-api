package companies

import "time"

// CompanyListQuery represents query parameters for listing companies
type CompanyListQuery struct {
	Status string `form:"status"`
	Plan   string `form:"plan"`
	Search string `form:"search"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

// CompanyResponse represents a company in list view
type CompanyResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	CNPJ         string    `json:"cnpj"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	Plan         string    `json:"plan"`
	Status       string    `json:"status"`
	MonthlyPrice float64   `json:"monthly_price"`
	UsersCount   int64     `json:"users_count"`
	UnitsCount   int64     `json:"units_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// CompanyDetailResponse represents detailed company information
type CompanyDetailResponse struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	CNPJ               string                 `json:"cnpj"`
	Email              string                 `json:"email"`
	Phone              string                 `json:"phone"`
	Address            Address                `json:"address"`
	Plan               string                 `json:"plan"`
	Status             string                 `json:"status"`
	MonthlyPrice       float64                `json:"monthly_price"`
	BillingDay         int                    `json:"billing_day"`
	SubscriptionStart  time.Time              `json:"subscription_start"`
	SubscriptionEnd    *time.Time             `json:"subscription_end,omitempty"`
	Limits             CompanyLimits          `json:"limits"`
	Usage              CompanyUsage           `json:"usage"`
	UsersCount         int64                  `json:"users_count"`
	UnitsCount         int64                  `json:"units_count"`
	TasksCount         int64                  `json:"tasks_count"`
	PaymentMethod      PaymentMethod          `json:"payment_method"`
	BillingContact     BillingContact         `json:"billing_contact"`
	Features           []string               `json:"features"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

// CreateCompanyRequest represents request to create a company
type CreateCompanyRequest struct {
	Name              string        `json:"name" binding:"required"`
	CNPJ              string        `json:"cnpj" binding:"required"`
	Email             string        `json:"email" binding:"required,email"`
	Phone             string        `json:"phone" binding:"required"`
	Address           Address       `json:"address" binding:"required"`
	Plan              string        `json:"plan" binding:"required"`
	Status            string        `json:"status"`
	MonthlyPrice      float64       `json:"monthly_price" binding:"required"`
	BillingDay        int           `json:"billing_day" binding:"required,min=1,max=31"`
	SubscriptionStart time.Time     `json:"subscription_start"`
	Limits            CompanyLimits `json:"limits" binding:"required"`
	PaymentMethod     PaymentMethod `json:"payment_method"`
	BillingContact    BillingContact `json:"billing_contact"`
	Features          []string      `json:"features"`
}

// UpdateCompanyRequest represents request to update a company
type UpdateCompanyRequest struct {
	Name              *string        `json:"name"`
	CNPJ              *string        `json:"cnpj"`
	Email             *string        `json:"email"`
	Phone             *string        `json:"phone"`
	Address           *Address       `json:"address"`
	Plan              *string        `json:"plan"`
	Status            *string        `json:"status"`
	MonthlyPrice      *float64       `json:"monthly_price"`
	BillingDay        *int           `json:"billing_day"`
	SubscriptionStart *time.Time     `json:"subscription_start"`
	SubscriptionEnd   *time.Time     `json:"subscription_end"`
	Limits            *CompanyLimits `json:"limits"`
	PaymentMethod     *PaymentMethod `json:"payment_method"`
	BillingContact    *BillingContact `json:"billing_contact"`
	Features          []string       `json:"features"`
}

// Address represents company address
type Address struct {
	Street     string `json:"street" bson:"street"`
	Number     string `json:"number" bson:"number"`
	Complement string `json:"complement" bson:"complement"`
	District   string `json:"district" bson:"district"`
	City       string `json:"city" bson:"city"`
	State      string `json:"state" bson:"state"`
	ZipCode    string `json:"zip_code" bson:"zip_code"`
}

// CompanyLimits represents resource limits for a company
type CompanyLimits struct {
	MaxUsers   int   `json:"max_users" bson:"max_users"`
	MaxUnits   int   `json:"max_units" bson:"max_units"`
	MaxTasks   int   `json:"max_tasks" bson:"max_tasks"`
	MaxStorage int64 `json:"max_storage_mb" bson:"max_storage_mb"` // in MB
}

// CompanyUsage represents current resource usage
type CompanyUsage struct {
	CurrentUsers   int   `json:"current_users"`
	CurrentUnits   int   `json:"current_units"`
	CurrentTasks   int   `json:"current_tasks"`
	CurrentStorage int64 `json:"current_storage_mb"` // in MB
}

// PaymentMethod represents payment information
type PaymentMethod struct {
	Type       string `json:"type" bson:"type"` // credit_card, boleto, pix
	LastDigits string `json:"last_digits,omitempty" bson:"last_digits,omitempty"`
	CardBrand  string `json:"card_brand,omitempty" bson:"card_brand,omitempty"`
}

// BillingContact represents billing contact information
type BillingContact struct {
	Name  string `json:"name" bson:"name"`
	Email string `json:"email" bson:"email"`
	Phone string `json:"phone" bson:"phone"`
}
