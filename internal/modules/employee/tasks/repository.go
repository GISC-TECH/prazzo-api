package tasks

import (
	"context"
	"errors"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	db                   *mongo.Database
	tasksCollection      *mongo.Collection
	executionsCollection *mongo.Collection
	photosCollection     *mongo.Collection
	usersCollection      *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		db:                   db,
		tasksCollection:      db.Collection("tasks"),
		executionsCollection: db.Collection("task_executions"),
		photosCollection:     db.Collection("task_photos"),
		usersCollection:      db.Collection("users"),
	}
}

// GetTasksByUser retorna tarefas atribuídas a um usuário
func (r *Repository) GetTasksByUser(ctx context.Context, userID primitive.ObjectID, status string, page, limit int) ([]domain.Task, int64, error) {
	filter := bson.M{
		"deleted_at": nil,
		"status":     "active",
		"$or": []bson.M{
			{"assigned_to_id": userID},
			{"assigned_to_id": nil}, // Tarefas não atribuídas podem ser vistas por todos
		},
	}

	// Aplicar filtro de status baseado em dueDate
	if status == "overdue" {
		filter["due_date"] = bson.M{"$lt": time.Now()}
	} else if status == "pending" {
		filter["due_date"] = bson.M{"$gte": time.Now()}
	}

	// Contar total
	total, err := r.tasksCollection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Buscar com paginação
	opts := options.Find().
		SetSort(bson.D{{Key: "due_date", Value: 1}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cursor, err := r.tasksCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var tasks []domain.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// GetTaskByID retorna uma tarefa por ID
func (r *Repository) GetTaskByID(ctx context.Context, taskID primitive.ObjectID) (*domain.Task, error) {
	filter := bson.M{
		"_id":        taskID,
		"deleted_at": nil,
	}

	var task domain.Task
	err := r.tasksCollection.FindOne(ctx, filter).Decode(&task)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("task not found")
		}
		return nil, err
	}

	return &task, nil
}

// GetTaskExecution retorna a execução atual de uma tarefa
func (r *Repository) GetTaskExecution(ctx context.Context, taskID primitive.ObjectID) (*domain.TaskExecution, error) {
	filter := bson.M{
		"task_id":    taskID,
		"deleted_at": nil,
	}

	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})

	var execution domain.TaskExecution
	err := r.executionsCollection.FindOne(ctx, filter, opts).Decode(&execution)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Sem execução ainda
		}
		return nil, err
	}

	return &execution, nil
}

// CreateTaskExecution cria uma nova execução de tarefa
func (r *Repository) CreateTaskExecution(ctx context.Context, execution *domain.TaskExecution) error {
	execution.ID = primitive.NewObjectID()
	execution.CreatedAt = time.Now()
	execution.UpdatedAt = time.Now()

	_, err := r.executionsCollection.InsertOne(ctx, execution)
	return err
}

// UpdateTaskExecution atualiza uma execução existente
func (r *Repository) UpdateTaskExecution(ctx context.Context, executionID primitive.ObjectID, update bson.M) error {
	filter := bson.M{"_id": executionID}
	update["updated_at"] = time.Now()

	_, err := r.executionsCollection.UpdateOne(ctx, filter, bson.M{"$set": update})
	return err
}

// CreateTaskPhoto cria um registro de foto de tarefa
func (r *Repository) CreateTaskPhoto(ctx context.Context, photo *domain.TaskPhoto) error {
	photo.ID = primitive.NewObjectID()
	photo.CreatedAt = time.Now()
	photo.UpdatedAt = time.Now()

	_, err := r.photosCollection.InsertOne(ctx, photo)
	return err
}

// GetTaskPhotos retorna todas as fotos de uma execução
func (r *Repository) GetTaskPhotos(ctx context.Context, executionID primitive.ObjectID) ([]domain.TaskPhoto, error) {
	filter := bson.M{
		"execution_id": executionID,
		"deleted_at":   nil,
	}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.photosCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var photos []domain.TaskPhoto
	if err := cursor.All(ctx, &photos); err != nil {
		return nil, err
	}

	return photos, nil
}

// GetCompletedTasksByUser retorna o histórico de tarefas concluídas
func (r *Repository) GetCompletedTasksByUser(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]domain.TaskExecution, int64, error) {
	filter := bson.M{
		"completed_by_id": userID,
		"deleted_at":      nil,
		"status":          bson.M{"$in": []string{"completed", "late"}},
	}

	// Contar total
	total, err := r.executionsCollection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Buscar com paginação
	opts := options.Find().
		SetSort(bson.D{{Key: "completed_at", Value: -1}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cursor, err := r.executionsCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var executions []domain.TaskExecution
	if err := cursor.All(ctx, &executions); err != nil {
		return nil, 0, err
	}

	return executions, total, nil
}

// GetTasksByIDs retorna múltiplas tarefas por IDs
func (r *Repository) GetTasksByIDs(ctx context.Context, taskIDs []primitive.ObjectID) (map[primitive.ObjectID]*domain.Task, error) {
	filter := bson.M{
		"_id":        bson.M{"$in": taskIDs},
		"deleted_at": nil,
	}

	cursor, err := r.tasksCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	tasks := make(map[primitive.ObjectID]*domain.Task)
	for cursor.Next(ctx) {
		var task domain.Task
		if err := cursor.Decode(&task); err != nil {
			return nil, err
		}
		tasks[task.ID] = &task
	}

	return tasks, nil
}

// CountTaskPhotosByExecution conta as fotos de uma execução
func (r *Repository) CountTaskPhotosByExecution(ctx context.Context, executionID primitive.ObjectID) (int64, error) {
	filter := bson.M{
		"execution_id": executionID,
		"deleted_at":   nil,
	}

	return r.photosCollection.CountDocuments(ctx, filter)
}

// GetUserByID retorna um usuário por ID
func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*domain.User, error) {
	filter := bson.M{
		"_id":        userID,
		"deleted_at": nil,
	}

	var user domain.User
	err := r.usersCollection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetExecutionByID retorna uma execução por ID
func (r *Repository) GetExecutionByID(ctx context.Context, executionID primitive.ObjectID) (*domain.TaskExecution, error) {
	filter := bson.M{
		"_id":        executionID,
		"deleted_at": nil,
	}

	var execution domain.TaskExecution
	err := r.executionsCollection.FindOne(ctx, filter).Decode(&execution)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("execution not found")
		}
		return nil, err
	}

	return &execution, nil
}
