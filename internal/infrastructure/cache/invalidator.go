package cache

import (
	"context"

	"prazzo-api/pkg/logger"
)

// CacheInvalidator provides methods to invalidate cache entries
// based on business events
type CacheInvalidator struct {
	cache *RedisCache
}

// NewCacheInvalidator creates a new cache invalidator
func NewCacheInvalidator(cache *RedisCache) *CacheInvalidator {
	return &CacheInvalidator{cache: cache}
}

// GetInvalidator returns a cache invalidator using the global cache instance
func GetInvalidator() *CacheInvalidator {
	return NewCacheInvalidator(GetInstance())
}

// OnTaskCreated invalidates relevant caches when a task is created
func (ci *CacheInvalidator) OnTaskCreated(ctx context.Context, companyID, assignedUserID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(assignedUserID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnTaskUpdated invalidates relevant caches when a task is updated
func (ci *CacheInvalidator) OnTaskUpdated(ctx context.Context, companyID, assignedUserID, previousUserID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(assignedUserID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	// If task was reassigned, also invalidate previous user's cache
	if previousUserID != "" && previousUserID != assignedUserID {
		patterns = append(patterns, EmployeeTasksPattern(previousUserID))
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnTaskCompleted invalidates relevant caches when a task is completed
func (ci *CacheInvalidator) OnTaskCompleted(ctx context.Context, companyID, userID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(userID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnTaskDeleted invalidates relevant caches when a task is deleted
func (ci *CacheInvalidator) OnTaskDeleted(ctx context.Context, companyID, assignedUserID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(assignedUserID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUserCreated invalidates relevant caches when a user is created
func (ci *CacheInvalidator) OnUserCreated(ctx context.Context, companyID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUserUpdated invalidates relevant caches when a user is updated
func (ci *CacheInvalidator) OnUserUpdated(ctx context.Context, companyID, userID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(userID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUserDeleted invalidates relevant caches when a user is deleted
func (ci *CacheInvalidator) OnUserDeleted(ctx context.Context, companyID, userID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		EmployeeTasksPattern(userID),
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnCompanyUpdated invalidates all caches related to a company
func (ci *CacheInvalidator) OnCompanyUpdated(ctx context.Context, companyID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		CompanyPattern(companyID),
		SuperAdminAnalyticsPattern(),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUnitCreated invalidates relevant caches when a unit is created
func (ci *CacheInvalidator) OnUnitCreated(ctx context.Context, companyID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUnitUpdated invalidates relevant caches when a unit is updated
func (ci *CacheInvalidator) OnUnitUpdated(ctx context.Context, companyID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		ManagerDashboardPattern(companyID),
		AdminDashboardPattern(companyID),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// OnUnitDeleted invalidates relevant caches when a unit is deleted
func (ci *CacheInvalidator) OnUnitDeleted(ctx context.Context, companyID string) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	patterns := []string{
		CompanyPattern(companyID),
	}

	ci.invalidatePatterns(ctx, patterns)
}

// InvalidateAll invalidates all cache entries (use with caution)
func (ci *CacheInvalidator) InvalidateAll(ctx context.Context) {
	if ci.cache == nil || !ci.cache.IsEnabled() {
		return
	}

	if err := ci.cache.Invalidate(ctx, "*"); err != nil {
		logger.Warnf("Failed to invalidate all cache: %v", err)
	}
}

// invalidatePatterns invalidates multiple cache patterns concurrently
func (ci *CacheInvalidator) invalidatePatterns(ctx context.Context, patterns []string) {
	for _, pattern := range patterns {
		go func(p string) {
			if err := ci.cache.Invalidate(ctx, p); err != nil {
				logger.Debugf("Failed to invalidate cache pattern %s: %v", p, err)
			}
		}(pattern)
	}
}
