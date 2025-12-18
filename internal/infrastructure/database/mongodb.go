package database

import (
	"context"
	"fmt"
	"time"

	"prazzo-api/pkg/config"
	"prazzo-api/pkg/logger"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client *mongo.Client
	DB     *mongo.Database
)

// Connect estabelece a conexão com o MongoDB
func Connect(cfg config.MongoConfig) (*mongo.Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Configurar opções do cliente
	clientOptions := options.Client().
		ApplyURI(cfg.URI).
		SetMinPoolSize(cfg.MinPoolSize).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetServerSelectionTimeout(5 * time.Second).
		SetConnectTimeout(10 * time.Second)

	// Conectar ao MongoDB
	var err error
	client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Verificar a conexão
	if err = client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	logger.Info("Successfully connected to MongoDB")

	// Obter referência do banco de dados
	DB = client.Database(cfg.Database)

	// Criar índices
	if err := CreateIndexes(DB); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	logger.Info("MongoDB indexes created successfully")

	return DB, nil
}

// CreateIndexes cria todos os índices necessários para as coleções
func CreateIndexes(db *mongo.Database) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Índices para Users
	usersIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "company_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "unit_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "role", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("users").Indexes().CreateMany(ctx, usersIndexes); err != nil {
		return fmt.Errorf("failed to create users indexes: %w", err)
	}

	// Índices para Companies
	companiesIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "cnpj", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("companies").Indexes().CreateMany(ctx, companiesIndexes); err != nil {
		return fmt.Errorf("failed to create companies indexes: %w", err)
	}

	// Índices para Units
	unitsIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "company_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "code", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "company_id", Value: 1},
				{Key: "code", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("units").Indexes().CreateMany(ctx, unitsIndexes); err != nil {
		return fmt.Errorf("failed to create units indexes: %w", err)
	}

	// Índices para Tasks
	tasksIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "company_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "unit_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "assigned_to_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "due_date", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "priority", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "company_id", Value: 1},
				{Key: "status", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "assigned_to_id", Value: 1},
				{Key: "status", Value: 1},
			},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("tasks").Indexes().CreateMany(ctx, tasksIndexes); err != nil {
		return fmt.Errorf("failed to create tasks indexes: %w", err)
	}

	// Índices para Task Executions
	taskExecutionsIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "task_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "completed_by_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "task_id", Value: 1},
				{Key: "completed_at", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("task_executions").Indexes().CreateMany(ctx, taskExecutionsIndexes); err != nil {
		return fmt.Errorf("failed to create task_executions indexes: %w", err)
	}

	// Índices para Task Photos
	taskPhotosIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "execution_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "uploaded_by_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("task_photos").Indexes().CreateMany(ctx, taskPhotosIndexes); err != nil {
		return fmt.Errorf("failed to create task_photos indexes: %w", err)
	}

	// Índices para Notifications
	notificationsIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "is_read", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "is_read", Value: 1},
			},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("notifications").Indexes().CreateMany(ctx, notificationsIndexes); err != nil {
		return fmt.Errorf("failed to create notifications indexes: %w", err)
	}

	// Índices para Audit Logs
	auditLogsIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "company_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "action", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "entity", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
		{
			Keys: bson.D{
				{Key: "company_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
		},
	}
	if _, err := db.Collection("audit_logs").Indexes().CreateMany(ctx, auditLogsIndexes); err != nil {
		return fmt.Errorf("failed to create audit_logs indexes: %w", err)
	}

	// Índices para Invoices
	invoicesIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "company_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "company_id", Value: 1},
				{Key: "status", Value: 1},
			},
		},
		{
			Keys: bson.D{{Key: "issue_date", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "due_date", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "deleted_at", Value: 1}},
		},
	}
	if _, err := db.Collection("invoices").Indexes().CreateMany(ctx, invoicesIndexes); err != nil {
		return fmt.Errorf("failed to create invoices indexes: %w", err)
	}

	// Índices para Password Reset Tokens
	passwordResetTokensIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "used_at", Value: 1},
			},
		},
		// TTL Index para deletar automaticamente tokens expirados após 24 horas
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(86400), // 24 horas
		},
	}
	if _, err := db.Collection("password_reset_tokens").Indexes().CreateMany(ctx, passwordResetTokensIndexes); err != nil {
		return fmt.Errorf("failed to create password_reset_tokens indexes: %w", err)
	}

	logger.Info("All MongoDB indexes created successfully")
	return nil
}

// Close fecha a conexão com o MongoDB
func Close() error {
	if client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
	}

	logger.Info("Successfully disconnected from MongoDB")
	return nil
}

// GetCollection retorna uma coleção do banco de dados
func GetCollection(name string) *mongo.Collection {
	if DB == nil {
		logger.Error("Database is not initialized")
		return nil
	}
	return DB.Collection(name)
}

// HealthCheck verifica se a conexão com o MongoDB está ativa
func HealthCheck() error {
	if client == nil {
		return fmt.Errorf("MongoDB client is not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("MongoDB health check failed: %w", err)
	}

	return nil
}
