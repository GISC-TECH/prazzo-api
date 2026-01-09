package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"prazzo-api/internal/core/domain"
	"prazzo-api/internal/infrastructure/database"
	"prazzo-api/internal/shared/utils"
	"prazzo-api/pkg/config"
	"prazzo-api/pkg/logger"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func main() {
	// Carregar configurações
	cfg := config.Load()

	// Inicializar logger
	logger.Init("info", "text")
	logger.Info("Starting seed script...")

	// Conectar ao MongoDB
	db, err := database.Connect(cfg.Mongo)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.Close()

	logger.Info("Creating seed data...")

	ctx := context.Background()

	// 1. Criar empresa de demonstração
	company := &domain.Company{
		ID:                 primitive.NewObjectID(),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Name:               "Empresa Demo Prazzo",
		TradeName:          "Prazzo Demo",
		CNPJ:               "12.345.678/0001-90",
		Email:              "contato@prazzodemo.com",
		Phone:              "(71) 3333-4444",
		Address:            "Av. Tancredo Neves, 1234",
		City:               "Salvador",
		State:              "BA",
		ZipCode:            "41820-000",
		Country:            "Brasil",
		Plan:               "pro",
		MaxUsers:           50,
		MaxUnits:           10,
		MaxTasks:           1000,
		MaxStorageMB:       5000,
		Status:             "active",
		SubscriptionStatus: "active",
		MonthlyPrice:       299.90,
	}

	companiesCol := db.Collection(company.CollectionName())
	if _, err := companiesCol.InsertOne(ctx, company); err != nil {
		log.Fatalf("Failed to create company: %v", err)
	}
	logger.Infof("✓ Company created: %s (ID: %s)", company.Name, company.ID.Hex())

	// 2. Criar unidade
	unit := &domain.Unit{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		CompanyID: company.ID,
		Name:      "Pituba",
		Code:      "PIT-01",
		Email:     "pituba@prazzodemo.com",
		Phone:     "(71) 3333-4445",
		Address: &domain.UnitAddress{
			Street:       "Av. Paulo VI",
			Number:       "1234",
			Neighborhood: "Pituba",
			City:         "Salvador",
			State:        "BA",
			ZipCode:      "41810-000",
		},
		Status: "active",
	}

	unitsCol := db.Collection(unit.CollectionName())
	if _, err := unitsCol.InsertOne(ctx, unit); err != nil {
		log.Fatalf("Failed to create unit: %v", err)
	}
	logger.Infof("✓ Unit created: %s (ID: %s)", unit.Name, unit.ID.Hex())

	// 3. Criar usuários

	// Admin
	adminPassword, _ := utils.HashPassword("admin123")
	admin := &domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		CompanyID: company.ID,
		Name:      "Administrador Sistema",
		Email:     "admin@prazzodemo.com",
		Password:  adminPassword,
		Phone:     "(71) 99999-0001",
		Role:      "admin",
		Status:    "active",
		IsGuest:   false,
	}

	usersCol := db.Collection(admin.CollectionName())
	if _, err := usersCol.InsertOne(ctx, admin); err != nil {
		log.Fatalf("Failed to create admin: %v", err)
	}
	logger.Infof("✓ Admin created: %s (Email: %s, Password: admin123)", admin.Name, admin.Email)

	// Manager
	managerPassword, _ := utils.HashPassword("manager123")
	manager := &domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		CompanyID: company.ID,
		UnitID:    unit.ID,
		Name:      "João Silva - Gestor",
		Email:     "gestor@prazzodemo.com",
		Password:  managerPassword,
		Phone:     "(71) 99999-0002",
		Role:      "manager",
		Status:    "active",
		IsGuest:   false,
	}

	if _, err := usersCol.InsertOne(ctx, manager); err != nil {
		log.Fatalf("Failed to create manager: %v", err)
	}
	logger.Infof("✓ Manager created: %s (Email: %s, Password: manager123)", manager.Name, manager.Email)

	// Employees
	employeePIN, _ := utils.HashPIN("123456")
	employees := []domain.User{
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			CompanyID: company.ID,
			UnitID:    unit.ID,
			Name:      "Maria Santos",
			Email:     "maria@prazzodemo.com",
			Password:  employeePIN,
			PIN:       employeePIN,
			Phone:     "(71) 99999-0003",
			Role:      "employee",
			Status:    "active",
			IsGuest:   false,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			CompanyID: company.ID,
			UnitID:    unit.ID,
			Name:      "Pedro Oliveira",
			Email:     "pedro@prazzodemo.com",
			Password:  employeePIN,
			PIN:       employeePIN,
			Phone:     "(71) 99999-0004",
			Role:      "employee",
			Status:    "active",
			IsGuest:   false,
		},
		{
			ID:        primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			CompanyID: company.ID,
			UnitID:    unit.ID,
			Name:      "Ana Costa",
			Email:     "ana@prazzodemo.com",
			Password:  employeePIN,
			PIN:       employeePIN,
			Phone:     "(71) 99999-0005",
			Role:      "employee",
			Status:    "active",
			IsGuest:   false,
		},
	}

	for _, emp := range employees {
		if _, err := usersCol.InsertOne(ctx, emp); err != nil {
			log.Fatalf("Failed to create employee: %v", err)
		}
		logger.Infof("✓ Employee created: %s (PIN: 123456)", emp.Name)
	}

	// 4. Criar tarefas de exemplo
	now := time.Now()
	tomorrow := now.AddDate(0, 0, 1)
	yesterday := now.AddDate(0, 0, -1)

	tasks := []domain.Task{
		{
			ID:             primitive.NewObjectID(),
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
			CompanyID:      company.ID,
			UnitID:         unit.ID,
			CreatedByID:    manager.ID,
			AssignedToID:   &employees[0].ID,
			Title:          "Fechamento dos caixas - Turno 01",
			Description:    "Realizar o fechamento de todos os caixas do turno da manhã",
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
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
			CompanyID:      company.ID,
			UnitID:         unit.ID,
			CreatedByID:    manager.ID,
			AssignedToID:   &employees[1].ID,
			Title:          "Limpeza da loja",
			Description:    "Limpeza geral da loja incluindo vitrines e provadores",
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
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
			CompanyID:      company.ID,
			UnitID:         unit.ID,
			CreatedByID:    manager.ID,
			AssignedToID:   &employees[2].ID,
			Title:          "Conferência de estoque",
			Description:    "Conferir estoque de produtos em falta e fazer pedido",
			OccurrenceType: "date",
			DueDate:        &yesterday,
			DueTime:        "18:00",
			Priority:       "urgent",
			Category:       "Estoque",
			RequirePhoto:   false,
			RequireNote:    true,
			IsRecurring:    false,
			Status:         "active",
		},
	}

	tasksCol := db.Collection("tasks")
	for _, task := range tasks {
		if _, err := tasksCol.InsertOne(ctx, task); err != nil {
			log.Fatalf("Failed to create task: %v", err)
		}
		logger.Infof("✓ Task created: %s", task.Title)
	}

	logger.Info("")
	logger.Info("===========================================")
	logger.Info("Seed completed successfully!")
	logger.Info("===========================================")
	logger.Info("")
	logger.Info("Login credentials:")
	logger.Info("  Admin:   admin@prazzodemo.com    / admin123")
	logger.Info("  Manager: gestor@prazzodemo.com   / manager123")
	logger.Info("  Employee PIN: 123456")
	logger.Info("")
	logger.Info("Company: " + company.Name)
	logger.Info(fmt.Sprintf("  - %d units", 1))
	logger.Info(fmt.Sprintf("  - %d users (1 admin, 1 manager, %d employees)", len(employees)+2, len(employees)))
	logger.Info(fmt.Sprintf("  - %d tasks", len(tasks)))
	logger.Info("")
	logger.Info("MongoDB Database: " + cfg.Mongo.Database)
	logger.Info("MongoDB URI: " + cfg.Mongo.URI)
	logger.Info("")
}
