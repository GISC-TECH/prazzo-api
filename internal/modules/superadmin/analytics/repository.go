package analytics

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

// GetTotalCompanies returns total companies
func (r *Repository) GetTotalCompanies(ctx context.Context) (int64, error) {
	return r.db.Collection("companies").CountDocuments(ctx, bson.M{"deleted_at": nil})
}

// GetTotalUsers returns total users
func (r *Repository) GetTotalUsers(ctx context.Context) (int64, error) {
	return r.db.Collection("users").CountDocuments(ctx, bson.M{"deleted_at": nil})
}

// GetTotalTasks returns total tasks
func (r *Repository) GetTotalTasks(ctx context.Context) (int64, error) {
	return r.db.Collection("tasks").CountDocuments(ctx, bson.M{"deleted_at": nil})
}

// GetCompletedTasks returns completed tasks
func (r *Repository) GetCompletedTasks(ctx context.Context) (int64, error) {
	return r.db.Collection("tasks").CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"status":     "completed",
	})
}

// GetActiveUsersToday returns users who logged in today
func (r *Repository) GetActiveUsersToday(ctx context.Context) (int64, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return r.db.Collection("users").CountDocuments(ctx, bson.M{
		"deleted_at":    nil,
		"last_login_at": bson.M{"$gte": startOfDay},
	})
}

// GetTasksCreatedToday returns tasks created today
func (r *Repository) GetTasksCreatedToday(ctx context.Context) (int64, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return r.db.Collection("tasks").CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": startOfDay},
	})
}

// GetTasksByStatus returns task count grouped by status
func (r *Repository) GetTasksByStatus(ctx context.Context) ([]TaskStatusDTO, error) {
	tasksCol := r.db.Collection("tasks")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil}}},
		{{"$group", bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"count": -1}}},
	}

	cursor, err := tasksCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []TaskStatusDTO
	for cursor.Next(ctx) {
		var result struct {
			Status string `bson:"_id"`
			Count  int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		status := result.Status
		if status == "" {
			status = "pending"
		}
		results = append(results, TaskStatusDTO{
			Status: status,
			Count:  result.Count,
		})
	}

	return results, nil
}

// GetTopCompaniesUsage returns usage for top companies
func (r *Repository) GetTopCompaniesUsage(ctx context.Context) ([]CompanyUsageDTO, error) {
	companiesCol := r.db.Collection("companies")
	usersCol := r.db.Collection("users")
	tasksCol := r.db.Collection("tasks")

	cursor, err := companiesCol.Find(ctx, bson.M{
		"deleted_at": nil,
		"status":     "active",
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []CompanyUsageDTO
	for cursor.Next(ctx) {
		var company struct {
			ID   primitive.ObjectID `bson:"_id"`
			Name string             `bson:"name"`
		}
		if err := cursor.Decode(&company); err != nil {
			continue
		}

		usersCount, _ := usersCol.CountDocuments(ctx, bson.M{
			"company_id": company.ID,
			"deleted_at": nil,
		})

		tasksCount, _ := tasksCol.CountDocuments(ctx, bson.M{
			"company_id": company.ID,
			"deleted_at": nil,
		})

		completedTasks, _ := tasksCol.CountDocuments(ctx, bson.M{
			"company_id": company.ID,
			"deleted_at": nil,
			"status":     "completed",
		})

		var completionRate float64
		if tasksCount > 0 {
			completionRate = float64(completedTasks) / float64(tasksCount) * 100
		}

		results = append(results, CompanyUsageDTO{
			CompanyID:      company.ID.Hex(),
			CompanyName:    company.Name,
			UsersCount:     usersCount,
			TasksCount:     tasksCount,
			CompletionRate: completionRate,
		})
	}

	// Sort by tasks count and take top 10
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].TasksCount > results[i].TasksCount {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if len(results) > 10 {
		results = results[:10]
	}

	return results, nil
}
