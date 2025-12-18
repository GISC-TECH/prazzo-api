package calendar

import (
	"context"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// GetTasksByDateRange busca tarefas em um intervalo de datas
func (r *Repository) GetTasksByDateRange(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time, unitID *primitive.ObjectID) ([]*domain.Task, error) {
	collection := r.db.Collection("tasks")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
		"due_date": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}

	if unitID != nil {
		filter["unit_id"] = *unitID
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []*domain.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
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
