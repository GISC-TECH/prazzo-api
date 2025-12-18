package team

import (
	"context"
	"prazzo-api/internal/core/domain"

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

// GetMembers lista membros da equipe
func (r *Repository) GetMembers(ctx context.Context, companyID primitive.ObjectID, filters bson.M, page, limit int) ([]*domain.User, int64, error) {
	collection := r.db.Collection("users")

	filters["company_id"] = companyID
	filters["deleted_at"] = nil

	total, err := collection.CountDocuments(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

	skip := (page - 1) * limit
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "name", Value: 1}})

	cursor, err := collection.Find(ctx, filters, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []*domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, total, nil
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

// CountTasksByUser conta tarefas atribuídas a um usuário
func (r *Repository) CountTasksByUser(ctx context.Context, userID primitive.ObjectID, filters bson.M) (int64, error) {
	collection := r.db.Collection("tasks")

	filters["assigned_to_id"] = userID
	filters["deleted_at"] = nil

	return collection.CountDocuments(ctx, filters)
}

// GetTaskExecutionsByUser busca execuções de um usuário
func (r *Repository) GetTaskExecutionsByUser(ctx context.Context, userID primitive.ObjectID, limit int) ([]*domain.TaskExecution, error) {
	collection := r.db.Collection("task_executions")

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := collection.Find(ctx, bson.M{
		"completed_by_id": userID,
		"deleted_at":      nil,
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

// GetTasksByUser busca tarefas de um usuário
func (r *Repository) GetTasksByUser(ctx context.Context, userID primitive.ObjectID, filters bson.M, page, limit int) ([]*domain.Task, int64, error) {
	collection := r.db.Collection("tasks")

	filters["assigned_to_id"] = userID
	filters["deleted_at"] = nil

	total, err := collection.CountDocuments(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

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
