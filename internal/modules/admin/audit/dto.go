package audit

import "time"

// AuditLogListQuery represents query parameters for listing audit logs
type AuditLogListQuery struct {
	UserID     string    `form:"user_id"`
	Action     string    `form:"action"`
	EntityType string    `form:"entity_type"`
	StartDate  time.Time `form:"start_date" time_format:"2006-01-02"`
	EndDate    time.Time `form:"end_date" time_format:"2006-01-02"`
	Page       int       `form:"page"`
	Limit      int       `form:"limit"`
}

// AuditLogResponse represents an audit log entry
type AuditLogResponse struct {
	ID          string                 `json:"id"`
	UserID      string                 `json:"user_id"`
	UserName    string                 `json:"user_name"`
	UserEmail   string                 `json:"user_email"`
	Action      string                 `json:"action"`
	EntityType  string                 `json:"entity_type"`
	EntityID    string                 `json:"entity_id"`
	Description string                 `json:"description"`
	IPAddress   string                 `json:"ip_address"`
	UserAgent   string                 `json:"user_agent"`
	OldData     map[string]interface{} `json:"old_data,omitempty"`
	NewData     map[string]interface{} `json:"new_data,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

// AuditLogDetailResponse represents detailed audit log information
type AuditLogDetailResponse struct {
	ID          string                 `json:"id"`
	UserID      string                 `json:"user_id"`
	UserName    string                 `json:"user_name"`
	UserEmail   string                 `json:"user_email"`
	CompanyID   string                 `json:"company_id"`
	CompanyName string                 `json:"company_name"`
	Action      string                 `json:"action"`
	EntityType  string                 `json:"entity_type"`
	EntityID    string                 `json:"entity_id"`
	Description string                 `json:"description"`
	IPAddress   string                 `json:"ip_address"`
	UserAgent   string                 `json:"user_agent"`
	OldData     map[string]interface{} `json:"old_data,omitempty"`
	NewData     map[string]interface{} `json:"new_data,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}
