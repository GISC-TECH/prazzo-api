package profile

import (
	"context"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// GetUserByID busca usuário por ID
func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*domain.User, error) {
	collection := r.db.Collection("users")

	var user domain.User
	err := collection.FindOne(ctx, bson.M{
		"_id":        userID,
		"deleted_at": nil,
	}).Decode(&user)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &user, err
}

// UpdateUser atualiza dados do usuário
func (r *Repository) UpdateUser(ctx context.Context, userID primitive.ObjectID, update bson.M) error {
	collection := r.db.Collection("users")

	update["updated_at"] = time.Now()

	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": userID, "deleted_at": nil},
		bson.M{"$set": update},
	)

	return err
}

// GetCompanyByID busca empresa por ID
func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*domain.Company, error) {
	collection := r.db.Collection("companies")

	var company domain.Company
	err := collection.FindOne(ctx, bson.M{
		"_id":        companyID,
		"deleted_at": nil,
	}).Decode(&company)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &company, err
}

// GetUnitByID busca unidade por ID
func (r *Repository) GetUnitByID(ctx context.Context, unitID primitive.ObjectID) (*domain.Unit, error) {
	collection := r.db.Collection("units")

	var unit domain.Unit
	err := collection.FindOne(ctx, bson.M{
		"_id":        unitID,
		"deleted_at": nil,
	}).Decode(&unit)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return &unit, err
}
