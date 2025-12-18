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

// GetUnits retorna unidades filtradas pela company do manager
func (r *Repository) GetUnits(ctx context.Context, companyID primitive.ObjectID, query UnitListQuery) ([]Unit, int64, error) {
	unitsCol := r.db.Collection("units")
	filter := bson.M{
		"deleted_at": nil,
		"company_id": companyID,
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
		SetSort(bson.M{"name": 1}).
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

// GetUnitByID retorna uma unidade pelo ID, validando que pertence à company
func (r *Repository) GetUnitByID(ctx context.Context, id, companyID primitive.ObjectID) (*Unit, error) {
	unitsCol := r.db.Collection("units")
	var unit Unit
	err := unitsCol.FindOne(ctx, bson.M{
		"_id":        id,
		"company_id": companyID,
		"deleted_at": nil,
	}).Decode(&unit)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}
	return &unit, nil
}

// CountTasksByUnit conta tarefas de uma unidade
func (r *Repository) CountTasksByUnit(ctx context.Context, unitID primitive.ObjectID) (int64, error) {
	tasksCol := r.db.Collection("tasks")
	return tasksCol.CountDocuments(ctx, bson.M{"unit_id": unitID, "deleted_at": nil})
}
