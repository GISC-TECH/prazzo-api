package users

import "time"

// UserListQuery represents query parameters for listing users
type UserListQuery struct {
	CompanyID string `form:"company_id"`
	Role      string `form:"role"`
	Status    string `form:"status"`
	Search    string `form:"search"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// UserResponse represents a user in list view
type UserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	CompanyID   string     `json:"company_id"`
	CompanyName string     `json:"company_name"`
	UnitID      string     `json:"unit_id,omitempty"`
	UnitName    string     `json:"unit_name,omitempty"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// UserDetailResponse represents detailed user information
type UserDetailResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	Avatar      string     `json:"avatar,omitempty"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	CompanyID   string     `json:"company_id"`
	CompanyName string     `json:"company_name"`
	UnitID      string     `json:"unit_id,omitempty"`
	UnitName    string     `json:"unit_name,omitempty"`
	IsGuest     bool       `json:"is_guest"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// UpdateUserRequest represents request to update a user
type UpdateUserRequest struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Phone  *string `json:"phone"`
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

// UserStatsResponse represents user statistics
type UserStatsResponse struct {
	TotalUsers     int64            `json:"total_users"`
	ActiveUsers    int64            `json:"active_users"`
	InactiveUsers  int64            `json:"inactive_users"`
	SuspendedUsers int64            `json:"suspended_users"`
	UsersByRole    []RoleStats      `json:"users_by_role"`
	UsersByCompany []CompanyStats   `json:"users_by_company"`
	RecentLogins   []RecentLoginDTO `json:"recent_logins"`
}

// RoleStats represents user count by role
type RoleStats struct {
	Role  string `json:"role"`
	Count int64  `json:"count"`
}

// CompanyStats represents user count by company
type CompanyStats struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	Count       int64  `json:"count"`
}

// RecentLoginDTO represents recent login activity
type RecentLoginDTO struct {
	UserID      string    `json:"user_id"`
	UserName    string    `json:"user_name"`
	CompanyName string    `json:"company_name"`
	LoginAt     time.Time `json:"login_at"`
}
