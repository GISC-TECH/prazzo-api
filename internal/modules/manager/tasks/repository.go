package tasks

import (
	"context"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// GetTasks lista tarefas com filtros
func (r *Repository) GetTasks(ctx context.Context, companyID primitive.ObjectID, filters bson.M, page, limit int) ([]*domain.Task, int64, error) {
	collection := r.db.Collection("tasks")

	filters["company_id"] = companyID
	filters["deleted_at"] = nil

	// Contagem total
	total, err := collection.CountDocuments(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

	// Paginação
	skip := (page - 1) * limit
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(ctx, filters, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var tasks []*domain.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// GetTaskByID busca tarefa por ID
func (r *Repository) GetTaskByID(ctx context.Context, taskID primitive.ObjectID) (*domain.Task, error) {
	collection := r.db.Collection("tasks")

	var task domain.Task
	err := collection.FindOne(ctx, bson.M{
		"_id":        taskID,
		"deleted_at": nil,
	}).Decode(&task)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &task, err
}

// CreateTask cria nova tarefa
func (r *Repository) CreateTask(ctx context.Context, task *domain.Task) error {
	collection := r.db.Collection("tasks")

	now := time.Now()
	task.CreatedAt = now
	task.UpdatedAt = now

	result, err := collection.InsertOne(ctx, task)
	if err != nil {
		return err
	}

	task.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// UpdateTask atualiza tarefa
func (r *Repository) UpdateTask(ctx context.Context, taskID primitive.ObjectID, update bson.M) error {
	collection := r.db.Collection("tasks")

	update["updated_at"] = time.Now()

	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": taskID, "deleted_at": nil},
		bson.M{"$set": update},
	)

	return err
}

// DeleteTask soft delete de tarefa
func (r *Repository) DeleteTask(ctx context.Context, taskID primitive.ObjectID) error {
	collection := r.db.Collection("tasks")

	now := time.Now()
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": taskID, "deleted_at": nil},
		bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}},
	)

	return err
}

// GetTaskExecutions busca execuções de uma tarefa
func (r *Repository) GetTaskExecutions(ctx context.Context, taskID primitive.ObjectID) ([]*domain.TaskExecution, error) {
	collection := r.db.Collection("task_executions")

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(ctx, bson.M{
		"task_id":    taskID,
		"deleted_at": nil,
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var executions []*domain.TaskExecution
	if err := cursor.All(ctx, &executions); err != nil {
		return nil, err
	}

	return executions, nil
}

// GetTaskPhotos busca fotos de uma execução
func (r *Repository) GetTaskPhotos(ctx context.Context, executionID primitive.ObjectID) ([]*domain.TaskPhoto, error) {
	collection := r.db.Collection("task_photos")

	cursor, err := collection.Find(ctx, bson.M{
		"execution_id": executionID,
		"deleted_at":   nil,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var photos []*domain.TaskPhoto
	if err := cursor.All(ctx, &photos); err != nil {
		return nil, err
	}

	return photos, nil
}

// GetUnitByID busca unidade por ID
func (r *Repository) GetUnitByID(ctx context.Context, unitID primitive.ObjectID) (*domain.Unit, error) {
	collection := r.db.Collection("units")

	var unit domain.Unit
	err := collection.FindOne(ctx, bson.M{
		"_id":        unitID,
		"deleted_at": nil,
	}).Decode(&unit)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &unit, err
}

// GetUserByID busca usuário por ID
func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*domain.User, error) {
	collection := r.db.Collection("users")

	var user domain.User
	err := collection.FindOne(ctx, bson.M{
		"_id":        userID,
		"deleted_at": nil,
	}).Decode(&user)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &user, err
}

// GetPendingExtensions busca solicitações de prorrogação pendentes
func (r *Repository) GetPendingExtensions(ctx context.Context, taskID primitive.ObjectID) ([]*domain.TaskExecution, error) {
	collection := r.db.Collection("task_executions")

	cursor, err := collection.Find(ctx, bson.M{
		"task_id":             taskID,
		"extension_requested": true,
		"extension_status":    "pending",
		"deleted_at":          nil,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var executions []*domain.TaskExecution
	if err := cursor.All(ctx, &executions); err != nil {
		return nil, err
	}

	return executions, nil
}

// GetExecutionByID busca execução por ID
func (r *Repository) GetExecutionByID(ctx context.Context, executionID primitive.ObjectID) (*domain.TaskExecution, error) {
	collection := r.db.Collection("task_executions")

	var execution domain.TaskExecution
	err := collection.FindOne(ctx, bson.M{
		"_id":        executionID,
		"deleted_at": nil,
	}).Decode(&execution)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &execution, err
}

// UpdateExecution atualiza execução
func (r *Repository) UpdateExecution(ctx context.Context, executionID primitive.ObjectID, update bson.M) error {
	collection := r.db.Collection("task_executions")

	update["updated_at"] = time.Now()

	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": executionID, "deleted_at": nil},
		bson.M{"$set": update},
	)

	return err
}

// CreateNotification cria notificação
func (r *Repository) CreateNotification(ctx context.Context, notification *domain.Notification) error {
	collection := r.db.Collection("notifications")

	now := time.Now()
	notification.CreatedAt = now
	notification.UpdatedAt = now

	result, err := collection.InsertOne(ctx, notification)
	if err != nil {
		return err
	}

	notification.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetAllTaskPhotos busca todas as fotos de uma tarefa (de todas as execuções)
func (r *Repository) GetAllTaskPhotos(ctx context.Context, taskID primitive.ObjectID) ([]*domain.TaskPhoto, error) {
	// Primeiro buscar todas as execuções da tarefa
	executions, err := r.GetTaskExecutions(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if len(executions) == 0 {
		return []*domain.TaskPhoto{}, nil
	}

	// Coletar IDs das execuções
	executionIDs := make([]primitive.ObjectID, len(executions))
	for i, exec := range executions {
		executionIDs[i] = exec.ID
	}

	// Buscar fotos
	collection := r.db.Collection("task_photos")
	cursor, err := collection.Find(ctx, bson.M{
		"execution_id": bson.M{"$in": executionIDs},
		"deleted_at":   nil,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var photos []*domain.TaskPhoto
	if err := cursor.All(ctx, &photos); err != nil {
		return nil, err
	}

	return photos, nil
}
