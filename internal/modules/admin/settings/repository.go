package settings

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

type GlobalSettings struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty"`
	SMTP        SMTPSettings        `bson:"smtp"`
	APIKeys     APIKeysSettings     `bson:"api_keys"`
	Limits      LimitsSettings      `bson:"limits"`
	Maintenance MaintenanceSettings `bson:"maintenance"`
	UpdatedAt   time.Time           `bson:"updated_at"`
}

func (r *Repository) GetGlobalSettings(ctx context.Context) (*GlobalSettings, error) {
	settingsCol := r.db.Collection("global_settings")

	var settings GlobalSettings
	err := settingsCol.FindOne(ctx, bson.M{}).Decode(&settings)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create default settings
			settings = GlobalSettings{
				SMTP: SMTPSettings{
					Enabled: false,
				},
				Limits: LimitsSettings{
					DefaultMaxUsers:   10,
					DefaultMaxUnits:   5,
					DefaultMaxTasks:   100,
					DefaultMaxStorage: 1024,
				},
				Maintenance: MaintenanceSettings{
					Enabled: false,
				},
				UpdatedAt: time.Now(),
			}
			_, err = settingsCol.InsertOne(ctx, settings)
			if err != nil {
				return nil, err
			}
			return &settings, nil
		}
		return nil, err
	}

	return &settings, nil
}

func (r *Repository) UpdateSMTP(ctx context.Context, req UpdateSMTPRequest) error {
	settingsCol := r.db.Collection("global_settings")

	update := bson.M{
		"smtp": SMTPSettings{
			Host:     req.Host,
			Port:     req.Port,
			Username: req.Username,
			Password: req.Password,
			FromName: req.FromName,
			FromEmail: req.FromEmail,
			Enabled:  req.Enabled,
		},
		"updated_at": time.Now(),
	}

	opts := options.Update().SetUpsert(true)
	_, err := settingsCol.UpdateOne(ctx, bson.M{}, bson.M{"$set": update}, opts)
	return err
}

func (r *Repository) UpdateAPIKeys(ctx context.Context, req UpdateAPIKeysRequest) error {
	settingsCol := r.db.Collection("global_settings")

	update := bson.M{
		"api_keys": APIKeysSettings{
			AWSAccessKey:    req.AWSAccessKey,
			AWSSecretKey:    req.AWSSecretKey,
			S3Bucket:        req.S3Bucket,
			StripeSecretKey: req.StripeSecretKey,
			StripePublicKey: req.StripePublicKey,
			GoogleMapsKey:   req.GoogleMapsKey,
		},
		"updated_at": time.Now(),
	}

	opts := options.Update().SetUpsert(true)
	_, err := settingsCol.UpdateOne(ctx, bson.M{}, bson.M{"$set": update}, opts)
	return err
}

func (r *Repository) UpdateLimits(ctx context.Context, req UpdateLimitsRequest) error {
	settingsCol := r.db.Collection("global_settings")

	update := bson.M{
		"limits": LimitsSettings{
			DefaultMaxUsers:   req.DefaultMaxUsers,
			DefaultMaxUnits:   req.DefaultMaxUnits,
			DefaultMaxTasks:   req.DefaultMaxTasks,
			DefaultMaxStorage: req.DefaultMaxStorage,
		},
		"updated_at": time.Now(),
	}

	opts := options.Update().SetUpsert(true)
	_, err := settingsCol.UpdateOne(ctx, bson.M{}, bson.M{"$set": update}, opts)
	return err
}

func (r *Repository) UpdateMaintenance(ctx context.Context, req UpdateMaintenanceRequest) error {
	settingsCol := r.db.Collection("global_settings")

	update := bson.M{
		"maintenance": MaintenanceSettings{
			Enabled: req.Enabled,
			Message: req.Message,
		},
		"updated_at": time.Now(),
	}

	opts := options.Update().SetUpsert(true)
	_, err := settingsCol.UpdateOne(ctx, bson.M{}, bson.M{"$set": update}, opts)
	return err
}
