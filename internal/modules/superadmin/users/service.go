package users

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetUsers retrieves users with filters and pagination
func (s *Service) GetUsers(ctx context.Context, query UserListQuery) ([]UserResponse, int64, error) {
	users, total, err := s.repo.GetUsers(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []UserResponse
	for _, user := range users {
		companyName := ""
		if company, err := s.repo.GetCompanyByID(ctx, user.CompanyID); err == nil {
			companyName = company.Name
		}

		unitName := ""
		unitID := ""
		if !user.UnitID.IsZero() {
			unitID = user.UnitID.Hex()
			if unit, err := s.repo.GetUnitByID(ctx, user.UnitID); err == nil {
				unitName = unit.Name
			}
		}

		response = append(response, UserResponse{
			ID:          user.ID.Hex(),
			Name:        user.Name,
			Email:       user.Email,
			Phone:       user.Phone,
			Role:        user.Role,
			Status:      user.Status,
			CompanyID:   user.CompanyID.Hex(),
			CompanyName: companyName,
			UnitID:      unitID,
			UnitName:    unitName,
			LastLoginAt: user.LastLoginAt,
			CreatedAt:   user.CreatedAt,
		})
	}

	return response, total, nil
}

// GetUserDetail retrieves detailed user information
func (s *Service) GetUserDetail(ctx context.Context, id primitive.ObjectID) (*UserDetailResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	companyName := ""
	if company, err := s.repo.GetCompanyByID(ctx, user.CompanyID); err == nil {
		companyName = company.Name
	}

	unitName := ""
	unitID := ""
	if !user.UnitID.IsZero() {
		unitID = user.UnitID.Hex()
		if unit, err := s.repo.GetUnitByID(ctx, user.UnitID); err == nil {
			unitName = unit.Name
		}
	}

	return &UserDetailResponse{
		ID:          user.ID.Hex(),
		Name:        user.Name,
		Email:       user.Email,
		Phone:       user.Phone,
		Avatar:      user.Avatar,
		Role:        user.Role,
		Status:      user.Status,
		CompanyID:   user.CompanyID.Hex(),
		CompanyName: companyName,
		UnitID:      unitID,
		UnitName:    unitName,
		IsGuest:     user.IsGuest,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

// UpdateUser updates a user
func (s *Service) UpdateUser(ctx context.Context, id primitive.ObjectID, req UpdateUserRequest) error {
	return s.repo.UpdateUser(ctx, id, req)
}

// DeleteUser soft deletes a user
func (s *Service) DeleteUser(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.DeleteUser(ctx, id)
}

// GetUserStats retrieves user statistics
func (s *Service) GetUserStats(ctx context.Context) (*UserStatsResponse, error) {
	return s.repo.GetUserStats(ctx)
}
