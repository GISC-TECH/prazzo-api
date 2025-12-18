package dashboard

import (
	"context"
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

// GetTaskCountByStatus conta tarefas por status
func (r *Repository) GetTaskCountByStatus(ctx context.Context, companyID primitive.ObjectID) ([]TaskStatusCount, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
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

	var results []TaskStatusCount
	for cursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		results = append(results, TaskStatusCount{
			Status: result.ID,
			Count:  result.Count,
		})
	}

	return results, nil
}

// GetTaskCountByPriority conta tarefas por prioridade
func (r *Repository) GetTaskCountByPriority(ctx context.Context, companyID primitive.ObjectID) ([]TaskPriorityCount, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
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

	var results []TaskPriorityCount
	for cursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		results = append(results, TaskPriorityCount{
			Priority: result.ID,
			Count:    result.Count,
		})
	}

	return results, nil
}

// CountTasks conta total de tarefas
func (r *Repository) CountTasks(ctx context.Context, companyID primitive.ObjectID, filter bson.M) (int64, error) {
	collection := r.db.Collection("tasks")

	filter["company_id"] = companyID
	filter["deleted_at"] = nil

	return collection.CountDocuments(ctx, filter)
}

// CountOverdueTasks conta tarefas atrasadas
func (r *Repository) CountOverdueTasks(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("tasks")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
		"status":     "active",
		"due_date":   bson.M{"$lt": time.Now()},
	}

	return collection.CountDocuments(ctx, filter)
}

// CountUnits conta total de unidades
func (r *Repository) CountUnits(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("units")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}

	return collection.CountDocuments(ctx, filter)
}

// CountEmployees conta total de funcionários
func (r *Repository) CountEmployees(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("users")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
		"role":       "employee",
	}

	return collection.CountDocuments(ctx, filter)
}

// CountPendingExtensions conta solicitações de prorrogação pendentes
func (r *Repository) CountPendingExtensions(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("task_executions")

	// Primeiro, buscar task_ids da empresa
	taskCollection := r.db.Collection("tasks")
	cursor, err := taskCollection.Find(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
	if err != nil {
		return 0, err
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

	if len(taskIDs) == 0 {
		return 0, nil
	}

	filter := bson.M{
		"task_id":             bson.M{"$in": taskIDs},
		"extension_requested": true,
		"extension_status":    "pending",
		"deleted_at":          nil,
	}

	return collection.CountDocuments(ctx, filter)
}

// GetRecentExecutions busca execuções recentes para atividades
func (r *Repository) GetRecentExecutions(ctx context.Context, companyID primitive.ObjectID, limit int) ([]bson.M, error) {
	collection := r.db.Collection("task_executions")

	// Primeiro, buscar task_ids da empresa
	taskCollection := r.db.Collection("tasks")
	cursor, err := taskCollection.Find(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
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

	if len(taskIDs) == 0 {
		return []bson.M{}, nil
	}

	// Buscar execuções com lookup de task e user
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"task_id":    bson.M{"$in": taskIDs},
			"deleted_at": nil,
			"status":     bson.M{"$in": bson.A{"completed", "late"}},
		}}},
		{{Key: "$sort", Value: bson.M{"created_at": -1}}},
		{{Key: "$limit", Value: limit}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "tasks",
			"localField":   "task_id",
			"foreignField": "_id",
			"as":           "task",
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "users",
			"localField":   "completed_by_id",
			"foreignField": "_id",
			"as":           "user",
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$task",
			"preserveNullAndEmptyArrays": true,
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$user",
			"preserveNullAndEmptyArrays": true,
		}}},
	}

	execCursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer execCursor.Close(ctx)

	var results []bson.M
	if err := execCursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

// GetRecentTasks busca tarefas recém criadas
func (r *Repository) GetRecentTasks(ctx context.Context, companyID primitive.ObjectID, limit int) ([]bson.M, error) {
	collection := r.db.Collection("tasks")

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := collection.Find(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}, opts)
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

// GetRecentTasksForDashboard busca tarefas recentes com lookup de unit e assignee
func (r *Repository) GetRecentTasksForDashboard(ctx context.Context, companyID primitive.ObjectID, limit int) ([]bson.M, error) {
	collection := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"company_id": companyID,
			"deleted_at": nil,
		}}},
		{{Key: "$sort", Value: bson.M{"updated_at": -1}}},
		{{Key: "$limit", Value: limit}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "units",
			"localField":   "unit_id",
			"foreignField": "_id",
			"as":           "unit",
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "users",
			"localField":   "assigned_to_id",
			"foreignField": "_id",
			"as":           "assignee",
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$unit",
			"preserveNullAndEmptyArrays": true,
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$assignee",
			"preserveNullAndEmptyArrays": true,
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

// GetTeamPerformance retorna performance de cada membro da equipe
func (r *Repository) GetTeamPerformance(ctx context.Context, companyID primitive.ObjectID) ([]TeamPerformanceResponse, error) {
	usersCollection := r.db.Collection("users")
	tasksCollection := r.db.Collection("tasks")

	// Buscar todos os funcionários da empresa
	cursor, err := usersCollection.Find(ctx, bson.M{
		"company_id": companyID,
		"role":       bson.M{"$in": bson.A{"employee", "manager"}},
		"deleted_at": nil,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []TeamPerformanceResponse
	for cursor.Next(ctx) {
		var user struct {
			ID    primitive.ObjectID `bson:"_id"`
			Name  string             `bson:"name"`
			Email string             `bson:"email"`
		}
		if err := cursor.Decode(&user); err != nil {
			continue
		}

		// Contar tarefas do usuário
		totalTasks, _ := tasksCollection.CountDocuments(ctx, bson.M{
			"assigned_to_id": user.ID,
			"deleted_at":     nil,
		})

		completedTasks, _ := tasksCollection.CountDocuments(ctx, bson.M{
			"assigned_to_id": user.ID,
			"status":         "completed",
			"deleted_at":     nil,
		})

		pendingTasks, _ := tasksCollection.CountDocuments(ctx, bson.M{
			"assigned_to_id": user.ID,
			"status":         bson.M{"$in": bson.A{"active", "pending", "in_progress"}},
			"deleted_at":     nil,
		})

		overdueTasks, _ := tasksCollection.CountDocuments(ctx, bson.M{
			"assigned_to_id": user.ID,
			"status":         "overdue",
			"deleted_at":     nil,
		})

		completionRate := 0.0
		if totalTasks > 0 {
			completionRate = float64(completedTasks) / float64(totalTasks) * 100
		}

		// On time rate - simplificado (tarefas completadas / total - overdue)
		onTimeRate := 0.0
		totalNonOverdue := totalTasks - overdueTasks
		if totalNonOverdue > 0 {
			onTimeRate = float64(completedTasks) / float64(totalNonOverdue) * 100
			if onTimeRate > 100 {
				onTimeRate = 100
			}
		}

		results = append(results, TeamPerformanceResponse{
			UserID:         user.ID.Hex(),
			UserName:       user.Name,
			UserEmail:      user.Email,
			TotalTasks:     totalTasks,
			CompletedTasks: completedTasks,
			PendingTasks:   pendingTasks,
			OverdueTasks:   overdueTasks,
			CompletionRate: completionRate,
			OnTimeRate:     onTimeRate,
		})
	}

	return results, nil
}
