package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"prazzo-api/internal/core/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Repository gerencia o acesso aos dados relacionados à autenticação
type Repository struct {
	db *mongo.Database
}

// NewRepository cria uma nova instância do repositório
func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// FindUserByEmail busca um usuário pelo email
func (r *Repository) FindUserByEmail(email string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	filter := bson.M{
		"email":      email,
		"deleted_at": nil,
	}

	var user domain.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// FindUserByID busca um usuário pelo ID
func (r *Repository) FindUserByID(id primitive.ObjectID) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	filter := bson.M{
		"_id":        id,
		"deleted_at": nil,
	}

	var user domain.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// UpdateUser atualiza os dados de um usuário
func (r *Repository) UpdateUser(user *domain.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	user.UpdatedAt = time.Now()

	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": user}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// UpdateLastLogin atualiza o último login do usuário
func (r *Repository) UpdateLastLogin(userID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	now := time.Now()
	filter := bson.M{"_id": userID}
	update := bson.M{
		"$set": bson.M{
			"last_login_at": now,
			"updated_at":    now,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// CreatePasswordResetToken cria um token de redefinição de senha
func (r *Repository) CreatePasswordResetToken(userID primitive.ObjectID) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Gerar token aleatório
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	token := hex.EncodeToString(tokenBytes)

	collection := r.db.Collection("password_reset_tokens")

	// Criar registro do token
	resetToken := &domain.PasswordResetToken{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour), // Token válido por 1 hora
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := collection.InsertOne(ctx, resetToken)
	if err != nil {
		return "", err
	}

	return token, nil
}

// FindPasswordResetToken busca um token de redefinição de senha
func (r *Repository) FindPasswordResetToken(token string) (*domain.PasswordResetToken, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("password_reset_tokens")

	filter := bson.M{
		"token":      token,
		"deleted_at": nil,
	}

	var resetToken domain.PasswordResetToken
	err := collection.FindOne(ctx, filter).Decode(&resetToken)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}

	// Buscar dados do usuário
	user, err := r.FindUserByID(resetToken.UserID)
	if err != nil {
		return nil, err
	}
	resetToken.User = user

	return &resetToken, nil
}

// MarkTokenAsUsed marca um token como usado
func (r *Repository) MarkTokenAsUsed(tokenID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("password_reset_tokens")

	now := time.Now()
	filter := bson.M{"_id": tokenID}
	update := bson.M{
		"$set": bson.M{
			"used_at":    now,
			"updated_at": now,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("token not found")
	}

	return nil
}

// InvalidateOldPasswordResetTokens invalida tokens antigos de um usuário
func (r *Repository) InvalidateOldPasswordResetTokens(userID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("password_reset_tokens")

	now := time.Now()
	filter := bson.M{
		"user_id": userID,
		"used_at": nil,
	}
	update := bson.M{
		"$set": bson.M{
			"used_at":    now,
			"updated_at": now,
		},
	}

	_, err := collection.UpdateMany(ctx, filter, update)
	return err
}

// CleanExpiredTokens remove tokens expirados (cleanup job)
func (r *Repository) CleanExpiredTokens() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("password_reset_tokens")

	// Deletar tokens que expiraram há mais de 24 horas ou que já foram usados
	filter := bson.M{
		"$or": []bson.M{
			{"expires_at": bson.M{"$lt": time.Now().Add(-24 * time.Hour)}},
			{"used_at": bson.M{"$ne": nil}},
		},
	}

	_, err := collection.DeleteMany(ctx, filter)
	return err
}
