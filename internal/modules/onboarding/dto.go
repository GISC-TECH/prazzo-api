package onboarding

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ===============================================
// REQUEST DTOs
// ===============================================

// CompanyRegistrationRequest representa a requisicao de registro de empresa
type CompanyRegistrationRequest struct {
	CompanyName   string `json:"company_name" binding:"required,min=2,max=100"`
	AdminName     string `json:"admin_name" binding:"required,min=2,max=100"`
	AdminEmail    string `json:"admin_email" binding:"required,email"`
	AdminPassword string `json:"admin_password" binding:"required,min=8"`
	Phone         string `json:"phone" binding:"required,min=10,max=20"`
	PlanID        string `json:"plan_id" binding:"required"`
}

// ActivationRequest representa a requisicao de ativacao pos-trial
type ActivationRequest struct {
	CompanyID     string       `json:"company_id" binding:"required"`
	PaymentMethod string       `json:"payment_method" binding:"required,oneof=credit_card boleto pix"`
	BillingInfo   *BillingInfo `json:"billing_info" binding:"required"`
}

// BillingInfo contem informacoes de cobranca
type BillingInfo struct {
	FullName       string `json:"full_name" binding:"required"`
	Document       string `json:"document" binding:"required"`         // CPF ou CNPJ
	DocumentType   string `json:"document_type" binding:"required"`    // cpf ou cnpj
	Email          string `json:"email" binding:"required,email"`
	Phone          string `json:"phone" binding:"required"`
	Address        string `json:"address" binding:"required"`
	City           string `json:"city" binding:"required"`
	State          string `json:"state" binding:"required"`
	ZipCode        string `json:"zip_code" binding:"required"`
	CardToken      string `json:"card_token,omitempty"`                // Token do cartao (se payment_method = credit_card)
	CardLastDigits string `json:"card_last_digits,omitempty"`
	CardBrand      string `json:"card_brand,omitempty"`
}

// ExtendTrialRequest representa a requisicao de extensao de trial
type ExtendTrialRequest struct {
	Days   int    `json:"days" binding:"required,min=1,max=30"`
	Reason string `json:"reason" binding:"required,min=10,max=500"`
}

// CompleteStepRequest representa a requisicao de conclusao de step
type CompleteStepRequest struct {
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ===============================================
// RESPONSE DTOs
// ===============================================

// CompanyRegistrationResponse representa a resposta de registro de empresa
type CompanyRegistrationResponse struct {
	CompanyID      string    `json:"company_id"`
	AdminID        string    `json:"admin_id"`
	SubscriptionID string    `json:"subscription_id"`
	TrialEndsAt    time.Time `json:"trial_ends_at"`
	Token          string    `json:"token"`
	RefreshToken   string    `json:"refresh_token"`
}

// OnboardingProgressResponse representa a resposta de progresso do onboarding
type OnboardingProgressResponse struct {
	CompanyID       string            `json:"company_id"`
	Steps           []OnboardingStep  `json:"steps"`
	PercentComplete int               `json:"percent_complete"`
	StartedAt       time.Time         `json:"started_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
}

// TrialInfoResponse representa informacoes do trial
type TrialInfoResponse struct {
	CompanyID      string    `json:"company_id"`
	CompanyName    string    `json:"company_name"`
	PlanName       string    `json:"plan_name"`
	PlanID         string    `json:"plan_id"`
	TrialEndsAt    time.Time `json:"trial_ends_at"`
	DaysRemaining  int       `json:"days_remaining"`
	IsExpired      bool      `json:"is_expired"`
	IsExpiringSoon bool      `json:"is_expiring_soon"` // Menos de 3 dias
}

// ActivationResponse representa a resposta de ativacao
type ActivationResponse struct {
	CompanyID          string    `json:"company_id"`
	SubscriptionID     string    `json:"subscription_id"`
	Status             string    `json:"status"`
	NextBillingDate    time.Time `json:"next_billing_date"`
	MonthlyPrice       float64   `json:"monthly_price"`
}

// PendingTrialResponse representa um trial pendente (para superadmin)
type PendingTrialResponse struct {
	CompanyID       string    `json:"company_id"`
	CompanyName     string    `json:"company_name"`
	AdminEmail      string    `json:"admin_email"`
	AdminName       string    `json:"admin_name"`
	PlanName        string    `json:"plan_name"`
	TrialEndsAt     time.Time `json:"trial_ends_at"`
	DaysRemaining   int       `json:"days_remaining"`
	UsersCount      int       `json:"users_count"`
	TasksCount      int       `json:"tasks_count"`
	UnitsCount      int       `json:"units_count"`
	CreatedAt       time.Time `json:"created_at"`
}

// ===============================================
// DOMAIN MODELS
// ===============================================

// OnboardingStep representa um passo do onboarding
type OnboardingStep struct {
	StepID      string                 `bson:"step_id" json:"step_id"`
	Name        string                 `bson:"name" json:"name"`
	Description string                 `bson:"description" json:"description"`
	Order       int                    `bson:"order" json:"order"`
	Completed   bool                   `bson:"completed" json:"completed"`
	CompletedAt *time.Time             `bson:"completed_at,omitempty" json:"completed_at,omitempty"`
	Metadata    map[string]interface{} `bson:"metadata,omitempty" json:"metadata,omitempty"`
}

// OnboardingProgress representa o progresso do onboarding de uma empresa
type OnboardingProgress struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID       primitive.ObjectID `bson:"company_id" json:"company_id"`
	Steps           []OnboardingStep   `bson:"steps" json:"steps"`
	PercentComplete int                `bson:"percent_complete" json:"percent_complete"`
	StartedAt       time.Time          `bson:"started_at" json:"started_at"`
	CompletedAt     *time.Time         `bson:"completed_at,omitempty" json:"completed_at,omitempty"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

// Subscription representa uma assinatura de empresa
type Subscription struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID       primitive.ObjectID `bson:"company_id" json:"company_id"`
	PlanID          string             `bson:"plan_id" json:"plan_id"`
	PlanName        string             `bson:"plan_name" json:"plan_name"`
	Status          string             `bson:"status" json:"status"` // trial, active, past_due, cancelled, suspended
	MonthlyPrice    float64            `bson:"monthly_price" json:"monthly_price"`
	TrialEndsAt     *time.Time         `bson:"trial_ends_at,omitempty" json:"trial_ends_at,omitempty"`
	CurrentPeriodStart *time.Time      `bson:"current_period_start,omitempty" json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *time.Time      `bson:"current_period_end,omitempty" json:"current_period_end,omitempty"`
	NextBillingDate    *time.Time      `bson:"next_billing_date,omitempty" json:"next_billing_date,omitempty"`
	CancelledAt        *time.Time      `bson:"cancelled_at,omitempty" json:"cancelled_at,omitempty"`
	BillingInfo        *BillingInfo    `bson:"billing_info,omitempty" json:"billing_info,omitempty"`
	PaymentMethod      string          `bson:"payment_method,omitempty" json:"payment_method,omitempty"`
	CreatedAt          time.Time       `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time       `bson:"updated_at" json:"updated_at"`
	DeletedAt          *time.Time      `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// Plan representa um plano disponivel
type Plan struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	MonthlyPrice float64 `json:"monthly_price"`
	MaxUsers     int     `json:"max_users"`
	MaxUnits     int     `json:"max_units"`
	MaxTasks     int     `json:"max_tasks"`
	MaxStorageMB int     `json:"max_storage_mb"`
	Features     []string `json:"features"`
}

// TrialExtension representa uma extensao de trial
type TrialExtension struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID   primitive.ObjectID `bson:"company_id" json:"company_id"`
	ExtendedBy  primitive.ObjectID `bson:"extended_by" json:"extended_by"` // SuperAdmin ID
	Days        int                `bson:"days" json:"days"`
	Reason      string             `bson:"reason" json:"reason"`
	OldEndDate  time.Time          `bson:"old_end_date" json:"old_end_date"`
	NewEndDate  time.Time          `bson:"new_end_date" json:"new_end_date"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}

// CollectionName retorna o nome da collection para OnboardingProgress
func (OnboardingProgress) CollectionName() string {
	return "onboarding_progress"
}

// CollectionName retorna o nome da collection para Subscription
func (Subscription) CollectionName() string {
	return "subscriptions"
}

// CollectionName retorna o nome da collection para TrialExtension
func (TrialExtension) CollectionName() string {
	return "trial_extensions"
}
