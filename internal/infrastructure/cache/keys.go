package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Cache key prefixes by module
const (
	PrefixEmployee   = "employee"
	PrefixManager    = "manager"
	PrefixAdmin      = "admin"
	PrefixSuperAdmin = "superadmin"
	PrefixTasks      = "tasks"
	PrefixDashboard  = "dashboard"
	PrefixAnalytics  = "analytics"
	PrefixUsers      = "users"
	PrefixCompanies  = "companies"
	PrefixUnits      = "units"
)

// TTL constants for different cache types
const (
	TTLShort  = "2m"  // 2 minutes - dashboards, frequently changing data
	TTLMedium = "5m"  // 5 minutes - task lists, analytics
	TTLLong   = "15m" // 15 minutes - less frequently changing data
)

// KeyBuilder helps build cache keys consistently
type KeyBuilder struct {
	parts []string
}

// NewKeyBuilder creates a new KeyBuilder with the given prefix
func NewKeyBuilder(prefix string) *KeyBuilder {
	return &KeyBuilder{
		parts: []string{prefix},
	}
}

// WithModule adds a module identifier to the key
func (kb *KeyBuilder) WithModule(module string) *KeyBuilder {
	kb.parts = append(kb.parts, module)
	return kb
}

// WithCompany adds company ID to the key
func (kb *KeyBuilder) WithCompany(companyID string) *KeyBuilder {
	kb.parts = append(kb.parts, "company", companyID)
	return kb
}

// WithUser adds user ID to the key
func (kb *KeyBuilder) WithUser(userID string) *KeyBuilder {
	kb.parts = append(kb.parts, "user", userID)
	return kb
}

// WithUnit adds unit ID to the key
func (kb *KeyBuilder) WithUnit(unitID string) *KeyBuilder {
	kb.parts = append(kb.parts, "unit", unitID)
	return kb
}

// WithResource adds a resource identifier
func (kb *KeyBuilder) WithResource(resource string) *KeyBuilder {
	kb.parts = append(kb.parts, resource)
	return kb
}

// WithID adds a specific ID
func (kb *KeyBuilder) WithID(id string) *KeyBuilder {
	kb.parts = append(kb.parts, id)
	return kb
}

// WithQuery adds query parameters hash to the key
func (kb *KeyBuilder) WithQuery(params map[string]string) *KeyBuilder {
	if len(params) == 0 {
		return kb
	}

	// Sort keys for consistent hashing
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}

	queryStr := strings.Join(parts, "&")
	hash := hashString(queryStr)
	kb.parts = append(kb.parts, "q", hash[:8])

	return kb
}

// Build returns the final cache key
func (kb *KeyBuilder) Build() string {
	return strings.Join(kb.parts, ":")
}

// BuildPattern returns a pattern for invalidation (e.g., "employee:tasks:*")
func (kb *KeyBuilder) BuildPattern() string {
	return strings.Join(kb.parts, ":") + ":*"
}

// hashString creates a SHA256 hash of a string
func hashString(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:])
}

// Predefined key builders for common patterns

// EmployeeTasksKey generates key for employee task list
func EmployeeTasksKey(userID string, params map[string]string) string {
	return NewKeyBuilder(PrefixEmployee).
		WithModule(PrefixTasks).
		WithUser(userID).
		WithQuery(params).
		Build()
}

// EmployeeTasksPattern returns pattern for invalidating all employee task caches
func EmployeeTasksPattern(userID string) string {
	return NewKeyBuilder(PrefixEmployee).
		WithModule(PrefixTasks).
		WithUser(userID).
		BuildPattern()
}

// ManagerDashboardKey generates key for manager dashboard
func ManagerDashboardKey(companyID string) string {
	return NewKeyBuilder(PrefixManager).
		WithModule(PrefixDashboard).
		WithCompany(companyID).
		Build()
}

// ManagerDashboardPattern returns pattern for invalidating manager dashboard caches
func ManagerDashboardPattern(companyID string) string {
	return NewKeyBuilder(PrefixManager).
		WithModule(PrefixDashboard).
		WithCompany(companyID).
		BuildPattern()
}

// AdminDashboardKey generates key for admin dashboard
func AdminDashboardKey(companyID string) string {
	return NewKeyBuilder(PrefixAdmin).
		WithModule(PrefixDashboard).
		WithCompany(companyID).
		Build()
}

// AdminDashboardPattern returns pattern for invalidating admin dashboard caches
func AdminDashboardPattern(companyID string) string {
	return NewKeyBuilder(PrefixAdmin).
		WithModule(PrefixDashboard).
		WithCompany(companyID).
		BuildPattern()
}

// SuperAdminAnalyticsKey generates key for superadmin analytics
func SuperAdminAnalyticsKey(resource string, params map[string]string) string {
	return NewKeyBuilder(PrefixSuperAdmin).
		WithModule(PrefixAnalytics).
		WithResource(resource).
		WithQuery(params).
		Build()
}

// SuperAdminAnalyticsPattern returns pattern for invalidating all superadmin analytics
func SuperAdminAnalyticsPattern() string {
	return NewKeyBuilder(PrefixSuperAdmin).
		WithModule(PrefixAnalytics).
		BuildPattern()
}

// TaskKey generates key for a specific task
func TaskKey(taskID string) string {
	return NewKeyBuilder(PrefixTasks).
		WithID(taskID).
		Build()
}

// TasksByCompanyPattern returns pattern for invalidating all tasks by company
func TasksByCompanyPattern(companyID string) string {
	return fmt.Sprintf("*:company:%s:*", companyID)
}

// TasksByUserPattern returns pattern for invalidating all tasks by user
func TasksByUserPattern(userID string) string {
	return fmt.Sprintf("*:user:%s:*", userID)
}

// AllDashboardsPattern returns pattern for invalidating all dashboard caches
func AllDashboardsPattern() string {
	return "*:" + PrefixDashboard + ":*"
}

// CompanyPattern returns pattern for invalidating all company-related caches
func CompanyPattern(companyID string) string {
	return "*:company:" + companyID + ":*"
}
