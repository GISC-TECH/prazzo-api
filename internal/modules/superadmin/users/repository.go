package users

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

type User struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty"`
	Name        string              `bson:"name"`
	Email       string              `bson:"email"`
	Phone       string              `bson:"phone,omitempty"`
	Avatar      string              `bson:"avatar,omitempty"`
	Role        string              `bson:"role"`
	Status      string              `bson:"status"`
	CompanyID   primitive.ObjectID  `bson:"company_id"`
	UnitID      primitive.ObjectID  `bson:"unit_id,omitempty"`
	IsGuest     bool                `bson:"is_guest"`
	LastLoginAt *time.Time          `bson:"last_login_at,omitempty"`
	CreatedAt   time.Time           `bson:"created_at"`
	UpdatedAt   time.Time           `bson:"updated_at"`
	DeletedAt   *time.Time          `bson:"deleted_at,omitempty"`
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id"`
	Name string             `bson:"name"`
}

type Unit struct {
	ID   primitive.ObjectID `bson:"_id"`
	Name string             `bson:"name"`
}

// GetUsers retrieves ALL users across all companies
func (r *Repository) GetUsers(ctx context.Context, query UserListQuery) ([]User, int64, error) {
	usersCol := r.db.Collection("users")

	filter := bson.M{"deleted_at": nil}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}

	if query.Role != "" {
		filter["role"] = query.Role
	}

	if query.Status != "" {
		filter["status"] = query.Status
	}

	if query.Search != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": query.Search, "$options": "i"}},
			{"email": bson.M{"$regex": query.Search, "$options": "i"}},
		}
	}

	total, err := usersCol.CountDocuments(ctx, filter)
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

	cursor, err := usersCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, id primitive.ObjectID) (*User, error) {
	usersCol := r.db.Collection("users")

	var user User
	err := usersCol.FindOne(ctx, bson.M{
		"_id":        id,
		"deleted_at": nil,
	}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// UpdateUser updates a user
func (r *Repository) UpdateUser(ctx context.Context, id primitive.ObjectID, req UpdateUserRequest) error {
	usersCol := r.db.Collection("users")

	update := bson.M{}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.Email != nil {
		update["email"] = *req.Email
	}
	if req.Phone != nil {
		update["phone"] = *req.Phone
	}
	if req.Role != nil {
		update["role"] = *req.Role
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}

	update["updated_at"] = time.Now()

	result, err := usersCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": update},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// DeleteUser soft deletes a user
func (r *Repository) DeleteUser(ctx context.Context, id primitive.ObjectID) error {
	usersCol := r.db.Collection("users")

	now := time.Now()
	result, err := usersCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// GetCompanyByID retrieves a company by ID
func (r *Repository) GetCompanyByID(ctx context.Context, id primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")

	var company Company
	err := companiesCol.FindOne(ctx, bson.M{"_id": id}).Decode(&company)
	if err != nil {
		return nil, err
	}

	return &company, nil
}

// GetUnitByID retrieves a unit by ID
func (r *Repository) GetUnitByID(ctx context.Context, id primitive.ObjectID) (*Unit, error) {
	unitsCol := r.db.Collection("units")

	var unit Unit
	err := unitsCol.FindOne(ctx, bson.M{"_id": id}).Decode(&unit)
	if err != nil {
		return nil, err
	}

	return &unit, nil
}

// GetUserStats retrieves user statistics
func (r *Repository) GetUserStats(ctx context.Context) (*UserStatsResponse, error) {
	usersCol := r.db.Collection("users")

	// Total users
	total, err := usersCol.CountDocuments(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return nil, err
	}

	// Active users
	active, err := usersCol.CountDocuments(ctx, bson.M{"deleted_at": nil, "status": "active"})
	if err != nil {
		return nil, err
	}

	// Inactive users
	inactive, err := usersCol.CountDocuments(ctx, bson.M{"deleted_at": nil, "status": "inactive"})
	if err != nil {
		return nil, err
	}

	// Suspended users
	suspended, err := usersCol.CountDocuments(ctx, bson.M{"deleted_at": nil, "status": "suspended"})
	if err != nil {
		return nil, err
	}

	// Users by role
	rolesPipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil}}},
		{{"$group", bson.M{"_id": "$role", "count": bson.M{"$sum": 1}}}},
		{{"$sort", bson.M{"count": -1}}},
	}

	rolesCursor, err := usersCol.Aggregate(ctx, rolesPipeline)
	if err != nil {
		return nil, err
	}
	defer rolesCursor.Close(ctx)

	var roleStats []RoleStats
	for rolesCursor.Next(ctx) {
		var result struct {
			Role  string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := rolesCursor.Decode(&result); err != nil {
			continue
		}
		roleStats = append(roleStats, RoleStats{
			Role:  result.Role,
			Count: result.Count,
		})
	}

	return &UserStatsResponse{
		TotalUsers:     total,
		ActiveUsers:    active,
		InactiveUsers:  inactive,
		SuspendedUsers: suspended,
		UsersByRole:    roleStats,
		UsersByCompany: []CompanyStats{},
		RecentLogins:   []RecentLoginDTO{},
	}, nil
}
