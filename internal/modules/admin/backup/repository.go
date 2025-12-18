package backup

import (
	"context"
	"errors"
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

type Backup struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	FileName    string             `bson:"file_name"`
	Size        int64              `bson:"size_mb"`
	Status      string             `bson:"status"`
	Type        string             `bson:"type"`
	Collections []string           `bson:"collections"`
	CreatedAt   time.Time          `bson:"created_at"`
}

func (r *Repository) GetBackups(ctx context.Context) ([]Backup, error) {
	backupsCol := r.db.Collection("backups")

	opts := options.Find().SetSort(bson.M{"created_at": -1})
	cursor, err := backupsCol.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var backups []Backup
	if err := cursor.All(ctx, &backups); err != nil {
		return nil, err
	}

	return backups, nil
}

func (r *Repository) GetBackupByID(ctx context.Context, id primitive.ObjectID) (*Backup, error) {
	backupsCol := r.db.Collection("backups")
	var backup Backup
	err := backupsCol.FindOne(ctx, bson.M{"_id": id}).Decode(&backup)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("backup not found")
		}
		return nil, err
	}
	return &backup, nil
}

func (r *Repository) CreateBackup(ctx context.Context, req CreateBackupRequest) (*Backup, error) {
	backupsCol := r.db.Collection("backups")

	now := time.Now()
	fileName := "backup_" + now.Format("20060102_150405") + ".gz"

	backup := Backup{
		FileName:    fileName,
		Size:        512, // Mock size
		Status:      "completed",
		Type:        req.Type,
		Collections: req.Collections,
		CreatedAt:   now,
	}

	result, err := backupsCol.InsertOne(ctx, backup)
	if err != nil {
		return nil, err
	}

	backup.ID = result.InsertedID.(primitive.ObjectID)
	return &backup, nil
}

func (r *Repository) RestoreBackup(ctx context.Context, id primitive.ObjectID) error {
	// Mock implementation - would restore from backup
	backup, err := r.GetBackupByID(ctx, id)
	if err != nil {
		return err
	}

	if backup.Status != "completed" {
		return errors.New("backup is not completed")
	}

	return nil
}
