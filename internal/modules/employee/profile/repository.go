package profile

import (
	"context"
	"errors"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	db              *mongo.Database
	usersCollection *mongo.Collection
	unitsCollection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		db:              db,
		usersCollection: db.Collection("users"),
		unitsCollection: db.Collection("units"),
	}
}

// GetUserByID retorna um usuário por ID
func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*domain.User, error) {
	filter := bson.M{
		"_id":        userID,
		"deleted_at": nil,
	}

	var user domain.User
	err := r.usersCollection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetUnitByID retorna uma unidade por ID
func (r *Repository) GetUnitByID(ctx context.Context, unitID primitive.ObjectID) (*domain.Unit, error) {
	filter := bson.M{
		"_id":        unitID,
		"deleted_at": nil,
	}

	var unit domain.Unit
	err := r.unitsCollection.FindOne(ctx, filter).Decode(&unit)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}

	return &unit, nil
}

// UpdateUserProfile atualiza os dados do perfil do usuário
func (r *Repository) UpdateUserProfile(ctx context.Context, userID primitive.ObjectID, updates bson.M) error {
	filter := bson.M{"_id": userID}
	updates["updated_at"] = time.Now()

	update := bson.M{"$set": updates}

	result, err := r.usersCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// UpdateUserPIN atualiza o PIN do usuário
func (r *Repository) UpdateUserPIN(ctx context.Context, userID primitive.ObjectID, hashedPIN string) error {
	filter := bson.M{"_id": userID}
	update := bson.M{
		"$set": bson.M{
			"pin":        hashedPIN,
			"updated_at": time.Now(),
		},
	}

	result, err := r.usersCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}
