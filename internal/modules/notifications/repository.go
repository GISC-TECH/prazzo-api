package notifications

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Notification represents a notification document in MongoDB
type Notification struct {
	ID        primitive.ObjectID     `bson:"_id,omitempty"`
	UserID    primitive.ObjectID     `bson:"user_id"`
	Type      NotificationType       `bson:"type"`
	Title     string                 `bson:"title"`
	Message   string                 `bson:"message"`
	Data      map[string]interface{} `bson:"data,omitempty"`
	Read      bool                   `bson:"read"`
	ReadAt    *time.Time             `bson:"read_at,omitempty"`
	CreatedAt time.Time              `bson:"created_at"`
	DeletedAt *time.Time             `bson:"deleted_at,omitempty"`
}

// User represents a minimal user document for queries
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Email     string             `bson:"email"`
	Name      string             `bson:"name"`
	Role      string             `bson:"role"`
	CompanyID primitive.ObjectID `bson:"company_id"`
	Status    string             `bson:"status"`
}

// Repository handles database operations for notifications
type Repository struct {
	db *mongo.Database
}

// NewRepository creates a new notification repository
func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// CreateNotification creates a new notification in the database
func (r *Repository) CreateNotification(ctx context.Context, notification *Notification) error {
	collection := r.db.Collection("notifications")
	result, err := collection.InsertOne(ctx, notification)
	if err != nil {
		return err
	}
	notification.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetUserNotifications retrieves notifications for a specific user
func (r *Repository) GetUserNotifications(ctx context.Context, userID primitive.ObjectID, query NotificationListQuery) ([]Notification, int64, error) {
	collection := r.db.Collection("notifications")

	filter := bson.M{
		"user_id":    userID,
		"deleted_at": nil,
	}

	if query.UnreadOnly {
		filter["read"] = false
	}

	if query.Type != "" {
		filter["type"] = query.Type
	}

	// Count total documents
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Set pagination defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var notifications []Notification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// GetNotificationByID retrieves a notification by ID
func (r *Repository) GetNotificationByID(ctx context.Context, id primitive.ObjectID) (*Notification, error) {
	collection := r.db.Collection("notifications")

	var notification Notification
	err := collection.FindOne(ctx, bson.M{
		"_id":        id,
		"deleted_at": nil,
	}).Decode(&notification)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("notification not found")
		}
		return nil, err
	}

	return &notification, nil
}

// MarkAsRead marks a notification as read
func (r *Repository) MarkAsRead(ctx context.Context, notificationID primitive.ObjectID, userID primitive.ObjectID) error {
	collection := r.db.Collection("notifications")

	now := time.Now()
	result, err := collection.UpdateOne(
		ctx,
		bson.M{
			"_id":        notificationID,
			"user_id":    userID,
			"deleted_at": nil,
		},
		bson.M{
			"$set": bson.M{
				"read":    true,
				"read_at": now,
			},
		},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("notification not found")
	}

	return nil
}

// MarkAllAsRead marks all notifications for a user as read
func (r *Repository) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("notifications")

	now := time.Now()
	result, err := collection.UpdateMany(
		ctx,
		bson.M{
			"user_id":    userID,
			"read":       false,
			"deleted_at": nil,
		},
		bson.M{
			"$set": bson.M{
				"read":    true,
				"read_at": now,
			},
		},
	)

	if err != nil {
		return 0, err
	}

	return result.ModifiedCount, nil
}

// DeleteNotification soft deletes a notification
func (r *Repository) DeleteNotification(ctx context.Context, notificationID primitive.ObjectID, userID primitive.ObjectID) error {
	collection := r.db.Collection("notifications")

	result, err := collection.UpdateOne(
		ctx,
		bson.M{
			"_id":        notificationID,
			"user_id":    userID,
			"deleted_at": nil,
		},
		bson.M{
			"$set": bson.M{
				"deleted_at": time.Now(),
			},
		},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("notification not found")
	}

	return nil
}

// GetUnreadCount returns the count of unread notifications for a user
func (r *Repository) GetUnreadCount(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	collection := r.db.Collection("notifications")

	count, err := collection.CountDocuments(ctx, bson.M{
		"user_id":    userID,
		"read":       false,
		"deleted_at": nil,
	})

	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetNotificationPreferences retrieves notification preferences for a user
func (r *Repository) GetNotificationPreferences(ctx context.Context, userID primitive.ObjectID) (*NotificationPreferences, error) {
	collection := r.db.Collection("notification_preferences")

	var prefs NotificationPreferences
	err := collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&prefs)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// Return default preferences
			return &NotificationPreferences{
				UserID:       userID.Hex(),
				EmailEnabled: true,
				PushEnabled:  true,
				InAppEnabled: true,
				Types: map[string]bool{
					string(NotificationTypeTaskAssigned):  true,
					string(NotificationTypeTaskCompleted): true,
					string(NotificationTypeTaskOverdue):   true,
					string(NotificationTypeTaskReminder):  true,
					string(NotificationTypeTicketReply):   true,
					string(NotificationTypeTicketStatus):  true,
					string(NotificationTypeSystemAlert):   true,
					string(NotificationTypeBroadcast):     true,
				},
				UpdatedAt: time.Now(),
			}, nil
		}
		return nil, err
	}

	return &prefs, nil
}

// UpdateNotificationPreferences updates notification preferences for a user
func (r *Repository) UpdateNotificationPreferences(ctx context.Context, userID primitive.ObjectID, prefs *NotificationPreferences) error {
	collection := r.db.Collection("notification_preferences")

	prefs.UserID = userID.Hex()
	prefs.UpdatedAt = time.Now()

	opts := options.Update().SetUpsert(true)
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"user_id": userID},
		bson.M{"$set": prefs},
		opts,
	)

	return err
}

// BroadcastNotification creates notifications for multiple users
func (r *Repository) BroadcastNotification(ctx context.Context, notification Notification, targetUserIDs []primitive.ObjectID) ([]primitive.ObjectID, error) {
	collection := r.db.Collection("notifications")

	var docs []interface{}
	var notificationIDs []primitive.ObjectID

	for _, userID := range targetUserIDs {
		notif := Notification{
			ID:        primitive.NewObjectID(),
			UserID:    userID,
			Type:      notification.Type,
			Title:     notification.Title,
			Message:   notification.Message,
			Data:      notification.Data,
			Read:      false,
			CreatedAt: time.Now(),
		}
		docs = append(docs, notif)
		notificationIDs = append(notificationIDs, notif.ID)
	}

	if len(docs) == 0 {
		return notificationIDs, nil
	}

	_, err := collection.InsertMany(ctx, docs)
	if err != nil {
		return nil, err
	}

	return notificationIDs, nil
}

// GetUsersByRole retrieves users by role
func (r *Repository) GetUsersByRole(ctx context.Context, roles []string) ([]User, error) {
	collection := r.db.Collection("users")

	filter := bson.M{
		"role":       bson.M{"$in": roles},
		"status":     "active",
		"deleted_at": nil,
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUsersByCompany retrieves users by company ID
func (r *Repository) GetUsersByCompany(ctx context.Context, companyID primitive.ObjectID) ([]User, error) {
	collection := r.db.Collection("users")

	filter := bson.M{
		"company_id": companyID,
		"status":     "active",
		"deleted_at": nil,
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUsersByRoleAndCompanies retrieves users by role and company IDs
func (r *Repository) GetUsersByRoleAndCompanies(ctx context.Context, roles []string, companyIDs []primitive.ObjectID) ([]User, error) {
	collection := r.db.Collection("users")

	filter := bson.M{
		"status":     "active",
		"deleted_at": nil,
	}

	if len(roles) > 0 {
		filter["role"] = bson.M{"$in": roles}
	}

	if len(companyIDs) > 0 {
		filter["company_id"] = bson.M{"$in": companyIDs}
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*User, error) {
	collection := r.db.Collection("users")

	var user User
	err := collection.FindOne(ctx, bson.M{
		"_id":        userID,
		"deleted_at": nil,
	}).Decode(&user)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// DeleteOldNotifications deletes notifications older than the specified duration
func (r *Repository) DeleteOldNotifications(ctx context.Context, olderThan time.Duration) (int64, error) {
	collection := r.db.Collection("notifications")

	cutoff := time.Now().Add(-olderThan)
	result, err := collection.DeleteMany(ctx, bson.M{
		"created_at": bson.M{"$lt": cutoff},
		"read":       true,
	})

	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}
