package profile

import (
	"context"
	"errors"
	"prazzo-api/internal/shared/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetProfile retorna perfil do admin
func (s *Service) GetProfile(ctx context.Context, userID primitive.ObjectID) (*ProfileResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	response := &ProfileResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Phone:       user.Phone,
		Avatar:      user.Avatar,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}

	return response, nil
}

// UpdateProfile atualiza perfil do admin
func (s *Service) UpdateProfile(ctx context.Context, userID primitive.ObjectID, req UpdateProfileRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	update := bson.M{}

	if req.Name != "" {
		update["name"] = req.Name
	}
	if req.Phone != "" {
		update["phone"] = req.Phone
	}
	if req.Avatar != "" {
		update["avatar"] = req.Avatar
	}

	if len(update) == 0 {
		return errors.New("no fields to update")
	}

	return s.repo.UpdateUser(ctx, userID, update)
}

// ChangePassword troca senha do admin
func (s *Service) ChangePassword(ctx context.Context, userID primitive.ObjectID, req ChangePasswordRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if req.NewPassword != req.ConfirmPassword {
		return errors.New("new password and confirm password do not match")
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	if !utils.CheckPassword(req.CurrentPassword, user.Password) {
		return errors.New("current password is incorrect")
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	update := bson.M{"password": hashedPassword}
	return s.repo.UpdateUser(ctx, userID, update)
}
