package users

import (
	"context"
	"prazzo-api/internal/shared/utils"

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
		// Get company name
		companyName := ""
		company, err := s.repo.GetCompanyByID(ctx, user.CompanyID)
		if err == nil {
			companyName = company.Name
		}

		response = append(response, UserResponse{
			ID:          user.ID.Hex(),
			Name:        user.Name,
			Email:       user.Email,
			Role:        user.Role,
			CompanyID:   user.CompanyID.Hex(),
			CompanyName: companyName,
			Status:      user.Status,
			LastLogin:   user.LastLoginAt,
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

	// Get company name
	companyName := ""
	company, err := s.repo.GetCompanyByID(ctx, user.CompanyID)
	if err == nil {
		companyName = company.Name
	}

	return &UserDetailResponse{
		ID:          user.ID.Hex(),
		Name:        user.Name,
		Email:       user.Email,
		Phone:       user.Phone,
		Role:        user.Role,
		CompanyID:   user.CompanyID.Hex(),
		CompanyName: companyName,
		Status:      user.Status,
		Permissions: user.Permissions,
		LastLogin:   user.LastLoginAt,
		LoginCount:  user.LoginCount,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

// CreateUser creates a new user
func (s *Service) CreateUser(ctx context.Context, req CreateUserRequest) (*UserResponse, error) {
	// Verify company exists
	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, err
	}

	company, err := s.repo.GetCompanyByID(ctx, companyID)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:          user.ID.Hex(),
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		CompanyID:   user.CompanyID.Hex(),
		CompanyName: company.Name,
		Status:      user.Status,
		LastLogin:   user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}, nil
}

// UpdateUser updates a user
func (s *Service) UpdateUser(ctx context.Context, id primitive.ObjectID, req UpdateUserRequest) error {
	return s.repo.UpdateUser(ctx, id, req)
}

// UpdatePermissions updates user permissions
func (s *Service) UpdatePermissions(ctx context.Context, id primitive.ObjectID, req UpdatePermissionsRequest) error {
	return s.repo.UpdatePermissions(ctx, id, req)
}

// DeleteUser soft deletes a user
func (s *Service) DeleteUser(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.DeleteUser(ctx, id)
}

// ResetPassword resets a user's password
func (s *Service) ResetPassword(ctx context.Context, id primitive.ObjectID, newPassword string) error {
	// Hash the new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repo.ResetPassword(ctx, id, hashedPassword)
}
