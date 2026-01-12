package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"prazzo-api/internal/core/domain"
	"prazzo-api/internal/infrastructure/database"
	"prazzo-api/internal/shared/utils"
	"prazzo-api/pkg/config"
	"prazzo-api/pkg/logger"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// ============================================
// BILLING MODELS (local definitions for seed)
// ============================================

type PlanFeature struct {
	Name        string `bson:"name"`
	Description string `bson:"description"`
	Enabled     bool   `bson:"enabled"`
}

type PlanLimits struct {
	MaxUsers    int `bson:"max_users"`
	MaxUnits    int `bson:"max_units"`
	MaxTasks    int `bson:"max_tasks"`
	MaxStorage  int `bson:"max_storage_gb"`
	MaxApiCalls int `bson:"max_api_calls"`
}

type Plan struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name"`
	Description string             `bson:"description"`
	Price       float64            `bson:"price"`
	Currency    string             `bson:"currency"`
	Interval    string             `bson:"interval"`
	Features    []PlanFeature      `bson:"features"`
	Limits      PlanLimits         `bson:"limits"`
	Status      string             `bson:"status"`
	IsPopular   bool               `bson:"is_popular"`
	TrialDays   int                `bson:"trial_days"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
}

type Subscription struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID          primitive.ObjectID `bson:"company_id"`
	PlanID             primitive.ObjectID `bson:"plan_id"`
	Status             string             `bson:"status"`
	StartDate          time.Time          `bson:"start_date"`
	EndDate            *time.Time         `bson:"end_date,omitempty"`
	TrialEndDate       *time.Time         `bson:"trial_end_date,omitempty"`
	CurrentPeriodStart time.Time          `bson:"current_period_start"`
	CurrentPeriodEnd   time.Time          `bson:"current_period_end"`
	CanceledAt         *time.Time         `bson:"canceled_at,omitempty"`
	CancelReason       string             `bson:"cancel_reason,omitempty"`
	PaymentMethod      string             `bson:"payment_method"`
	AutoRenew          bool               `bson:"auto_renew"`
	CreatedAt          time.Time          `bson:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at"`
	DeletedAt          *time.Time         `bson:"deleted_at,omitempty"`
}

type InvoiceItem struct {
	Description string  `bson:"description"`
	Quantity    int     `bson:"quantity"`
	UnitPrice   float64 `bson:"unit_price"`
	Total       float64 `bson:"total"`
}

type BillingInvoice struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	InvoiceNumber  string             `bson:"invoice_number"`
	CompanyID      primitive.ObjectID `bson:"company_id"`
	SubscriptionID primitive.ObjectID `bson:"subscription_id,omitempty"`
	Amount         float64            `bson:"amount"`
	Tax            float64            `bson:"tax"`
	Total          float64            `bson:"total"`
	Currency       string             `bson:"currency"`
	Status         string             `bson:"status"`
	DueDate        time.Time          `bson:"due_date"`
	PaidAt         *time.Time         `bson:"paid_at,omitempty"`
	Items          []InvoiceItem      `bson:"items"`
	Notes          string             `bson:"notes,omitempty"`
	CreatedAt      time.Time          `bson:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at"`
	DeletedAt      *time.Time         `bson:"deleted_at,omitempty"`
}

type Payment struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	InvoiceID     primitive.ObjectID `bson:"invoice_id"`
	CompanyID     primitive.ObjectID `bson:"company_id"`
	Amount        float64            `bson:"amount"`
	Currency      string             `bson:"currency"`
	Method        string             `bson:"method"`
	Status        string             `bson:"status"`
	TransactionID string             `bson:"transaction_id,omitempty"`
	FailureReason string             `bson:"failure_reason,omitempty"`
	RefundedAt    *time.Time         `bson:"refunded_at,omitempty"`
	ProcessedAt   *time.Time         `bson:"processed_at,omitempty"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
	DeletedAt     *time.Time         `bson:"deleted_at,omitempty"`
}

type Webhook struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID   primitive.ObjectID `bson:"company_id"`
	Name        string             `bson:"name"`
	URL         string             `bson:"url"`
	Secret      string             `bson:"secret"`
	Events      []string           `bson:"events"`
	IsActive    bool               `bson:"is_active"`
	LastTrigger *time.Time         `bson:"last_trigger,omitempty"`
	FailCount   int                `bson:"fail_count"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
}

type APIKey struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID   primitive.ObjectID `bson:"company_id"`
	Name        string             `bson:"name"`
	Key         string             `bson:"key"`
	Prefix      string             `bson:"prefix"`
	Permissions []string           `bson:"permissions"`
	IsActive    bool               `bson:"is_active"`
	LastUsedAt  *time.Time         `bson:"last_used_at,omitempty"`
	ExpiresAt   *time.Time         `bson:"expires_at,omitempty"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
}

// ============================================
// GLOBALS
// ============================================

var (
	db  *mongo.Database
	ctx context.Context

	// Plans
	starterPlan      Plan
	professionalPlan Plan
	enterprisePlan   Plan

	// Companies
	techSolutions domain.Company
	industriaABC  domain.Company
	startupXYZ    domain.Company

	// Units
	techSPUnit     domain.Unit
	techRJUnit     domain.Unit
	techBHUnit     domain.Unit
	indMatrizUnit  domain.Unit
	indFilialUnit  domain.Unit
	startupHQUnit  domain.Unit

	// Users
	superAdmin       domain.User
	techGestor       domain.User
	techManagerSP    domain.User
	techManagerRJ    domain.User
	techEmployees    []domain.User
	indGestor        domain.User
	indManager       domain.User
	indEmployees     []domain.User
	startupGestor    domain.User
	startupEmployees []domain.User

	// Subscriptions
	techSubscription    Subscription
	indSubscription     Subscription
	startupSubscription Subscription
)

func main() {
	// Parse flags
	reset := flag.Bool("reset", false, "Drop all collections before seeding")
	flag.Parse()

	// Load config
	cfg := config.Load()

	// Initialize logger
	logger.Init("info", "text")
	logger.Info("===========================================")
	logger.Info("       PRAZZO - DATABASE SEED SCRIPT       ")
	logger.Info("===========================================")
	logger.Info("")

	// Connect to MongoDB
	var err error
	db, err = database.Connect(cfg.Mongo)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.Close()

	ctx = context.Background()

	// Reset if requested
	if *reset {
		logger.Info("[RESET] Dropping all collections...")
		dropAllCollections()
		logger.Info("[RESET] All collections dropped!")
		logger.Info("")
	}

	// Run seeders
	logger.Info("[1/12] Seeding Plans...")
	seedPlans()

	logger.Info("[2/12] Seeding Companies...")
	seedCompanies()

	logger.Info("[3/12] Seeding Units...")
	seedUnits()

	logger.Info("[4/12] Seeding Users...")
	seedUsers()

	logger.Info("[5/12] Seeding Subscriptions...")
	seedSubscriptions()

	logger.Info("[6/12] Seeding Tasks...")
	seedTasks()

	logger.Info("[7/12] Seeding Task Executions...")
	seedTaskExecutions()

	logger.Info("[8/12] Seeding Invoices...")
	seedInvoices()

	logger.Info("[9/12] Seeding Payments...")
	seedPayments()

	logger.Info("[10/12] Seeding Notifications...")
	seedNotifications()

	logger.Info("[11/12] Seeding Webhooks & API Keys...")
	seedWebhooksAndAPIKeys()

	logger.Info("[12/12] Seeding Audit Logs...")
	seedAuditLogs()

	// Summary
	printSummary()
}

func dropAllCollections() {
	collections := []string{
		"companies", "units", "users", "tasks", "task_executions", "task_photos",
		"notifications", "audit_logs", "invoices", "plans", "subscriptions",
		"payments", "webhooks", "api_keys", "password_reset_tokens",
	}
	for _, col := range collections {
		if err := db.Collection(col).Drop(ctx); err != nil {
			// Ignore error if collection doesn't exist
			logger.Warnf("  Warning: Could not drop %s: %v", col, err)
		}
	}
}

// ============================================
// SEED PLANS
// ============================================

func seedPlans() {
	now := time.Now()

	starterPlan = Plan{
		ID:          primitive.NewObjectID(),
		Name:        "Starter",
		Description: "Ideal para pequenas equipes que estao comecando",
		Price:       99.00,
		Currency:    "BRL",
		Interval:    "monthly",
		Features: []PlanFeature{
			{Name: "Gestao de Tarefas", Description: "Crie e gerencie tarefas", Enabled: true},
			{Name: "Ate 10 usuarios", Description: "Limite de usuarios", Enabled: true},
			{Name: "1 unidade", Description: "Limite de unidades", Enabled: true},
			{Name: "Suporte por email", Description: "Atendimento em ate 48h", Enabled: true},
			{Name: "Relatorios basicos", Description: "Relatorios simples", Enabled: true},
			{Name: "API Access", Description: "Acesso via API", Enabled: false},
			{Name: "Webhooks", Description: "Integracoes via webhook", Enabled: false},
		},
		Limits: PlanLimits{
			MaxUsers:    10,
			MaxUnits:    1,
			MaxTasks:    100,
			MaxStorage:  500,
			MaxApiCalls: 0,
		},
		Status:    "active",
		IsPopular: false,
		TrialDays: 14,
		CreatedAt: now,
		UpdatedAt: now,
	}

	professionalPlan = Plan{
		ID:          primitive.NewObjectID(),
		Name:        "Professional",
		Description: "Para empresas em crescimento",
		Price:       299.00,
		Currency:    "BRL",
		Interval:    "monthly",
		Features: []PlanFeature{
			{Name: "Gestao de Tarefas", Description: "Crie e gerencie tarefas", Enabled: true},
			{Name: "Ate 50 usuarios", Description: "Limite de usuarios", Enabled: true},
			{Name: "Ate 5 unidades", Description: "Limite de unidades", Enabled: true},
			{Name: "Suporte prioritario", Description: "Atendimento em ate 24h", Enabled: true},
			{Name: "Relatorios avancados", Description: "Analytics completo", Enabled: true},
			{Name: "API Access", Description: "Acesso via API", Enabled: true},
			{Name: "Webhooks", Description: "Integracoes via webhook", Enabled: true},
			{Name: "Exportacao de dados", Description: "Excel, PDF, CSV", Enabled: true},
		},
		Limits: PlanLimits{
			MaxUsers:    50,
			MaxUnits:    5,
			MaxTasks:    1000,
			MaxStorage:  5000,
			MaxApiCalls: 10000,
		},
		Status:    "active",
		IsPopular: true,
		TrialDays: 14,
		CreatedAt: now,
		UpdatedAt: now,
	}

	enterprisePlan = Plan{
		ID:          primitive.NewObjectID(),
		Name:        "Enterprise",
		Description: "Solucao completa para grandes empresas",
		Price:       999.00,
		Currency:    "BRL",
		Interval:    "monthly",
		Features: []PlanFeature{
			{Name: "Gestao de Tarefas", Description: "Crie e gerencie tarefas", Enabled: true},
			{Name: "Usuarios ilimitados", Description: "Sem limite de usuarios", Enabled: true},
			{Name: "Unidades ilimitadas", Description: "Sem limite de unidades", Enabled: true},
			{Name: "Suporte 24/7", Description: "Atendimento dedicado", Enabled: true},
			{Name: "Relatorios avancados", Description: "Analytics completo", Enabled: true},
			{Name: "API Access", Description: "Acesso via API", Enabled: true},
			{Name: "Webhooks", Description: "Integracoes via webhook", Enabled: true},
			{Name: "SSO/SAML", Description: "Single Sign-On", Enabled: true},
			{Name: "SLA garantido", Description: "99.9% uptime", Enabled: true},
			{Name: "Onboarding dedicado", Description: "Treinamento personalizado", Enabled: true},
		},
		Limits: PlanLimits{
			MaxUsers:    -1, // unlimited
			MaxUnits:    -1, // unlimited
			MaxTasks:    -1, // unlimited
			MaxStorage:  50000,
			MaxApiCalls: -1, // unlimited
		},
		Status:    "active",
		IsPopular: false,
		TrialDays: 30,
		CreatedAt: now,
		UpdatedAt: now,
	}

	plansCol := db.Collection("plans")
	plans := []interface{}{starterPlan, professionalPlan, enterprisePlan}
	if _, err := plansCol.InsertMany(ctx, plans); err != nil {
		log.Fatalf("Failed to seed plans: %v", err)
	}
	logger.Infof("  + Created %d plans (Starter, Professional, Enterprise)", len(plans))
}

// ============================================
// SEED COMPANIES
// ============================================

func seedCompanies() {
	now := time.Now()
	trialEnd := now.AddDate(0, 0, 14)
	nextBilling := now.AddDate(0, 1, 0)

	techSolutions = domain.Company{
		ID:                 primitive.NewObjectID(),
		CreatedAt:          now.AddDate(0, -6, 0),
		UpdatedAt:          now,
		Name:               "Tech Solutions Ltda",
		TradeName:          "Tech Solutions",
		CNPJ:               "12.345.678/0001-90",
		Email:              "contato@techsolutions.com.br",
		Phone:              "(11) 3456-7890",
		Website:            "https://techsolutions.com.br",
		Address:            "Av. Paulista, 1000, Sala 1001",
		City:               "Sao Paulo",
		State:              "SP",
		ZipCode:            "01310-100",
		Country:            "Brasil",
		Plan:               "professional",
		MaxUsers:           50,
		MaxUnits:           5,
		MaxTasks:           1000,
		MaxStorageMB:       5000,
		Status:             "active",
		SubscriptionStatus: "active",
		NextBillingDate:    &nextBilling,
		MonthlyPrice:       299.00,
	}

	industriaABC = domain.Company{
		ID:                 primitive.NewObjectID(),
		CreatedAt:          now.AddDate(0, -3, 0),
		UpdatedAt:          now,
		Name:               "Industria ABC S.A.",
		TradeName:          "ABC Industrial",
		CNPJ:               "98.765.432/0001-10",
		Email:              "contato@industriaabc.com.br",
		Phone:              "(21) 2345-6789",
		Address:            "Rod. Presidente Dutra, km 200",
		City:               "Rio de Janeiro",
		State:              "RJ",
		ZipCode:            "25000-000",
		Country:            "Brasil",
		Plan:               "enterprise",
		MaxUsers:           -1,
		MaxUnits:           -1,
		MaxTasks:           -1,
		MaxStorageMB:       50000,
		Status:             "active",
		SubscriptionStatus: "active",
		NextBillingDate:    &nextBilling,
		MonthlyPrice:       999.00,
	}

	startupXYZ = domain.Company{
		ID:                 primitive.NewObjectID(),
		CreatedAt:          now.AddDate(0, 0, -7),
		UpdatedAt:          now,
		Name:               "Startup XYZ",
		TradeName:          "XYZ Tech",
		CNPJ:               "11.222.333/0001-44",
		Email:              "hello@startupxyz.io",
		Phone:              "(71) 98765-4321",
		Address:            "Rua da Inovacao, 123",
		City:               "Salvador",
		State:              "BA",
		ZipCode:            "40000-000",
		Country:            "Brasil",
		Plan:               "starter",
		MaxUsers:           10,
		MaxUnits:           1,
		MaxTasks:           100,
		MaxStorageMB:       500,
		Status:             "active",
		SubscriptionStatus: "trial",
		TrialEndsAt:        &trialEnd,
		MonthlyPrice:       99.00,
	}

	companiesCol := db.Collection("companies")
	companies := []interface{}{techSolutions, industriaABC, startupXYZ}
	if _, err := companiesCol.InsertMany(ctx, companies); err != nil {
		log.Fatalf("Failed to seed companies: %v", err)
	}
	logger.Infof("  + Created %d companies", len(companies))
}

// ============================================
// SEED UNITS
// ============================================

func seedUnits() {
	now := time.Now()

	// Tech Solutions Units
	techSPUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -6, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		Name:      "Matriz Sao Paulo",
		Code:      "TECH-SP-001",
		Email:     "sp@techsolutions.com.br",
		Phone:     "(11) 3456-7890",
		Address: &domain.UnitAddress{
			Street:       "Av. Paulista",
			Number:       "1000",
			Complement:   "Sala 1001",
			Neighborhood: "Bela Vista",
			City:         "Sao Paulo",
			State:        "SP",
			ZipCode:      "01310-100",
			Latitude:     -23.5629,
			Longitude:    -46.6544,
		},
		Contact: &domain.UnitContact{
			Name:  "Carlos Silva",
			Email: "carlos@techsolutions.com.br",
			Phone: "(11) 99999-1111",
		},
		Status: "active",
	}

	techRJUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -4, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		Name:      "Filial Rio de Janeiro",
		Code:      "TECH-RJ-001",
		Email:     "rj@techsolutions.com.br",
		Phone:     "(21) 2345-6789",
		Address: &domain.UnitAddress{
			Street:       "Av. Rio Branco",
			Number:       "500",
			Complement:   "10 andar",
			Neighborhood: "Centro",
			City:         "Rio de Janeiro",
			State:        "RJ",
			ZipCode:      "20040-002",
			Latitude:     -22.9035,
			Longitude:    -43.1823,
		},
		Contact: &domain.UnitContact{
			Name:  "Ana Paula",
			Email: "ana.paula@techsolutions.com.br",
			Phone: "(21) 99999-2222",
		},
		Status: "active",
	}

	techBHUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -2, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		Name:      "Filial Belo Horizonte",
		Code:      "TECH-BH-001",
		Email:     "bh@techsolutions.com.br",
		Phone:     "(31) 3456-7890",
		Address: &domain.UnitAddress{
			Street:       "Av. Afonso Pena",
			Number:       "2000",
			Neighborhood: "Funcionarios",
			City:         "Belo Horizonte",
			State:        "MG",
			ZipCode:      "30130-007",
			Latitude:     -19.9245,
			Longitude:    -43.9352,
		},
		Contact: &domain.UnitContact{
			Name:  "Roberto Mendes",
			Email: "roberto@techsolutions.com.br",
			Phone: "(31) 99999-3333",
		},
		Status: "active",
	}

	// Industria ABC Units
	indMatrizUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -3, 0),
		UpdatedAt: now,
		CompanyID: industriaABC.ID,
		Name:      "Fabrica Principal",
		Code:      "ABC-FAB-001",
		Email:     "fabrica@industriaabc.com.br",
		Phone:     "(21) 2345-6700",
		Address: &domain.UnitAddress{
			Street:       "Rod. Presidente Dutra",
			Number:       "km 200",
			Neighborhood: "Distrito Industrial",
			City:         "Duque de Caxias",
			State:        "RJ",
			ZipCode:      "25000-000",
			Latitude:     -22.7856,
			Longitude:    -43.3117,
		},
		Status: "active",
	}

	indFilialUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -1, 0),
		UpdatedAt: now,
		CompanyID: industriaABC.ID,
		Name:      "Centro de Distribuicao",
		Code:      "ABC-CD-001",
		Email:     "cd@industriaabc.com.br",
		Phone:     "(11) 2345-6800",
		Address: &domain.UnitAddress{
			Street:       "Av. Industrial",
			Number:       "3000",
			Neighborhood: "Jundiai",
			City:         "Jundiai",
			State:        "SP",
			ZipCode:      "13200-000",
			Latitude:     -23.1857,
			Longitude:    -46.8978,
		},
		Status: "active",
	}

	// Startup XYZ Unit
	startupHQUnit = domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, 0, -7),
		UpdatedAt: now,
		CompanyID: startupXYZ.ID,
		Name:      "Sede Salvador",
		Code:      "XYZ-HQ-001",
		Email:     "hq@startupxyz.io",
		Phone:     "(71) 3456-7890",
		Address: &domain.UnitAddress{
			Street:       "Rua da Inovacao",
			Number:       "123",
			Neighborhood: "Caminho das Arvores",
			City:         "Salvador",
			State:        "BA",
			ZipCode:      "41820-000",
			Latitude:     -12.9777,
			Longitude:    -38.4612,
		},
		Status: "active",
	}

	unitsCol := db.Collection("units")
	units := []interface{}{techSPUnit, techRJUnit, techBHUnit, indMatrizUnit, indFilialUnit, startupHQUnit}
	if _, err := unitsCol.InsertMany(ctx, units); err != nil {
		log.Fatalf("Failed to seed units: %v", err)
	}
	logger.Infof("  + Created %d units", len(units))
}

// ============================================
// SEED USERS
// ============================================

func seedUsers() {
	now := time.Now()

	// Hash passwords and PINs
	password, _ := utils.HashPassword("Demo@123456")
	pin123456, _ := utils.HashPIN("123456")
	pin654321, _ := utils.HashPIN("654321")
	pin111111, _ := utils.HashPIN("111111")
	pin222222, _ := utils.HashPIN("222222")

	// SuperAdmin
	superAdmin = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(-1, 0, 0),
		UpdatedAt: now,
		Name:      "Super Administrador",
		Email:     "superadmin@prazzo.com",
		Password:  password,
		Phone:     "(11) 99999-0000",
		Role:      "superadmin",
		Status:    "active",
		CompanyID: primitive.NilObjectID,
	}

	// Tech Solutions Users
	techGestor = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -6, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		Name:      "Carlos Silva",
		Email:     "admin@techsolutions.com.br",
		Password:  password,
		Phone:     "(11) 99999-1111",
		Role:      "gestor",
		Status:    "active",
	}

	techManagerSP = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -5, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		UnitID:    techSPUnit.ID,
		Name:      "Maria Santos",
		Email:     "maria@techsolutions.com.br",
		Password:  password,
		Phone:     "(11) 99999-2222",
		Role:      "manager",
		Status:    "active",
	}

	techManagerRJ = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -4, 0),
		UpdatedAt: now,
		CompanyID: techSolutions.ID,
		UnitID:    techRJUnit.ID,
		Name:      "Ana Paula Ferreira",
		Email:     "ana.paula@techsolutions.com.br",
		Password:  password,
		Phone:     "(21) 99999-3333",
		Role:      "manager",
		Status:    "active",
	}

	techEmployees = []domain.User{
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -4, 0),
			UpdatedAt: now,
			CompanyID: techSolutions.ID,
			UnitID:    techSPUnit.ID,
			Name:      "Joao Oliveira",
			Email:     "joao@techsolutions.com.br",
			Password:  pin123456,
			PIN:       pin123456,
			Phone:     "(11) 99999-4444",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -3, 0),
			UpdatedAt: now,
			CompanyID: techSolutions.ID,
			UnitID:    techSPUnit.ID,
			Name:      "Fernanda Costa",
			Email:     "fernanda@techsolutions.com.br",
			Password:  pin654321,
			PIN:       pin654321,
			Phone:     "(11) 99999-5555",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -2, 0),
			UpdatedAt: now,
			CompanyID: techSolutions.ID,
			UnitID:    techSPUnit.ID,
			Name:      "Pedro Henrique",
			Email:     "pedro@techsolutions.com.br",
			Password:  pin111111,
			PIN:       pin111111,
			Phone:     "(11) 99999-6666",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -1, 0),
			UpdatedAt: now,
			CompanyID: techSolutions.ID,
			UnitID:    techRJUnit.ID,
			Name:      "Lucas Martins",
			Email:     "lucas@techsolutions.com.br",
			Password:  pin222222,
			PIN:       pin222222,
			Phone:     "(21) 99999-7777",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -15),
			UpdatedAt: now,
			CompanyID: techSolutions.ID,
			UnitID:    techRJUnit.ID,
			Name:      "Juliana Almeida",
			Email:     "juliana@techsolutions.com.br",
			Password:  pin123456,
			PIN:       pin123456,
			Phone:     "(21) 99999-8888",
			Role:      "employee",
			Status:    "active",
		},
	}

	// Industria ABC Users
	indGestor = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -3, 0),
		UpdatedAt: now,
		CompanyID: industriaABC.ID,
		Name:      "Roberto Campos",
		Email:     "admin@industriaabc.com.br",
		Password:  password,
		Phone:     "(21) 99999-1000",
		Role:      "gestor",
		Status:    "active",
	}

	indManager = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, -3, 0),
		UpdatedAt: now,
		CompanyID: industriaABC.ID,
		UnitID:    indMatrizUnit.ID,
		Name:      "Marcelo Pereira",
		Email:     "marcelo@industriaabc.com.br",
		Password:  password,
		Phone:     "(21) 99999-2000",
		Role:      "manager",
		Status:    "active",
	}

	indEmployees = []domain.User{
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -2, 0),
			UpdatedAt: now,
			CompanyID: industriaABC.ID,
			UnitID:    indMatrizUnit.ID,
			Name:      "Jose da Silva",
			Email:     "jose@industriaabc.com.br",
			Password:  pin123456,
			PIN:       pin123456,
			Phone:     "(21) 99999-3000",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, -1, 0),
			UpdatedAt: now,
			CompanyID: industriaABC.ID,
			UnitID:    indMatrizUnit.ID,
			Name:      "Antonio Souza",
			Email:     "antonio@industriaabc.com.br",
			Password:  pin654321,
			PIN:       pin654321,
			Phone:     "(21) 99999-4000",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -10),
			UpdatedAt: now,
			CompanyID: industriaABC.ID,
			UnitID:    indFilialUnit.ID,
			Name:      "Paulo Santos",
			Email:     "paulo@industriaabc.com.br",
			Password:  pin111111,
			PIN:       pin111111,
			Phone:     "(11) 99999-5000",
			Role:      "employee",
			Status:    "active",
		},
	}

	// Startup XYZ Users
	startupGestor = domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now.AddDate(0, 0, -7),
		UpdatedAt: now,
		CompanyID: startupXYZ.ID,
		Name:      "Bruno Tech",
		Email:     "admin@startupxyz.io",
		Password:  password,
		Phone:     "(71) 99999-1000",
		Role:      "gestor",
		Status:    "active",
	}

	startupEmployees = []domain.User{
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -5),
			UpdatedAt: now,
			CompanyID: startupXYZ.ID,
			UnitID:    startupHQUnit.ID,
			Name:      "Gabriel Santos",
			Email:     "gabriel@startupxyz.io",
			Password:  pin123456,
			PIN:       pin123456,
			Phone:     "(71) 99999-2000",
			Role:      "employee",
			Status:    "active",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -3),
			UpdatedAt: now,
			CompanyID: startupXYZ.ID,
			UnitID:    startupHQUnit.ID,
			Name:      "Larissa Oliveira",
			Email:     "larissa@startupxyz.io",
			Password:  pin654321,
			PIN:       pin654321,
			Phone:     "(71) 99999-3000",
			Role:      "employee",
			Status:    "active",
		},
	}

	// Insert all users
	usersCol := db.Collection("users")
	allUsers := []interface{}{superAdmin, techGestor, techManagerSP, techManagerRJ, indGestor, indManager, startupGestor}
	for _, emp := range techEmployees {
		allUsers = append(allUsers, emp)
	}
	for _, emp := range indEmployees {
		allUsers = append(allUsers, emp)
	}
	for _, emp := range startupEmployees {
		allUsers = append(allUsers, emp)
	}

	if _, err := usersCol.InsertMany(ctx, allUsers); err != nil {
		log.Fatalf("Failed to seed users: %v", err)
	}
	logger.Infof("  + Created %d users", len(allUsers))
}

// ============================================
// SEED SUBSCRIPTIONS
// ============================================

func seedSubscriptions() {
	now := time.Now()
	periodStart := now.AddDate(0, -1, 0)
	periodEnd := now.AddDate(0, 0, 15)
	trialEnd := now.AddDate(0, 0, 7)
	canceledAt := now.AddDate(0, 0, -5)

	techSubscription = Subscription{
		ID:                 primitive.NewObjectID(),
		CompanyID:          techSolutions.ID,
		PlanID:             professionalPlan.ID,
		Status:             "active",
		StartDate:          now.AddDate(0, -6, 0),
		CurrentPeriodStart: periodStart,
		CurrentPeriodEnd:   periodEnd,
		PaymentMethod:      "credit_card",
		AutoRenew:          true,
		CreatedAt:          now.AddDate(0, -6, 0),
		UpdatedAt:          now,
	}

	indSubscription = Subscription{
		ID:                 primitive.NewObjectID(),
		CompanyID:          industriaABC.ID,
		PlanID:             enterprisePlan.ID,
		Status:             "active",
		StartDate:          now.AddDate(0, -3, 0),
		CurrentPeriodStart: periodStart,
		CurrentPeriodEnd:   periodEnd,
		PaymentMethod:      "bank_transfer",
		AutoRenew:          true,
		CreatedAt:          now.AddDate(0, -3, 0),
		UpdatedAt:          now,
	}

	startupSubscription = Subscription{
		ID:                 primitive.NewObjectID(),
		CompanyID:          startupXYZ.ID,
		PlanID:             starterPlan.ID,
		Status:             "trialing",
		StartDate:          now.AddDate(0, 0, -7),
		TrialEndDate:       &trialEnd,
		CurrentPeriodStart: now.AddDate(0, 0, -7),
		CurrentPeriodEnd:   trialEnd,
		PaymentMethod:      "pix",
		AutoRenew:          true,
		CreatedAt:          now.AddDate(0, 0, -7),
		UpdatedAt:          now,
	}

	// Cancelled subscription (for testing)
	cancelledSubscription := Subscription{
		ID:                 primitive.NewObjectID(),
		CompanyID:          primitive.NewObjectID(), // Fake company
		PlanID:             starterPlan.ID,
		Status:             "canceled",
		StartDate:          now.AddDate(0, -2, 0),
		EndDate:            &canceledAt,
		CanceledAt:         &canceledAt,
		CancelReason:       "Empresa fechou atividades",
		CurrentPeriodStart: now.AddDate(0, -1, 0),
		CurrentPeriodEnd:   canceledAt,
		PaymentMethod:      "boleto",
		AutoRenew:          false,
		CreatedAt:          now.AddDate(0, -2, 0),
		UpdatedAt:          canceledAt,
	}

	subsCol := db.Collection("subscriptions")
	subs := []interface{}{techSubscription, indSubscription, startupSubscription, cancelledSubscription}
	if _, err := subsCol.InsertMany(ctx, subs); err != nil {
		log.Fatalf("Failed to seed subscriptions: %v", err)
	}
	logger.Infof("  + Created %d subscriptions", len(subs))
}

// ============================================
// SEED TASKS
// ============================================

func seedTasks() {
	now := time.Now()
	tomorrow := now.AddDate(0, 0, 1)
	nextWeek := now.AddDate(0, 0, 7)
	yesterday := now.AddDate(0, 0, -1)
	twoDaysAgo := now.AddDate(0, 0, -2)

	tasks := []domain.Task{
		// Tech Solutions SP - Active tasks
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, -1, 0),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[0].ID,
			Title:          "Fechamento dos caixas - Turno 01",
			Description:    "Realizar o fechamento de todos os caixas do turno da manha e conferir com o sistema",
			OccurrenceType: "date",
			DueDate:        &tomorrow,
			DueTime:        "08:00",
			Priority:       "high",
			Category:       "Financeiro",
			RequirePhoto:   true,
			RequireNote:    false,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -7),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[1].ID,
			Title:          "Limpeza geral da loja",
			Description:    "Limpeza geral incluindo vitrines, provadores e area de estoque",
			OccurrenceType: "days",
			DaysInterval:   1,
			DueTime:        "07:00",
			Priority:       "medium",
			Category:       "Limpeza",
			RequirePhoto:   true,
			RequireNote:    false,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -3),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[2].ID,
			Title:          "Conferencia de estoque semanal",
			Description:    "Conferir estoque de produtos em falta e fazer pedido de reposicao",
			OccurrenceType: "date",
			DueDate:        &nextWeek,
			DueTime:        "18:00",
			Priority:       "urgent",
			Category:       "Estoque",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		// Overdue task
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -5),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[0].ID,
			Title:          "Atualizacao de precos no sistema",
			Description:    "Atualizar tabela de precos conforme planilha enviada pelo comercial",
			OccurrenceType: "date",
			DueDate:        &yesterday,
			DueTime:        "17:00",
			Priority:       "high",
			Category:       "Administrativo",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    false,
			Status:         "active", // Should be marked as overdue in the app
		},
		// Completed task
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -4),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[1].ID,
			Title:          "Inventario de materiais de escritorio",
			Description:    "Realizar inventario completo de materiais de escritorio",
			OccurrenceType: "date",
			DueDate:        &twoDaysAgo,
			DueTime:        "16:00",
			Priority:       "low",
			Category:       "Administrativo",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    false,
			Status:         "completed",
		},
		// Tech Solutions RJ tasks
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -2),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techRJUnit.ID,
			CreatedByID:    techManagerRJ.ID,
			AssignedToID:   &techEmployees[3].ID,
			Title:          "Verificacao de equipamentos",
			Description:    "Verificar funcionamento de todos os equipamentos eletronicos",
			OccurrenceType: "days",
			DaysInterval:   7,
			DueTime:        "10:00",
			Priority:       "medium",
			Category:       "Manutencao",
			RequirePhoto:   true,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -1),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techRJUnit.ID,
			CreatedByID:    techManagerRJ.ID,
			AssignedToID:   &techEmployees[4].ID,
			Title:          "Relatorio de vendas diario",
			Description:    "Compilar relatorio de vendas do dia e enviar para gerencia",
			OccurrenceType: "days",
			DaysInterval:   1,
			DueTime:        "19:00",
			Priority:       "high",
			Category:       "Vendas",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		// Industria ABC tasks
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, -1, 0),
			UpdatedAt:      now,
			CompanyID:      industriaABC.ID,
			UnitID:         indMatrizUnit.ID,
			CreatedByID:    indManager.ID,
			AssignedToID:   &indEmployees[0].ID,
			Title:          "Inspecao de seguranca - Linha A",
			Description:    "Realizar inspecao de seguranca completa na linha de producao A",
			OccurrenceType: "days",
			DaysInterval:   1,
			DueTime:        "06:00",
			Priority:       "urgent",
			Category:       "Seguranca",
			RequirePhoto:   true,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -5),
			UpdatedAt:      now,
			CompanyID:      industriaABC.ID,
			UnitID:         indMatrizUnit.ID,
			CreatedByID:    indManager.ID,
			AssignedToID:   &indEmployees[1].ID,
			Title:          "Manutencao preventiva - Maquina 01",
			Description:    "Executar manutencao preventiva conforme checklist",
			OccurrenceType: "days",
			DaysInterval:   30,
			DueTime:        "14:00",
			Priority:       "high",
			Category:       "Manutencao",
			RequirePhoto:   true,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -3),
			UpdatedAt:      now,
			CompanyID:      industriaABC.ID,
			UnitID:         indFilialUnit.ID,
			CreatedByID:    indManager.ID,
			AssignedToID:   &indEmployees[2].ID,
			Title:          "Conferencia de carga",
			Description:    "Conferir carga recebida e verificar com nota fiscal",
			OccurrenceType: "days",
			DaysInterval:   1,
			DueTime:        "08:00",
			Priority:       "high",
			Category:       "Logistica",
			RequirePhoto:   true,
			RequireNote:    false,
			IsRecurring:    true,
			Status:         "active",
		},
		// Startup XYZ tasks
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -3),
			UpdatedAt:      now,
			CompanyID:      startupXYZ.ID,
			UnitID:         startupHQUnit.ID,
			CreatedByID:    startupGestor.ID,
			AssignedToID:   &startupEmployees[0].ID,
			Title:          "Daily standup notes",
			Description:    "Registrar notas da reuniao diaria",
			OccurrenceType: "days",
			DaysInterval:   1,
			DueTime:        "10:00",
			Priority:       "medium",
			Category:       "Reunioes",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -2),
			UpdatedAt:      now,
			CompanyID:      startupXYZ.ID,
			UnitID:         startupHQUnit.ID,
			CreatedByID:    startupGestor.ID,
			AssignedToID:   &startupEmployees[1].ID,
			Title:          "Backup de dados",
			Description:    "Realizar backup completo dos dados da empresa",
			OccurrenceType: "days",
			DaysInterval:   7,
			DueTime:        "23:00",
			Priority:       "high",
			Category:       "TI",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		// More varied tasks for Tech Solutions
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -10),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			Title:          "Reuniao mensal de equipe",
			Description:    "Preparar pauta e conduzir reuniao mensal",
			OccurrenceType: "days",
			DaysInterval:   30,
			DueTime:        "14:00",
			Priority:       "medium",
			Category:       "Reunioes",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    true,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -1),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[0].ID,
			Title:          "Organizacao do deposito",
			Description:    "Reorganizar produtos no deposito por categoria",
			OccurrenceType: "date",
			DueDate:        &nextWeek,
			DueTime:        "15:00",
			Priority:       "low",
			Category:       "Organizacao",
			RequirePhoto:   true,
			RequireNote:    false,
			IsRecurring:    false,
			Status:         "active",
		},
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -8),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techBHUnit.ID,
			CreatedByID:    techGestor.ID,
			Title:          "Auditoria interna",
			Description:    "Preparar documentacao para auditoria interna",
			OccurrenceType: "date",
			DueDate:        &nextWeek,
			DueTime:        "09:00",
			Priority:       "urgent",
			Category:       "Compliance",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    false,
			Status:         "active",
		},
		// Cancelled task
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      now.AddDate(0, 0, -15),
			UpdatedAt:      now,
			CompanyID:      techSolutions.ID,
			UnitID:         techSPUnit.ID,
			CreatedByID:    techManagerSP.ID,
			AssignedToID:   &techEmployees[2].ID,
			Title:          "Evento de integracao - CANCELADO",
			Description:    "Organizar evento de integracao da equipe",
			OccurrenceType: "date",
			DueDate:        &yesterday,
			DueTime:        "18:00",
			Priority:       "low",
			Category:       "RH",
			RequirePhoto:   false,
			RequireNote:    false,
			IsRecurring:    false,
			Status:         "cancelled",
		},
	}

	tasksCol := db.Collection("tasks")
	tasksInterface := make([]interface{}, len(tasks))
	for i, t := range tasks {
		tasksInterface[i] = t
	}
	if _, err := tasksCol.InsertMany(ctx, tasksInterface); err != nil {
		log.Fatalf("Failed to seed tasks: %v", err)
	}
	logger.Infof("  + Created %d tasks", len(tasks))
}

// ============================================
// SEED TASK EXECUTIONS
// ============================================

func seedTaskExecutions() {
	now := time.Now()

	// Get some tasks to create executions
	tasksCol := db.Collection("tasks")
	var tasks []domain.Task
	cursor, err := tasksCol.Find(ctx, bson.M{"status": bson.M{"$in": []string{"completed", "active"}}})
	if err != nil {
		log.Fatalf("Failed to find tasks: %v", err)
	}
	if err := cursor.All(ctx, &tasks); err != nil {
		log.Fatalf("Failed to decode tasks: %v", err)
	}

	executions := []domain.TaskExecution{}
	photos := []domain.TaskPhoto{}

	for i, task := range tasks {
		if i >= 8 { // Create executions for first 8 tasks
			break
		}

		completedAt := now.AddDate(0, 0, -(i + 1))
		status := "completed"
		if i%3 == 0 {
			status = "late"
		}

		execution := domain.TaskExecution{
			ID:            primitive.NewObjectID(),
			CreatedAt:     completedAt.Add(-2 * time.Hour),
			UpdatedAt:     completedAt,
			TaskID:        task.ID,
			Status:        status,
			CompletedAt:   &completedAt,
			CompletedByID: task.AssignedToID,
			Note:          fmt.Sprintf("Tarefa concluida conforme esperado. Observacao #%d", i+1),
		}

		// Add extension request for some executions
		if i == 2 {
			extDate := now.AddDate(0, 0, 3)
			execution.ExtensionRequested = true
			execution.ExtensionReason = "Problemas tecnicos impediram a conclusao no prazo"
			execution.ExtensionNewDate = &extDate
			execution.ExtensionStatus = "pending"
		}

		if i == 4 {
			extDate := now.AddDate(0, 0, 2)
			reviewedAt := now.AddDate(0, 0, -1)
			execution.ExtensionRequested = true
			execution.ExtensionReason = "Falta de materiais"
			execution.ExtensionNewDate = &extDate
			execution.ExtensionStatus = "approved"
			execution.ExtensionReviewedBy = &techManagerSP.ID
			execution.ExtensionReviewedAt = &reviewedAt
		}

		executions = append(executions, execution)

		// Add photos for some executions
		if task.RequirePhoto && i%2 == 0 {
			photo := domain.TaskPhoto{
				ID:           primitive.NewObjectID(),
				CreatedAt:    completedAt,
				UpdatedAt:    completedAt,
				ExecutionID:  execution.ID,
				UploadedByID: *task.AssignedToID,
				URL:          fmt.Sprintf("https://storage.prazzo.com/photos/task_%s_exec_%s.jpg", task.ID.Hex(), execution.ID.Hex()),
				FileName:     fmt.Sprintf("foto_tarefa_%d.jpg", i+1),
				FileSize:     int64(150000 + i*10000),
				MimeType:     "image/jpeg",
			}
			photos = append(photos, photo)
		}
	}

	if len(executions) > 0 {
		execCol := db.Collection("task_executions")
		execInterface := make([]interface{}, len(executions))
		for i, e := range executions {
			execInterface[i] = e
		}
		if _, err := execCol.InsertMany(ctx, execInterface); err != nil {
			log.Fatalf("Failed to seed task executions: %v", err)
		}
		logger.Infof("  + Created %d task executions", len(executions))
	}

	if len(photos) > 0 {
		photosCol := db.Collection("task_photos")
		photosInterface := make([]interface{}, len(photos))
		for i, p := range photos {
			photosInterface[i] = p
		}
		if _, err := photosCol.InsertMany(ctx, photosInterface); err != nil {
			log.Fatalf("Failed to seed task photos: %v", err)
		}
		logger.Infof("  + Created %d task photos", len(photos))
	}
}

// ============================================
// SEED INVOICES
// ============================================

func seedInvoices() {
	now := time.Now()

	invoices := []BillingInvoice{}

	// Tech Solutions invoices (6 months of history)
	for i := 0; i < 6; i++ {
		issueDate := now.AddDate(0, -(i + 1), 0)
		dueDate := issueDate.AddDate(0, 0, 15)
		status := "paid"
		var paidAt *time.Time
		if i == 0 {
			status = "pending"
		} else {
			paidTime := dueDate.AddDate(0, 0, -2)
			paidAt = &paidTime
		}

		invoice := BillingInvoice{
			ID:             primitive.NewObjectID(),
			InvoiceNumber:  fmt.Sprintf("INV-2025-%06d", 100+i),
			CompanyID:      techSolutions.ID,
			SubscriptionID: techSubscription.ID,
			Amount:         299.00,
			Tax:            0,
			Total:          299.00,
			Currency:       "BRL",
			Status:         status,
			DueDate:        dueDate,
			PaidAt:         paidAt,
			Items: []InvoiceItem{
				{
					Description: "Plano Professional - Mensal",
					Quantity:    1,
					UnitPrice:   299.00,
					Total:       299.00,
				},
			},
			CreatedAt: issueDate,
			UpdatedAt: now,
		}
		invoices = append(invoices, invoice)
	}

	// Industria ABC invoices (3 months)
	for i := 0; i < 3; i++ {
		issueDate := now.AddDate(0, -(i + 1), 0)
		dueDate := issueDate.AddDate(0, 0, 15)
		paidTime := dueDate.AddDate(0, 0, -3)

		invoice := BillingInvoice{
			ID:             primitive.NewObjectID(),
			InvoiceNumber:  fmt.Sprintf("INV-2025-%06d", 200+i),
			CompanyID:      industriaABC.ID,
			SubscriptionID: indSubscription.ID,
			Amount:         999.00,
			Tax:            0,
			Total:          999.00,
			Currency:       "BRL",
			Status:         "paid",
			DueDate:        dueDate,
			PaidAt:         &paidTime,
			Items: []InvoiceItem{
				{
					Description: "Plano Enterprise - Mensal",
					Quantity:    1,
					UnitPrice:   999.00,
					Total:       999.00,
				},
			},
			CreatedAt: issueDate,
			UpdatedAt: now,
		}
		invoices = append(invoices, invoice)
	}

	// Overdue invoice for demo
	overdueDueDate := now.AddDate(0, 0, -10)
	overdueInvoice := BillingInvoice{
		ID:             primitive.NewObjectID(),
		InvoiceNumber:  "INV-2025-000999",
		CompanyID:      techSolutions.ID,
		SubscriptionID: techSubscription.ID,
		Amount:         50.00,
		Tax:            0,
		Total:          50.00,
		Currency:       "BRL",
		Status:         "overdue",
		DueDate:        overdueDueDate,
		Items: []InvoiceItem{
			{
				Description: "Usuarios adicionais (5)",
				Quantity:    5,
				UnitPrice:   10.00,
				Total:       50.00,
			},
		},
		Notes:     "Cobranca de usuarios adicionais",
		CreatedAt: overdueDueDate.AddDate(0, 0, -5),
		UpdatedAt: now,
	}
	invoices = append(invoices, overdueInvoice)

	invoicesCol := db.Collection("invoices")
	invoicesInterface := make([]interface{}, len(invoices))
	for i, inv := range invoices {
		invoicesInterface[i] = inv
	}
	if _, err := invoicesCol.InsertMany(ctx, invoicesInterface); err != nil {
		log.Fatalf("Failed to seed invoices: %v", err)
	}
	logger.Infof("  + Created %d invoices", len(invoices))
}

// ============================================
// SEED PAYMENTS
// ============================================

func seedPayments() {
	now := time.Now()

	// Get paid invoices
	invoicesCol := db.Collection("invoices")
	var invoices []BillingInvoice
	cursor, err := invoicesCol.Find(ctx, bson.M{"status": "paid"})
	if err != nil {
		log.Fatalf("Failed to find invoices: %v", err)
	}
	if err := cursor.All(ctx, &invoices); err != nil {
		log.Fatalf("Failed to decode invoices: %v", err)
	}

	payments := []Payment{}
	methods := []string{"credit_card", "pix", "bank_transfer", "boleto"}

	for i, invoice := range invoices {
		processedAt := invoice.PaidAt
		payment := Payment{
			ID:            primitive.NewObjectID(),
			InvoiceID:     invoice.ID,
			CompanyID:     invoice.CompanyID,
			Amount:        invoice.Total,
			Currency:      "BRL",
			Method:        methods[i%len(methods)],
			Status:        "completed",
			TransactionID: fmt.Sprintf("TXN-%d-%s", now.Unix(), primitive.NewObjectID().Hex()[:8]),
			ProcessedAt:   processedAt,
			CreatedAt:     *invoice.PaidAt,
			UpdatedAt:     now,
		}
		payments = append(payments, payment)
	}

	// Add a failed payment for demo
	failedPayment := Payment{
		ID:            primitive.NewObjectID(),
		InvoiceID:     primitive.NewObjectID(),
		CompanyID:     techSolutions.ID,
		Amount:        299.00,
		Currency:      "BRL",
		Method:        "credit_card",
		Status:        "failed",
		FailureReason: "Cartao recusado - saldo insuficiente",
		CreatedAt:     now.AddDate(0, 0, -2),
		UpdatedAt:     now,
	}
	payments = append(payments, failedPayment)

	if len(payments) > 0 {
		paymentsCol := db.Collection("payments")
		paymentsInterface := make([]interface{}, len(payments))
		for i, p := range payments {
			paymentsInterface[i] = p
		}
		if _, err := paymentsCol.InsertMany(ctx, paymentsInterface); err != nil {
			log.Fatalf("Failed to seed payments: %v", err)
		}
		logger.Infof("  + Created %d payments", len(payments))
	}
}

// ============================================
// SEED NOTIFICATIONS
// ============================================

func seedNotifications() {
	now := time.Now()

	notifications := []domain.Notification{
		// Tech Solutions notifications
		{
			ID:            primitive.NewObjectID(),
			CreatedAt:     now.AddDate(0, 0, -1),
			UpdatedAt:     now,
			UserID:        techEmployees[0].ID,
			Title:         "Nova tarefa atribuida",
			Message:       "Voce recebeu a tarefa 'Fechamento dos caixas - Turno 01'",
			Type:          "task",
			IsRead:        false,
			ReferenceType: "task",
		},
		{
			ID:            primitive.NewObjectID(),
			CreatedAt:     now.AddDate(0, 0, -2),
			UpdatedAt:     now,
			UserID:        techEmployees[1].ID,
			Title:         "Tarefa proxima do vencimento",
			Message:       "A tarefa 'Limpeza geral da loja' vence em 24 horas",
			Type:          "reminder",
			IsRead:        true,
			ReferenceType: "task",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -3),
			UpdatedAt: now,
			UserID:    techManagerSP.ID,
			Title:     "Tarefa concluida",
			Message:   "Joao Oliveira concluiu a tarefa 'Inventario de materiais'",
			Type:      "success",
			IsRead:    true,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now,
			UpdatedAt: now,
			UserID:    techGestor.ID,
			Title:     "Fatura pendente",
			Message:   "Existe uma fatura pendente de pagamento para sua empresa",
			Type:      "warning",
			IsRead:    false,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -1),
			UpdatedAt: now,
			UserID:    techManagerSP.ID,
			Title:     "Solicitacao de prorrogacao",
			Message:   "Fernanda Costa solicitou prorrogacao para a tarefa 'Conferencia de estoque'",
			Type:      "info",
			IsRead:    false,
		},
		// Industria ABC notifications
		{
			ID:            primitive.NewObjectID(),
			CreatedAt:     now.AddDate(0, 0, -1),
			UpdatedAt:     now,
			UserID:        indEmployees[0].ID,
			Title:         "Lembrete de tarefa",
			Message:       "Nao esqueca de realizar a inspecao de seguranca hoje",
			Type:          "reminder",
			IsRead:        false,
			ReferenceType: "task",
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -5),
			UpdatedAt: now,
			UserID:    indGestor.ID,
			Title:     "Novo usuario cadastrado",
			Message:   "Paulo Santos foi adicionado a equipe",
			Type:      "info",
			IsRead:    true,
		},
		// Startup XYZ notifications
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -1),
			UpdatedAt: now,
			UserID:    startupGestor.ID,
			Title:     "Periodo de trial",
			Message:   "Seu periodo de trial expira em 7 dias. Escolha um plano para continuar.",
			Type:      "warning",
			IsRead:    false,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -3),
			UpdatedAt: now,
			UserID:    startupEmployees[0].ID,
			Title:     "Bem-vindo ao Prazzo!",
			Message:   "Sua conta foi criada com sucesso. Comece a gerenciar suas tarefas agora.",
			Type:      "success",
			IsRead:    true,
		},
		// SuperAdmin notifications
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now,
			UpdatedAt: now,
			UserID:    superAdmin.ID,
			Title:     "Nova empresa cadastrada",
			Message:   "A empresa 'Startup XYZ' iniciou o periodo de trial",
			Type:      "info",
			IsRead:    false,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: now.AddDate(0, 0, -1),
			UpdatedAt: now,
			UserID:    superAdmin.ID,
			Title:     "Fatura vencida",
			Message:   "A empresa 'Tech Solutions' possui uma fatura vencida",
			Type:      "warning",
			IsRead:    false,
		},
	}

	notifCol := db.Collection("notifications")
	notifInterface := make([]interface{}, len(notifications))
	for i, n := range notifications {
		notifInterface[i] = n
	}
	if _, err := notifCol.InsertMany(ctx, notifInterface); err != nil {
		log.Fatalf("Failed to seed notifications: %v", err)
	}
	logger.Infof("  + Created %d notifications", len(notifications))
}

// ============================================
// SEED WEBHOOKS & API KEYS
// ============================================

func seedWebhooksAndAPIKeys() {
	now := time.Now()
	lastUsed := now.AddDate(0, 0, -1)

	webhooks := []Webhook{
		{
			ID:        primitive.NewObjectID(),
			CompanyID: techSolutions.ID,
			Name:      "Slack Integration",
			URL:       "https://example.com/webhook/slack",
			Secret:    "whsec_" + primitive.NewObjectID().Hex(),
			Events:    []string{"task.completed", "task.overdue", "task.assigned"},
			IsActive:  true,
			CreatedAt: now.AddDate(0, -2, 0),
			UpdatedAt: now,
		},
		{
			ID:        primitive.NewObjectID(),
			CompanyID: techSolutions.ID,
			Name:      "Microsoft Teams",
			URL:       "https://example.com/webhook/teams",
			Secret:    "whsec_" + primitive.NewObjectID().Hex(),
			Events:    []string{"task.completed", "user.created"},
			IsActive:  true,
			CreatedAt: now.AddDate(0, -1, 0),
			UpdatedAt: now,
		},
		{
			ID:          primitive.NewObjectID(),
			CompanyID:   industriaABC.ID,
			Name:        "ERP Integration",
			URL:         "https://erp.industriaabc.com.br/api/webhooks/prazzo",
			Secret:      "whsec_" + primitive.NewObjectID().Hex(),
			Events:      []string{"task.completed", "task.created"},
			IsActive:    true,
			LastTrigger: &lastUsed,
			CreatedAt:   now.AddDate(0, -1, 0),
			UpdatedAt:   now,
		},
		{
			ID:        primitive.NewObjectID(),
			CompanyID: industriaABC.ID,
			Name:      "Webhook Desativado",
			URL:       "https://old-system.example.com/webhook",
			Secret:    "whsec_" + primitive.NewObjectID().Hex(),
			Events:    []string{"task.completed"},
			IsActive:  false,
			FailCount: 5,
			CreatedAt: now.AddDate(0, -3, 0),
			UpdatedAt: now.AddDate(0, -1, 0),
		},
	}

	apiKeys := []APIKey{
		{
			ID:          primitive.NewObjectID(),
			CompanyID:   techSolutions.ID,
			Name:        "Mobile App",
			Key:         "pk_live_" + primitive.NewObjectID().Hex(),
			Prefix:      "pk_live_",
			Permissions: []string{"read:tasks", "write:tasks", "read:users"},
			IsActive:    true,
			LastUsedAt:  &lastUsed,
			CreatedAt:   now.AddDate(0, -3, 0),
			UpdatedAt:   now,
		},
		{
			ID:          primitive.NewObjectID(),
			CompanyID:   techSolutions.ID,
			Name:        "Dashboard Integration",
			Key:         "pk_live_" + primitive.NewObjectID().Hex(),
			Prefix:      "pk_live_",
			Permissions: []string{"read:tasks", "read:users", "read:reports"},
			IsActive:    true,
			CreatedAt:   now.AddDate(0, -2, 0),
			UpdatedAt:   now,
		},
		{
			ID:          primitive.NewObjectID(),
			CompanyID:   industriaABC.ID,
			Name:        "ERP Integration Key",
			Key:         "pk_live_" + primitive.NewObjectID().Hex(),
			Prefix:      "pk_live_",
			Permissions: []string{"read:tasks", "write:tasks", "read:users", "write:users", "read:reports"},
			IsActive:    true,
			LastUsedAt:  &lastUsed,
			CreatedAt:   now.AddDate(0, -2, 0),
			UpdatedAt:   now,
		},
		{
			ID:          primitive.NewObjectID(),
			CompanyID:   industriaABC.ID,
			Name:        "Test Key",
			Key:         "pk_test_" + primitive.NewObjectID().Hex(),
			Prefix:      "pk_test_",
			Permissions: []string{"read:tasks"},
			IsActive:    false,
			CreatedAt:   now.AddDate(0, -1, 0),
			UpdatedAt:   now,
		},
	}

	webhooksCol := db.Collection("webhooks")
	webhooksInterface := make([]interface{}, len(webhooks))
	for i, w := range webhooks {
		webhooksInterface[i] = w
	}
	if _, err := webhooksCol.InsertMany(ctx, webhooksInterface); err != nil {
		log.Fatalf("Failed to seed webhooks: %v", err)
	}
	logger.Infof("  + Created %d webhooks", len(webhooks))

	apiKeysCol := db.Collection("api_keys")
	apiKeysInterface := make([]interface{}, len(apiKeys))
	for i, k := range apiKeys {
		apiKeysInterface[i] = k
	}
	if _, err := apiKeysCol.InsertMany(ctx, apiKeysInterface); err != nil {
		log.Fatalf("Failed to seed API keys: %v", err)
	}
	logger.Infof("  + Created %d API keys", len(apiKeys))
}

// ============================================
// SEED AUDIT LOGS
// ============================================

func seedAuditLogs() {
	now := time.Now()

	logs := []domain.AuditLog{
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -7),
			UpdatedAt:   now,
			Action:      "create",
			Entity:      "company",
			EntityID:    &techSolutions.ID,
			Description: "Empresa 'Tech Solutions Ltda' foi cadastrada",
			UserID:      &superAdmin.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "177.184.123.45",
			UserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0",
			Method:      "POST",
			Path:        "/api/v1/superadmin/companies",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -6),
			UpdatedAt:   now,
			Action:      "create",
			Entity:      "user",
			EntityID:    &techGestor.ID,
			Description: "Usuario 'Carlos Silva' (gestor) foi criado",
			UserID:      &superAdmin.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "177.184.123.45",
			UserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0",
			Method:      "POST",
			Path:        "/api/v1/admin/users",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -5),
			UpdatedAt:   now,
			Action:      "login",
			Entity:      "session",
			Description: "Usuario 'Carlos Silva' realizou login",
			UserID:      &techGestor.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "189.40.78.123",
			UserAgent:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1.15",
			Method:      "POST",
			Path:        "/api/v1/auth/login",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -4),
			UpdatedAt:   now,
			Action:      "create",
			Entity:      "task",
			Description: "Tarefa 'Fechamento dos caixas' foi criada",
			UserID:      &techManagerSP.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "189.40.78.123",
			UserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0",
			Method:      "POST",
			Path:        "/api/v1/manager/tasks",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -3),
			UpdatedAt:   now,
			Action:      "update",
			Entity:      "task",
			Description: "Tarefa 'Limpeza geral da loja' foi atualizada",
			UserID:      &techManagerSP.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "189.40.78.123",
			Method:      "PUT",
			Path:        "/api/v1/manager/tasks/xxx",
			OldData:     `{"priority": "low"}`,
			NewData:     `{"priority": "medium"}`,
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -2),
			UpdatedAt:   now,
			Action:      "complete",
			Entity:      "task_execution",
			Description: "Tarefa 'Inventario de materiais' foi concluida por Fernanda Costa",
			UserID:      &techEmployees[1].ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "200.150.100.50",
			UserAgent:   "PrazzoMobile/1.0.0 (Android 14)",
			Method:      "POST",
			Path:        "/api/v1/employee/tasks/xxx/complete",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -1),
			UpdatedAt:   now,
			Action:      "update",
			Entity:      "company",
			EntityID:    &techSolutions.ID,
			Description: "Plano da empresa alterado de 'Starter' para 'Professional'",
			UserID:      &superAdmin.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "177.184.123.45",
			Method:      "PUT",
			Path:        "/api/v1/superadmin/companies/xxx",
			OldData:     `{"plan": "starter"}`,
			NewData:     `{"plan": "professional"}`,
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Action:      "login",
			Entity:      "session",
			Description: "Usuario 'Maria Santos' realizou login",
			UserID:      &techManagerSP.ID,
			CompanyID:   &techSolutions.ID,
			IPAddress:   "191.7.200.150",
			UserAgent:   "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Safari/604.1",
			Method:      "POST",
			Path:        "/api/v1/auth/login",
		},
		// Industria ABC logs
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -3),
			UpdatedAt:   now,
			Action:      "create",
			Entity:      "unit",
			EntityID:    &indFilialUnit.ID,
			Description: "Unidade 'Centro de Distribuicao' foi criada",
			UserID:      &indGestor.ID,
			CompanyID:   &industriaABC.ID,
			IPAddress:   "201.17.45.89",
			Method:      "POST",
			Path:        "/api/v1/admin/units",
		},
		{
			ID:          primitive.NewObjectID(),
			CreatedAt:   now.AddDate(0, 0, -1),
			UpdatedAt:   now,
			Action:      "delete",
			Entity:      "user",
			Description: "Usuario 'Funcionario Teste' foi removido",
			UserID:      &indGestor.ID,
			CompanyID:   &industriaABC.ID,
			IPAddress:   "201.17.45.89",
			Method:      "DELETE",
			Path:        "/api/v1/admin/users/xxx",
		},
	}

	logsCol := db.Collection("audit_logs")
	logsInterface := make([]interface{}, len(logs))
	for i, l := range logs {
		logsInterface[i] = l
	}
	if _, err := logsCol.InsertMany(ctx, logsInterface); err != nil {
		log.Fatalf("Failed to seed audit logs: %v", err)
	}
	logger.Infof("  + Created %d audit logs", len(logs))
}

// ============================================
// SUMMARY
// ============================================

func printSummary() {
	fmt.Println("")
	fmt.Println("===========================================")
	fmt.Println("       SEED COMPLETED SUCCESSFULLY!        ")
	fmt.Println("===========================================")
	fmt.Println("")
	fmt.Println("PLANS:")
	fmt.Println("  - Starter:      R$ 99/mes  (10 users, 1 unit)")
	fmt.Println("  - Professional: R$ 299/mes (50 users, 5 units) [POPULAR]")
	fmt.Println("  - Enterprise:   R$ 999/mes (unlimited)")
	fmt.Println("")
	fmt.Println("COMPANIES:")
	fmt.Println("  1. Tech Solutions Ltda (Professional, Active)")
	fmt.Println("     - 3 units: SP, RJ, BH")
	fmt.Println("     - 8 users: 1 gestor, 2 managers, 5 employees")
	fmt.Println("")
	fmt.Println("  2. Industria ABC S.A. (Enterprise, Active)")
	fmt.Println("     - 2 units: Fabrica, CD")
	fmt.Println("     - 5 users: 1 gestor, 1 manager, 3 employees")
	fmt.Println("")
	fmt.Println("  3. Startup XYZ (Starter, Trial)")
	fmt.Println("     - 1 unit: HQ Salvador")
	fmt.Println("     - 3 users: 1 gestor, 2 employees")
	fmt.Println("")
	fmt.Println("LOGIN CREDENTIALS:")
	fmt.Println("  SuperAdmin:")
	fmt.Println("    Email:    superadmin@prazzo.com")
	fmt.Println("    Password: Demo@123456")
	fmt.Println("")
	fmt.Println("  Tech Solutions (Gestor):")
	fmt.Println("    Email:    admin@techsolutions.com.br")
	fmt.Println("    Password: Demo@123456")
	fmt.Println("")
	fmt.Println("  Tech Solutions (Manager SP):")
	fmt.Println("    Email:    maria@techsolutions.com.br")
	fmt.Println("    Password: Demo@123456")
	fmt.Println("")
	fmt.Println("  Tech Solutions (Employee):")
	fmt.Println("    Email:    joao@techsolutions.com.br")
	fmt.Println("    PIN:      123456")
	fmt.Println("")
	fmt.Println("  Industria ABC (Gestor):")
	fmt.Println("    Email:    admin@industriaabc.com.br")
	fmt.Println("    Password: Demo@123456")
	fmt.Println("")
	fmt.Println("  Startup XYZ (Gestor):")
	fmt.Println("    Email:    admin@startupxyz.io")
	fmt.Println("    Password: Demo@123456")
	fmt.Println("")
	fmt.Println("EMPLOYEE PINs:")
	fmt.Println("  - 123456 (Joao, Juliana, Jose, Gabriel)")
	fmt.Println("  - 654321 (Fernanda, Antonio, Larissa)")
	fmt.Println("  - 111111 (Pedro, Paulo)")
	fmt.Println("  - 222222 (Lucas)")
	fmt.Println("")
	fmt.Println("===========================================")
	fmt.Println("")

	// Exit with success
	os.Exit(0)
}
