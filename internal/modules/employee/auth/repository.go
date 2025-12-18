package auth

import (
	"context"
	"errors"
	"fmt"
	"prazzo-api/internal/core/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	db                      *mongo.Database
	usersCollection         *mongo.Collection
	unitsCollection         *mongo.Collection
	resetTokensCollection   *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		db:                      db,
		usersCollection:         db.Collection("users"),
		unitsCollection:         db.Collection("units"),
		resetTokensCollection:   db.Collection("password_reset_tokens"),
	}
}

// GetAllUnits retorna todas as unidades ativas
func (r *Repository) GetAllUnits(ctx context.Context) ([]domain.Unit, error) {
	filter := bson.M{
		"deleted_at": nil,
		"status":     "active",
	}

	cursor, err := r.unitsCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var units []domain.Unit
	if err := cursor.All(ctx, &units); err != nil {
		return nil, err
	}

	return units, nil
}

// GetUnitByID retorna uma unidade por ID
func (r *Repository) GetUnitByID(ctx context.Context, unitID primitive.ObjectID) (*domain.Unit, error) {
	filter := bson.M{
		"_id":        unitID,
		"deleted_at": nil,
		"status":     "active",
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

// GetUsersByUnitID retorna todos os usuários de uma unidade
func (r *Repository) GetUsersByUnitID(ctx context.Context, unitID primitive.ObjectID) ([]domain.User, error) {
	filter := bson.M{
		"unit_id":    unitID,
		"deleted_at": nil,
		"status":     "active",
		"role":       "employee",
	}

	opts := options.Find().SetSort(bson.D{{Key: "name", Value: 1}})
	cursor, err := r.usersCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUserByEmailAndUnitID retorna um usuário por email e unidade
func (r *Repository) GetUserByEmailAndUnitID(ctx context.Context, email string, unitID primitive.ObjectID) (*domain.User, error) {
	filter := bson.M{
		"email":      email,
		"unit_id":    unitID,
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

// GetUserByEmail retorna um usuário por email
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	filter := bson.M{
		"email":      email,
		"deleted_at": nil,
		"role":       "employee",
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

// CreateUser cria um novo usuário
func (r *Repository) CreateUser(ctx context.Context, user *domain.User) error {
	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := r.usersCollection.InsertOne(ctx, user)
	return err
}

// UpdateUserLastLogin atualiza o último login do usuário
func (r *Repository) UpdateUserLastLogin(ctx context.Context, userID primitive.ObjectID) error {
	now := time.Now()
	filter := bson.M{"_id": userID}
	update := bson.M{
		"$set": bson.M{
			"last_login_at": now,
			"updated_at":    now,
		},
	}

	_, err := r.usersCollection.UpdateOne(ctx, filter, update)
	return err
}

// CreateResetToken cria um token de reset de PIN
func (r *Repository) CreateResetToken(ctx context.Context, token *domain.PasswordResetToken) error {
	token.ID = primitive.NewObjectID()
	token.CreatedAt = time.Now()
	token.UpdatedAt = time.Now()

	_, err := r.resetTokensCollection.InsertOne(ctx, token)
	return err
}

// GetResetTokenByToken retorna um token de reset por valor
func (r *Repository) GetResetTokenByToken(ctx context.Context, tokenValue string) (*domain.PasswordResetToken, error) {
	filter := bson.M{
		"token":      tokenValue,
		"deleted_at": nil,
	}

	var token domain.PasswordResetToken
	err := r.resetTokensCollection.FindOne(ctx, filter).Decode(&token)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("token not found")
		}
		return nil, err
	}

	return &token, nil
}

// MarkTokenAsUsed marca um token como usado
func (r *Repository) MarkTokenAsUsed(ctx context.Context, tokenID primitive.ObjectID) error {
	now := time.Now()
	filter := bson.M{"_id": tokenID}
	update := bson.M{
		"$set": bson.M{
			"used_at":    now,
			"updated_at": now,
		},
	}

	_, err := r.resetTokensCollection.UpdateOne(ctx, filter, update)
	return err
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

	_, err := r.usersCollection.UpdateOne(ctx, filter, update)
	return err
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

// InvalidateOldResetTokens invalida tokens antigos do usuário
func (r *Repository) InvalidateOldResetTokens(ctx context.Context, userID primitive.ObjectID) error {
	now := time.Now()
	filter := bson.M{
		"user_id":    userID,
		"used_at":    nil,
		"deleted_at": nil,
	}
	update := bson.M{
		"$set": bson.M{
			"deleted_at": now,
			"updated_at": now,
		},
	}

	_, err := r.resetTokensCollection.UpdateMany(ctx, filter, update)
	return err
}

// CheckEmailExists verifica se o email já está cadastrado
func (r *Repository) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	filter := bson.M{
		"email":      email,
		"deleted_at": nil,
	}

	count, err := r.usersCollection.CountDocuments(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("error checking email: %w", err)
	}

	return count > 0, nil
}
