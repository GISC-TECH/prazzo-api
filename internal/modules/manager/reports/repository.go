package reports

import (
	"context"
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

// CountTasks conta tarefas com filtros
func (r *Repository) CountTasks(ctx context.Context, companyID primitive.ObjectID, filters bson.M) (int64, error) {
	collection := r.db.Collection("tasks")

	filters["company_id"] = companyID
	filters["deleted_at"] = nil

	return collection.CountDocuments(ctx, filters)
}

// CountOverdueTasks conta tarefas atrasadas
func (r *Repository) CountOverdueTasks(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time) (int64, error) {
	collection := r.db.Collection("tasks")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
		"status":     "active",
		"due_date": bson.M{
			"$lt":  time.Now(),
			"$gte": startDate,
			"$lte": endDate,
		},
	}

	return collection.CountDocuments(ctx, filter)
}

// GetTaskCountByPriority conta tarefas por prioridade
func (r *Repository) GetTaskCountByPriority(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time) ([]PriorityCount, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
			"created_at": bson.M{
				"$gte": startDate,
				"$lte": endDate,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$priority",
			"count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []PriorityCount
	for cursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		results = append(results, PriorityCount{
			Priority: result.ID,
			Count:    result.Count,
		})
	}

	return results, nil
}

// GetTaskCountByStatus conta tarefas por status
func (r *Repository) GetTaskCountByStatus(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time) ([]StatusCount, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
			"created_at": bson.M{
				"$gte": startDate,
				"$lte": endDate,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []StatusCount
	for cursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		results = append(results, StatusCount{
			Status: result.ID,
			Count:  result.Count,
		})
	}

	return results, nil
}

// GetTaskCountByUnit conta tarefas por unidade
func (r *Repository) GetTaskCountByUnit(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time) ([]bson.M, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
			"created_at": bson.M{
				"$gte": startDate,
				"$lte": endDate,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$unit_id",
			"count": bson.M{"$sum": 1},
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "units",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "unit",
		}}},
		{{Key: "$unwind", Value: "$unit"}},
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

// CountExecutions conta execuções com filtros
func (r *Repository) CountExecutions(ctx context.Context, taskIDs []primitive.ObjectID, filters bson.M) (int64, error) {
	collection := r.db.Collection("task_executions")

	filters["task_id"] = bson.M{"$in": taskIDs}
	filters["deleted_at"] = nil

	return collection.CountDocuments(ctx, filters)
}

// GetTaskIDsByCompany busca IDs de tarefas da empresa
func (r *Repository) GetTaskIDsByCompany(ctx context.Context, companyID primitive.ObjectID, startDate, endDate time.Time) ([]primitive.ObjectID, error) {
	collection := r.db.Collection("tasks")

	cursor, err := collection.Find(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var taskIDs []primitive.ObjectID
	for cursor.Next(ctx) {
		var task struct {
			ID primitive.ObjectID `bson:"_id"`
		}
		if err := cursor.Decode(&task); err != nil {
			continue
		}
		taskIDs = append(taskIDs, task.ID)
	}

	return taskIDs, nil
}
