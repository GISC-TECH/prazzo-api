package system

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// CheckDatabaseHealth checks database connection
func (r *Repository) CheckDatabaseHealth(ctx context.Context) (*ComponentHealth, error) {
	start := time.Now()

	err := r.db.Client().Ping(ctx, nil)
	latency := float64(time.Since(start).Milliseconds())

	if err != nil {
		return &ComponentHealth{
			Status:  "unhealthy",
			Latency: latency,
			Message: err.Error(),
		}, nil
	}

	status := "healthy"
	if latency > 100 {
		status = "degraded"
	}

	return &ComponentHealth{
		Status:  status,
		Latency: latency,
	}, nil
}

// GetStorageStats returns storage statistics
func (r *Repository) GetStorageStats(ctx context.Context) (*StorageHealth, error) {
	// Get database stats
	result := r.db.RunCommand(ctx, bson.D{{"dbStats", 1}})
	if result.Err() != nil {
		return &StorageHealth{
			Status: "unknown",
		}, nil
	}

	var stats struct {
		DataSize    int64 `bson:"dataSize"`
		StorageSize int64 `bson:"storageSize"`
	}
	if err := result.Decode(&stats); err != nil {
		return &StorageHealth{
			Status: "unknown",
		}, nil
	}

	// Assume 10GB limit for now (can be made configurable)
	totalBytes := int64(10 * 1024 * 1024 * 1024)
	usedBytes := stats.StorageSize

	percentage := float64(usedBytes) / float64(totalBytes) * 100

	status := "healthy"
	if percentage > 80 {
		status = "degraded"
	}
	if percentage > 95 {
		status = "unhealthy"
	}

	return &StorageHealth{
		Status:     status,
		UsedBytes:  usedBytes,
		TotalBytes: totalBytes,
		Percentage: percentage,
	}, nil
}

// GetMaintenanceMode returns maintenance mode status
func (r *Repository) GetMaintenanceMode(ctx context.Context) (*MaintenanceModeResponse, error) {
	// In a real implementation, this would read from a config collection
	return &MaintenanceModeResponse{
		Enabled: false,
		Message: "",
	}, nil
}

// SetMaintenanceMode sets maintenance mode
func (r *Repository) SetMaintenanceMode(ctx context.Context, req MaintenanceModeRequest) error {
	// In a real implementation, this would write to a config collection
	return nil
}
