package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Company representa uma empresa cadastrada no sistema
type Company struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Dados da empresa
	Name      string `bson:"name" json:"name"`
	TradeName string `bson:"trade_name,omitempty" json:"trade_name,omitempty"`
	CNPJ      string `bson:"cnpj" json:"cnpj"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
	Website   string `bson:"website,omitempty" json:"website,omitempty"`
	Logo      string `bson:"logo,omitempty" json:"logo,omitempty"`

	// Endereço
	Address string `bson:"address,omitempty" json:"address,omitempty"`
	City    string `bson:"city,omitempty" json:"city,omitempty"`
	State   string `bson:"state,omitempty" json:"state,omitempty"`
	ZipCode string `bson:"zip_code,omitempty" json:"zip_code,omitempty"`
	Country string `bson:"country" json:"country"`

	// Plano e limites
	Plan         string `bson:"plan" json:"plan"` // basic, pro, enterprise
	MaxUsers     int    `bson:"max_users" json:"max_users"`
	MaxUnits     int    `bson:"max_units" json:"max_units"`
	MaxTasks     int    `bson:"max_tasks" json:"max_tasks"`
	MaxStorageMB int    `bson:"max_storage_mb" json:"max_storage_mb"`

	// Status e billing
	Status             string     `bson:"status" json:"status"`                           // active, suspended, trial, cancelled
	SubscriptionStatus string     `bson:"subscription_status" json:"subscription_status"` // trial, active, past_due, cancelled
	TrialEndsAt        *time.Time `bson:"trial_ends_at,omitempty" json:"trial_ends_at,omitempty"`
	NextBillingDate    *time.Time `bson:"next_billing_date,omitempty" json:"next_billing_date,omitempty"`
	MonthlyPrice       float64    `bson:"monthly_price" json:"monthly_price"`
}

// CollectionName retorna o nome da collection
func (Company) CollectionName() string {
	return "companies"
}

// IsActive verifica se a empresa está ativa
func (c *Company) IsActive() bool {
	return c.Status == "active"
}

// IsInTrial verifica se a empresa está em trial
func (c *Company) IsInTrial() bool {
	return c.SubscriptionStatus == "trial"
}

// IsPlanActive verifica se o plano está ativo
func (c *Company) IsPlanActive() bool {
	return c.SubscriptionStatus == "active" || c.SubscriptionStatus == "trial"
}

// IsDeleted verifica se foi deletado (soft delete)
func (c *Company) IsDeleted() bool {
	return c.DeletedAt != nil
}
