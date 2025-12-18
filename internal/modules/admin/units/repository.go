package units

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

type Unit struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Name      string             `bson:"name"`
	Code      string             `bson:"code"`
	CompanyID primitive.ObjectID `bson:"company_id"`
	Type      string             `bson:"type"`
	Status    string             `bson:"status"`
	Address   Address            `bson:"address"`
	Contact   Contact            `bson:"contact"`
	CreatedAt time.Time          `bson:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty"`
}

func (r *Repository) GetUnits(ctx context.Context, query UnitListQuery) ([]Unit, int64, error) {
	unitsCol := r.db.Collection("units")
	filter := bson.M{"deleted_at": nil}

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
			{"code": bson.M{"$regex": query.Search, "$options": "i"}},
		}
	}

	total, err := unitsCol.CountDocuments(ctx, filter)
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

	cursor, err := unitsCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var units []Unit
	if err := cursor.All(ctx, &units); err != nil {
		return nil, 0, err
	}

	return units, total, nil
}

func (r *Repository) GetUnitByID(ctx context.Context, id primitive.ObjectID) (*Unit, error) {
	unitsCol := r.db.Collection("units")
	var unit Unit
	err := unitsCol.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&unit)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}
	return &unit, nil
}

func (r *Repository) CreateUnit(ctx context.Context, req CreateUnitRequest) (*Unit, error) {
	unitsCol := r.db.Collection("units")

	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, errors.New("invalid company ID")
	}

	now := time.Now()
	unit := Unit{
		Name:      req.Name,
		Code:      req.Code,
		CompanyID: companyID,
		Type:      req.Type,
		Status:    req.Status,
		Address:   req.Address,
		Contact:   req.Contact,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if unit.Status == "" {
		unit.Status = "active"
	}

	result, err := unitsCol.InsertOne(ctx, unit)
	if err != nil {
		return nil, err
	}

	unit.ID = result.InsertedID.(primitive.ObjectID)
	return &unit, nil
}

func (r *Repository) UpdateUnit(ctx context.Context, id primitive.ObjectID, req UpdateUnitRequest) error {
	unitsCol := r.db.Collection("units")
	update := bson.M{}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.Code != nil {
		update["code"] = *req.Code
	}
	if req.Type != nil {
		update["type"] = *req.Type
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.Address != nil {
		update["address"] = *req.Address
	}
	if req.Contact != nil {
		update["contact"] = *req.Contact
	}
	update["updated_at"] = time.Now()

	result, err := unitsCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("unit not found")
	}
	return nil
}

func (r *Repository) DeleteUnit(ctx context.Context, id primitive.ObjectID) error {
	unitsCol := r.db.Collection("units")
	now := time.Now()
	result, err := unitsCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("unit not found")
	}
	return nil
}

func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")
	var company Company
	err := companiesCol.FindOne(ctx, bson.M{"_id": companyID, "deleted_at": nil}).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("company not found")
		}
		return nil, err
	}
	return &company, nil
}

func (r *Repository) CountTasksByUnit(ctx context.Context, unitID primitive.ObjectID) (int64, error) {
	tasksCol := r.db.Collection("tasks")
	return tasksCol.CountDocuments(ctx, bson.M{"unit_id": unitID, "deleted_at": nil})
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}
