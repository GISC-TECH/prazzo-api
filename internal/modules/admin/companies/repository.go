package companies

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

type Company struct {
	ID                primitive.ObjectID `bson:"_id,omitempty"`
	Name              string             `bson:"name"`
	CNPJ              string             `bson:"cnpj"`
	Email             string             `bson:"email"`
	Phone             string             `bson:"phone"`
	Address           Address            `bson:"address"`
	Plan              string             `bson:"plan"`
	Status            string             `bson:"status"`
	MonthlyPrice      float64            `bson:"monthly_price"`
	BillingDay        int                `bson:"billing_day"`
	SubscriptionStart time.Time          `bson:"subscription_start"`
	SubscriptionEnd   *time.Time         `bson:"subscription_end,omitempty"`
	Limits            CompanyLimits      `bson:"limits"`
	PaymentMethod     PaymentMethod      `bson:"payment_method"`
	BillingContact    BillingContact     `bson:"billing_contact"`
	Features          []string           `bson:"features"`
	CreatedAt         time.Time          `bson:"created_at"`
	UpdatedAt         time.Time          `bson:"updated_at"`
	DeletedAt         *time.Time         `bson:"deleted_at,omitempty"`
}

// GetCompanies retrieves companies with filters and pagination
func (r *Repository) GetCompanies(ctx context.Context, query CompanyListQuery) ([]Company, int64, error) {
	companiesCol := r.db.Collection("companies")

	// Build filter
	filter := bson.M{"deleted_at": nil}

	if query.Status != "" {
		filter["status"] = query.Status
	}

	if query.Plan != "" {
		filter["plan"] = query.Plan
	}

	if query.Search != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": query.Search, "$options": "i"}},
			{"cnpj": bson.M{"$regex": query.Search, "$options": "i"}},
			{"email": bson.M{"$regex": query.Search, "$options": "i"}},
		}
	}

	// Get total count
	total, err := companiesCol.CountDocuments(ctx, filter)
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

	cursor, err := companiesCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var companies []Company
	if err := cursor.All(ctx, &companies); err != nil {
		return nil, 0, err
	}

	return companies, total, nil
}

// GetCompanyByID retrieves a company by ID
func (r *Repository) GetCompanyByID(ctx context.Context, id primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")

	var company Company
	err := companiesCol.FindOne(ctx, bson.M{
		"_id":        id,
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

// CreateCompany creates a new company
func (r *Repository) CreateCompany(ctx context.Context, req CreateCompanyRequest) (*Company, error) {
	companiesCol := r.db.Collection("companies")

	// Check if CNPJ already exists
	count, err := companiesCol.CountDocuments(ctx, bson.M{
		"cnpj":       req.CNPJ,
		"deleted_at": nil,
	})
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("CNPJ already registered")
	}

	now := time.Now()
	company := Company{
		Name:              req.Name,
		CNPJ:              req.CNPJ,
		Email:             req.Email,
		Phone:             req.Phone,
		Address:           req.Address,
		Plan:              req.Plan,
		Status:            req.Status,
		MonthlyPrice:      req.MonthlyPrice,
		BillingDay:        req.BillingDay,
		SubscriptionStart: req.SubscriptionStart,
		Limits:            req.Limits,
		PaymentMethod:     req.PaymentMethod,
		BillingContact:    req.BillingContact,
		Features:          req.Features,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if company.Status == "" {
		company.Status = "active"
	}

	if company.SubscriptionStart.IsZero() {
		company.SubscriptionStart = now
	}

	result, err := companiesCol.InsertOne(ctx, company)
	if err != nil {
		return nil, err
	}

	company.ID = result.InsertedID.(primitive.ObjectID)
	return &company, nil
}

// UpdateCompany updates a company
func (r *Repository) UpdateCompany(ctx context.Context, id primitive.ObjectID, req UpdateCompanyRequest) error {
	companiesCol := r.db.Collection("companies")

	// Build update document
	update := bson.M{}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.CNPJ != nil {
		update["cnpj"] = *req.CNPJ
	}
	if req.Email != nil {
		update["email"] = *req.Email
	}
	if req.Phone != nil {
		update["phone"] = *req.Phone
	}
	if req.Address != nil {
		update["address"] = *req.Address
	}
	if req.Plan != nil {
		update["plan"] = *req.Plan
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.MonthlyPrice != nil {
		update["monthly_price"] = *req.MonthlyPrice
	}
	if req.BillingDay != nil {
		update["billing_day"] = *req.BillingDay
	}
	if req.SubscriptionStart != nil {
		update["subscription_start"] = *req.SubscriptionStart
	}
	if req.SubscriptionEnd != nil {
		update["subscription_end"] = *req.SubscriptionEnd
	}
	if req.Limits != nil {
		update["limits"] = *req.Limits
	}
	if req.PaymentMethod != nil {
		update["payment_method"] = *req.PaymentMethod
	}
	if req.BillingContact != nil {
		update["billing_contact"] = *req.BillingContact
	}
	if req.Features != nil {
		update["features"] = req.Features
	}

	update["updated_at"] = time.Now()

	result, err := companiesCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": update},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("company not found")
	}

	return nil
}

// DeleteCompany soft deletes a company
func (r *Repository) DeleteCompany(ctx context.Context, id primitive.ObjectID) error {
	companiesCol := r.db.Collection("companies")

	now := time.Now()
	result, err := companiesCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("company not found")
	}

	return nil
}

// CountUsersByCompany counts users for a company
func (r *Repository) CountUsersByCompany(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	usersCol := r.db.Collection("users")
	return usersCol.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
}

// CountUnitsByCompany counts units for a company
func (r *Repository) CountUnitsByCompany(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	unitsCol := r.db.Collection("units")
	return unitsCol.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
}

// CountTasksByCompany counts tasks for a company
func (r *Repository) CountTasksByCompany(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	tasksCol := r.db.Collection("tasks")
	return tasksCol.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
}

// CalculateStorageByCompany calculates total storage used by a company (in bytes)
func (r *Repository) CalculateStorageByCompany(ctx context.Context, companyID primitive.ObjectID) (int64, error) {
	photosCol := r.db.Collection("task_photos")

	// Aggregation pipeline to sum file sizes for photos belonging to company's tasks
	pipeline := []bson.M{
		// Join with task_executions to get execution details
		{
			"$lookup": bson.M{
				"from":         "task_executions",
				"localField":   "execution_id",
				"foreignField": "_id",
				"as":           "execution",
			},
		},
		// Unwind execution array
		{
			"$unwind": bson.M{
				"path":                       "$execution",
				"preserveNullAndEmptyArrays": false,
			},
		},
		// Join with tasks to get task details
		{
			"$lookup": bson.M{
				"from":         "tasks",
				"localField":   "execution.task_id",
				"foreignField": "_id",
				"as":           "task",
			},
		},
		// Unwind task array
		{
			"$unwind": bson.M{
				"path":                       "$task",
				"preserveNullAndEmptyArrays": false,
			},
		},
		// Filter by company ID and non-deleted
		{
			"$match": bson.M{
				"task.company_id": companyID,
				"deleted_at":      nil,
			},
		},
		// Sum file sizes
		{
			"$group": bson.M{
				"_id": nil,
				"total_size": bson.M{
					"$sum": "$file_size",
				},
			},
		},
	}

	cursor, err := photosCol.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		TotalSize int64 `bson:"total_size"`
	}
	if err := cursor.All(ctx, &results); err != nil {
		return 0, err
	}

	if len(results) == 0 {
		return 0, nil
	}

	return results[0].TotalSize, nil
}
