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

// GetProfile retorna perfil do gestor
func (s *Service) GetProfile(ctx context.Context, userID primitive.ObjectID) (*ProfileResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário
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
		CompanyID:   user.CompanyID,
		UnitID:      user.UnitID,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}

	// Buscar nome da empresa
	if company, _ := s.repo.GetCompanyByID(ctx, user.CompanyID); company != nil {
		response.CompanyName = company.Name
	}

	// Buscar nome da unidade
	if !user.UnitID.IsZero() {
		if unit, _ := s.repo.GetUnitByID(ctx, user.UnitID); unit != nil {
			response.UnitName = unit.Name
		}
	}

	return response, nil
}

// UpdateProfile atualiza perfil do gestor
func (s *Service) UpdateProfile(ctx context.Context, userID primitive.ObjectID, req UpdateProfileRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// Construir update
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

// ChangePassword troca senha do gestor
func (s *Service) ChangePassword(ctx context.Context, userID primitive.ObjectID, req ChangePasswordRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se new_password e confirm_password são iguais
	if req.NewPassword != req.ConfirmPassword {
		return errors.New("new password and confirm password do not match")
	}

	// Buscar usuário
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// Verificar senha atual
	if !utils.CheckPassword(req.CurrentPassword, user.Password) {
		return errors.New("current password is incorrect")
	}

	// Hash da nova senha
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Atualizar senha
	update := bson.M{"password": hashedPassword}
	return s.repo.UpdateUser(ctx, userID, update)
}

// GetSettings retorna configurações do gestor (mock)
func (s *Service) GetSettings(ctx context.Context, userID primitive.ObjectID) (*SettingsResponse, error) {
	// Mock implementation
	settings := &SettingsResponse{
		Language: "pt-BR",
		Timezone: "America/Sao_Paulo",
		Theme:    "light",
	}
	settings.Notifications.Email = true
	settings.Notifications.Push = true
	settings.Notifications.SMS = false

	return settings, nil
}

// UpdateSettings atualiza configurações do gestor (mock)
func (s *Service) UpdateSettings(ctx context.Context, userID primitive.ObjectID, req UpdateSettingsRequest) error {
	// Mock implementation - em produção, salvaria em uma collection de settings
	return nil
}
