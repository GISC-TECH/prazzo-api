package notifications

import (
	"context"
	"prazzo-api/internal/core/domain"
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

// GetNotifications lista notificações
func (r *Repository) GetNotifications(ctx context.Context, userID primitive.ObjectID, filters bson.M, page, limit int) ([]*domain.Notification, int64, error) {
	collection := r.db.Collection("notifications")

	filters["user_id"] = userID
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

	var notifications []*domain.Notification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// GetNotificationByID busca notificação por ID
func (r *Repository) GetNotificationByID(ctx context.Context, notificationID primitive.ObjectID) (*domain.Notification, error) {
	collection := r.db.Collection("notifications")

	var notification domain.Notification
	err := collection.FindOne(ctx, bson.M{
		"_id":        notificationID,
		"deleted_at": nil,
	}).Decode(&notification)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &notification, err
}

// MarkAsRead marca notificação como lida
func (r *Repository) MarkAsRead(ctx context.Context, notificationID primitive.ObjectID) error {
	collection := r.db.Collection("notifications")

	now := time.Now()
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": notificationID, "deleted_at": nil},
		bson.M{"$set": bson.M{
			"is_read":    true,
			"read_at":    now,
			"updated_at": now,
		}},
	)

	return err
}

// MarkAllAsRead marca todas as notificações como lidas
func (r *Repository) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) error {
	collection := r.db.Collection("notifications")

	now := time.Now()
	_, err := collection.UpdateMany(
		ctx,
		bson.M{
			"user_id":    userID,
			"is_read":    false,
			"deleted_at": nil,
		},
		bson.M{"$set": bson.M{
			"is_read":    true,
			"read_at":    now,
			"updated_at": now,
		}},
	)

	return err
}

// GetUnreadCount retorna o número de notificações não lidas
func (r *Repository) GetUnreadCount(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("notifications")

	count, err := collection.CountDocuments(ctx, bson.M{
		"user_id":    userID,
		"is_read":    false,
		"deleted_at": nil,
	})

	return count, err
}
