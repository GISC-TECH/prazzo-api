package analytics

import (
	"context"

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

// CountTasks conta tarefas com filtros
func (r *Repository) CountTasks(ctx context.Context, companyID primitive.ObjectID, filters bson.M) (int64, error) {
	collection := r.db.Collection("tasks")

	filters["company_id"] = companyID
	filters["deleted_at"] = nil

	return collection.CountDocuments(ctx, filters)
}

// CountEmployees conta funcionários
func (r *Repository) CountEmployees(ctx context.Context, companyID primitive.ObjectID, filters bson.M) (int64, error) {
	collection := r.db.Collection("users")

	filters["company_id"] = companyID
	filters["deleted_at"] = nil
	filters["role"] = "employee"

	return collection.CountDocuments(ctx, filters)
}

// GetEmployeesWithTaskCounts busca funcionários com contagem de tarefas
func (r *Repository) GetEmployeesWithTaskCounts(ctx context.Context, companyID primitive.ObjectID) ([]bson.M, error) {
	collection := r.db.Collection("users")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
			"role":       "employee",
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "tasks",
			"localField":   "_id",
			"foreignField": "assigned_to_id",
			"as":           "tasks",
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "units",
			"localField":   "unit_id",
			"foreignField": "_id",
			"as":           "unit",
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$unit",
			"preserveNullAndEmptyArrays": true,
		}}},
		{{Key: "$addFields", Value: bson.M{
			"total_tasks": bson.M{"$size": "$tasks"},
			"completed_tasks": bson.M{
				"$size": bson.M{
					"$filter": bson.M{
						"input": "$tasks",
						"as":    "task",
						"cond":  bson.M{"$eq": bson.A{"$$task.status", "completed"}},
					},
				},
			},
		}}},
		{{Key: "$project", Value: bson.M{
			"_id":             1,
			"name":            1,
			"unit_name":       "$unit.name",
			"total_tasks":     1,
			"completed_tasks": 1,
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
