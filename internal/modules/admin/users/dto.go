package users

import "time"

// UserListQuery represents query parameters for listing users
type UserListQuery struct {
	Role      string `form:"role"`
	CompanyID string `form:"company_id"`
	Status    string `form:"status"`
	Search    string `form:"search"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// UserResponse represents a user in list view
type UserResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	CompanyID   string    `json:"company_id"`
	CompanyName string    `json:"company_name"`
	Status      string    `json:"status"`
	LastLogin   time.Time `json:"last_login"`
	CreatedAt   time.Time `json:"created_at"`
}

// UserDetailResponse represents detailed user information
type UserDetailResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	Role        string     `json:"role"`
	CompanyID   string     `json:"company_id"`
	CompanyName string     `json:"company_name"`
	Status      string     `json:"status"`
	Permissions []string   `json:"permissions"`
	LastLogin   time.Time  `json:"last_login"`
	LoginCount  int        `json:"login_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateUserRequest represents request to create a user
type CreateUserRequest struct {
	Name        string   `json:"name" binding:"required"`
	Email       string   `json:"email" binding:"required,email"`
	Password    string   `json:"password" binding:"required,min=6"`
	Phone       string   `json:"phone"`
	Role        string   `json:"role" binding:"required"`
	CompanyID   string   `json:"company_id" binding:"required"`
	Status      string   `json:"status"`
	Permissions []string `json:"permissions"`
}

// UpdateUserRequest represents request to update a user
type UpdateUserRequest struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Phone  *string `json:"phone"`
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

// UpdatePermissionsRequest represents request to update user permissions
type UpdatePermissionsRequest struct {
	Role        string   `json:"role" binding:"required"`
	Permissions []string `json:"permissions"`
}

// ResetPasswordRequest represents request to reset user password
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6"`
}
