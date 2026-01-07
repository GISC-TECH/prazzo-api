package users

import (
	"context"
	"errors"
	"prazzo-api/internal/shared/utils"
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
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name"`
	Email       string             `bson:"email"`
	Password    string             `bson:"password"`
	Phone       string             `bson:"phone"`
	Role        string             `bson:"role"`
	CompanyID   primitive.ObjectID `bson:"company_id"`
	Status      string             `bson:"status"`
	Permissions []string           `bson:"permissions"`
	LastLoginAt time.Time          `bson:"last_login_at"`
	LoginCount  int                `bson:"login_count"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
}

// GetUsers retrieves users with filters and pagination
func (r *Repository) GetUsers(ctx context.Context, query UserListQuery) ([]User, int64, error) {
	usersCol := r.db.Collection("users")

	// Build filter
	filter := bson.M{"deleted_at": nil}

	if query.Role != "" {
		filter["role"] = query.Role
	}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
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

	// Get total count
	total, err := usersCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}

	// Calculate skip
	skip := (query.Page - 1) * query.Limit

	// Find with pagination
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

// CreateUser creates a new user
func (r *Repository) CreateUser(ctx context.Context, req CreateUserRequest) (*User, error) {
	usersCol := r.db.Collection("users")

	// Check if email already exists
	count, err := usersCol.CountDocuments(ctx, bson.M{
		"email":      req.Email,
		"deleted_at": nil,
	})
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Parse company ID
	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, errors.New("invalid company ID")
	}

	now := time.Now()
	user := User{
		Name:        req.Name,
		Email:       req.Email,
		Password:    hashedPassword,
		Phone:       req.Phone,
		Role:        req.Role,
		CompanyID:   companyID,
		Status:      req.Status,
		Permissions: req.Permissions,
		LoginCount:  0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if user.Status == "" {
		user.Status = "active"
	}

	result, err := usersCol.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	user.ID = result.InsertedID.(primitive.ObjectID)
	return &user, nil
}

// UpdateUser updates a user
func (r *Repository) UpdateUser(ctx context.Context, id primitive.ObjectID, req UpdateUserRequest) error {
	usersCol := r.db.Collection("users")

	// Build update document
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

// UpdatePermissions updates user permissions and role
func (r *Repository) UpdatePermissions(ctx context.Context, id primitive.ObjectID, req UpdatePermissionsRequest) error {
	usersCol := r.db.Collection("users")

	result, err := usersCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": bson.M{
			"role":        req.Role,
			"permissions": req.Permissions,
			"updated_at":  time.Now(),
		}},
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

// GetCompanyByID retrieves company information
func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")

	var company Company
	err := companiesCol.FindOne(ctx, bson.M{
		"_id":        companyID,
		"deleted_at": nil,
	}).Decode(&company)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("company not found")
		}
		return nil, err
	}

	return &company, nil
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}

// ResetPassword resets a user's password
func (r *Repository) ResetPassword(ctx context.Context, id primitive.ObjectID, hashedPassword string) error {
	usersCol := r.db.Collection("users")

	result, err := usersCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": bson.M{
			"password":   hashedPassword,
			"updated_at": time.Now(),
		}},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}
