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

// GetProfile retorna o perfil completo do colaborador
func (s *Service) GetProfile(ctx context.Context, userID primitive.ObjectID) (*ProfileResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Buscar unidade
	var unitName string
	if !user.UnitID.IsZero() {
		unit, err := s.repo.GetUnitByID(ctx, user.UnitID)
		if err == nil {
			unitName = unit.Name
		}
	}

	// Montar resposta
	response := &ProfileResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		Role:      user.Role,
		Status:    user.Status,
		CompanyID: user.CompanyID,
		UnitID:    user.UnitID,
		UnitName:  unitName,
		IsGuest:   user.IsGuest,
		CreatedAt: user.CreatedAt,
	}

	if user.LastLoginAt != nil {
		response.LastLoginAt = user.LastLoginAt
	}

	return response, nil
}

// UpdateProfile atualiza os dados do perfil
func (s *Service) UpdateProfile(ctx context.Context, userID primitive.ObjectID, req UpdateProfileRequest) (*ProfileResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se o usuário existe
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Usuários guest não podem atualizar perfil
	if user.IsGuest {
		return nil, errors.New("guest users cannot update profile")
	}

	// Preparar campos para atualizar
	updates := bson.M{}

	if req.Name != "" {
		updates["name"] = req.Name
	}

	if req.Phone != "" {
		updates["phone"] = req.Phone
	}

	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	// Se não houver nada para atualizar, retornar perfil atual
	if len(updates) == 0 {
		return s.GetProfile(ctx, userID)
	}

	// Atualizar no banco
	if err := s.repo.UpdateUserProfile(ctx, userID, updates); err != nil {
		return nil, err
	}

	// Retornar perfil atualizado
	return s.GetProfile(ctx, userID)
}

// ChangePIN altera o PIN do colaborador
func (s *Service) ChangePIN(ctx context.Context, userID primitive.ObjectID, req ChangePINRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// Usuários guest não podem ter PIN
	if user.IsGuest {
		return errors.New("guest users cannot have PIN")
	}

	// Verificar se o usuário já tem PIN configurado
	if user.PIN == "" {
		return errors.New("PIN not configured for this user")
	}

	// Verificar PIN atual
	if !utils.CheckPIN(req.CurrentPIN, user.PIN) {
		return errors.New("current PIN is incorrect")
	}

	// Validar novo PIN (não pode ser igual ao atual)
	if req.CurrentPIN == req.NewPIN {
		return errors.New("new PIN must be different from current PIN")
	}

	// Hash do novo PIN
	hashedPIN, err := utils.HashPIN(req.NewPIN)
	if err != nil {
		return err
	}

	// Atualizar PIN no banco
	return s.repo.UpdateUserPIN(ctx, userID, hashedPIN)
}
