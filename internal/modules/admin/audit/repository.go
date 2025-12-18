package audit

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

type AuditLog struct {
	ID          primitive.ObjectID     `bson:"_id,omitempty"`
	UserID      primitive.ObjectID     `bson:"user_id"`
	CompanyID   primitive.ObjectID     `bson:"company_id"`
	Action      string                 `bson:"action"`
	EntityType  string                 `bson:"entity_type"`
	EntityID    string                 `bson:"entity_id"`
	Description string                 `bson:"description"`
	IPAddress   string                 `bson:"ip_address"`
	UserAgent   string                 `bson:"user_agent"`
	OldData     map[string]interface{} `bson:"old_data,omitempty"`
	NewData     map[string]interface{} `bson:"new_data,omitempty"`
	CreatedAt   time.Time              `bson:"created_at"`
}

func (r *Repository) GetAuditLogs(ctx context.Context, query AuditLogListQuery) ([]AuditLog, int64, error) {
	auditCol := r.db.Collection("audit_logs")
	filter := bson.M{}

	if query.UserID != "" {
		userID, err := primitive.ObjectIDFromHex(query.UserID)
		if err == nil {
			filter["user_id"] = userID
		}
	}
	if query.Action != "" {
		filter["action"] = query.Action
	}
	if query.EntityType != "" {
		filter["entity_type"] = query.EntityType
	}
	if !query.StartDate.IsZero() || !query.EndDate.IsZero() {
		dateFilter := bson.M{}
		if !query.StartDate.IsZero() {
			dateFilter["$gte"] = query.StartDate
		}
		if !query.EndDate.IsZero() {
			dateFilter["$lte"] = query.EndDate
		}
		filter["created_at"] = dateFilter
	}

	total, err := auditCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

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

	cursor, err := auditCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var logs []AuditLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

func (r *Repository) GetAuditLogByID(ctx context.Context, id primitive.ObjectID) (*AuditLog, error) {
	auditCol := r.db.Collection("audit_logs")
	var log AuditLog
	err := auditCol.FindOne(ctx, bson.M{"_id": id}).Decode(&log)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("audit log not found")
		}
		return nil, err
	}
	return &log, nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*User, error) {
	usersCol := r.db.Collection("users")
	var user User
	err := usersCol.FindOne(ctx, bson.M{"_id": userID, "deleted_at": nil}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")
	var company Company
	err := companiesCol.FindOne(ctx, bson.M{"_id": companyID, "deleted_at": nil}).Decode(&company)
	if err != nil {
		return nil, err
	}
	return &company, nil
}

type User struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Name  string             `bson:"name"`
	Email string             `bson:"email"`
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}
