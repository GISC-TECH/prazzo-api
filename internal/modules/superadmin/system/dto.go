package system

import "time"

// SystemHealthResponse represents system health status
type SystemHealthResponse struct {
	Status      string          `json:"status"` // healthy, degraded, unhealthy
	Database    ComponentHealth `json:"database"`
	API         ComponentHealth `json:"api"`
	Cache       ComponentHealth `json:"cache"`
	Storage     StorageHealth   `json:"storage"`
	LastUpdated time.Time       `json:"last_updated"`
}

// ComponentHealth represents health of a system component
type ComponentHealth struct {
	Status      string  `json:"status"` // healthy, degraded, unhealthy
	Latency     float64 `json:"latency_ms"`
	Message     string  `json:"message,omitempty"`
}

// StorageHealth represents storage health metrics
type StorageHealth struct {
	Status     string `json:"status"`
	UsedBytes  int64  `json:"used_bytes"`
	TotalBytes int64  `json:"total_bytes"`
	Percentage float64 `json:"percentage"`
}

// MaintenanceModeRequest represents request to toggle maintenance mode
type MaintenanceModeRequest struct {
	Enabled bool   `json:"enabled"`
	Message string `json:"message"`
}

// MaintenanceModeResponse represents maintenance mode status
type MaintenanceModeResponse struct {
	Enabled   bool      `json:"enabled"`
	Message   string    `json:"message"`
	EnabledAt time.Time `json:"enabled_at,omitempty"`
	EnabledBy string    `json:"enabled_by,omitempty"`
}

// SystemConfigResponse represents system configuration
type SystemConfigResponse struct {
	MaintenanceMode MaintenanceModeResponse `json:"maintenance_mode"`
	Features        map[string]bool         `json:"features"`
	Limits          SystemLimits            `json:"limits"`
}

// SystemLimits represents global system limits
type SystemLimits struct {
	MaxCompanies       int   `json:"max_companies"`
	MaxUsersPerCompany int   `json:"max_users_per_company"`
	MaxStoragePerCompany int64 `json:"max_storage_per_company_mb"`
}

// AuditLogQuery represents query for audit logs
type AuditLogQuery struct {
	UserID    string `form:"user_id"`
	Action    string `form:"action"`
	Resource  string `form:"resource"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// AuditLogResponse represents an audit log entry
type AuditLogResponse struct {
	ID         string                 `json:"id"`
	UserID     string                 `json:"user_id"`
	UserName   string                 `json:"user_name"`
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id"`
	Details    map[string]interface{} `json:"details"`
	IP         string                 `json:"ip"`
	UserAgent  string                 `json:"user_agent"`
	CreatedAt  time.Time              `json:"created_at"`
}
