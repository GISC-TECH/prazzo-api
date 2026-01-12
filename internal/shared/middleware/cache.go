package middleware

import (
	"bytes"
	"net/http"
	"sort"
	"strings"
	"time"

	"prazzo-api/internal/infrastructure/cache"
	"prazzo-api/pkg/logger"

	"github.com/gin-gonic/gin"
)

// CacheConfig holds configuration for cache middleware
type CacheConfig struct {
	TTL         time.Duration
	KeyPrefix   string
	IncludeUser bool // Include user ID in cache key
}

// CachedResponse represents a cached HTTP response
type CachedResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    []byte            `json:"body"`
}

// responseWriter wraps gin.ResponseWriter to capture response
type responseWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

// CacheMiddleware creates a caching middleware with the specified configuration
func CacheMiddleware(config CacheConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		// Check for skip cache header
		if c.GetHeader("X-Skip-Cache") == "true" {
			c.Header("X-Cache-Status", "SKIP")
			c.Next()
			return
		}

		// Check if cache is enabled
		cacheInstance := cache.GetInstance()
		if cacheInstance == nil || !cacheInstance.IsEnabled() {
			c.Next()
			return
		}

		// Build cache key
		key := buildCacheKey(c, config)

		// Try to get from cache
		var cached CachedResponse
		if err := cacheInstance.Get(c.Request.Context(), key, &cached); err == nil {
			// Cache hit - serve from cache
			c.Header("X-Cache-Status", "HIT")
			for k, v := range cached.Headers {
				c.Header(k, v)
			}
			c.Data(cached.Status, cached.Headers["Content-Type"], cached.Body)
			c.Abort()
			return
		}

		// Cache miss - proceed with request
		c.Header("X-Cache-Status", "MISS")

		// Wrap response writer to capture response
		rw := &responseWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
			status:         http.StatusOK,
		}
		c.Writer = rw

		c.Next()

		// Only cache successful responses
		if rw.status >= 200 && rw.status < 300 {
			// Capture headers to cache
			headers := make(map[string]string)
			headers["Content-Type"] = rw.Header().Get("Content-Type")

			response := CachedResponse{
				Status:  rw.status,
				Headers: headers,
				Body:    rw.body.Bytes(),
			}

			// Store in cache (non-blocking)
			go func() {
				if err := cacheInstance.Set(c.Request.Context(), key, response, config.TTL); err != nil {
					logger.Warnf("Failed to cache response for key %s: %v", key, err)
				}
			}()
		}
	}
}

// buildCacheKey generates a unique cache key for the request
func buildCacheKey(c *gin.Context, config CacheConfig) string {
	builder := cache.NewKeyBuilder(config.KeyPrefix)

	// Add user ID if configured
	if config.IncludeUser {
		userID := GetUserID(c)
		if userID != "" {
			builder = builder.WithUser(userID)
		}
		companyID := GetCompanyID(c)
		if companyID != "" {
			builder = builder.WithCompany(companyID)
		}
	}

	// Add path
	builder = builder.WithResource(strings.ReplaceAll(c.Request.URL.Path, "/", "_"))

	// Add query parameters
	queryParams := make(map[string]string)
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			// Sort values for consistency
			sort.Strings(values)
			queryParams[key] = strings.Join(values, ",")
		}
	}

	if len(queryParams) > 0 {
		builder = builder.WithQuery(queryParams)
	}

	return builder.Build()
}

// Cache invalidation helpers

// InvalidateCache is a middleware that invalidates cache after successful mutations
func InvalidateCache(patterns ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Only invalidate on successful mutations
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			cacheInstance := cache.GetInstance()
			if cacheInstance != nil && cacheInstance.IsEnabled() {
				for _, pattern := range patterns {
					// Replace placeholders with actual values
					actualPattern := replacePlaceholders(pattern, c)
					go func(p string) {
						if err := cacheInstance.Invalidate(c.Request.Context(), p); err != nil {
							logger.Warnf("Failed to invalidate cache pattern %s: %v", p, err)
						}
					}(actualPattern)
				}
			}
		}
	}
}

// InvalidateUserTasksCache invalidates task caches for a specific user
func InvalidateUserTasksCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			userID := GetUserID(c)
			if userID == "" {
				return
			}

			cacheInstance := cache.GetInstance()
			if cacheInstance != nil && cacheInstance.IsEnabled() {
				pattern := cache.EmployeeTasksPattern(userID)
				go func() {
					if err := cacheInstance.Invalidate(c.Request.Context(), pattern); err != nil {
						logger.Warnf("Failed to invalidate user tasks cache: %v", err)
					}
				}()
			}
		}
	}
}

// InvalidateCompanyCache invalidates all caches for a company
func InvalidateCompanyCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			companyID := GetCompanyID(c)
			if companyID == "" {
				return
			}

			cacheInstance := cache.GetInstance()
			if cacheInstance != nil && cacheInstance.IsEnabled() {
				pattern := cache.CompanyPattern(companyID)
				go func() {
					if err := cacheInstance.Invalidate(c.Request.Context(), pattern); err != nil {
						logger.Warnf("Failed to invalidate company cache: %v", err)
					}
				}()
			}
		}
	}
}

// InvalidateDashboardsCache invalidates all dashboard caches
func InvalidateDashboardsCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			cacheInstance := cache.GetInstance()
			if cacheInstance != nil && cacheInstance.IsEnabled() {
				pattern := cache.AllDashboardsPattern()
				go func() {
					if err := cacheInstance.Invalidate(c.Request.Context(), pattern); err != nil {
						logger.Warnf("Failed to invalidate dashboards cache: %v", err)
					}
				}()
			}
		}
	}
}

// replacePlaceholders replaces {userID}, {companyID} etc with actual values
func replacePlaceholders(pattern string, c *gin.Context) string {
	result := pattern
	result = strings.ReplaceAll(result, "{userID}", GetUserID(c))
	result = strings.ReplaceAll(result, "{companyID}", GetCompanyID(c))

	// Handle path parameters
	for _, param := range c.Params {
		result = strings.ReplaceAll(result, "{"+param.Key+"}", param.Value)
	}

	return result
}

// Predefined cache configurations for common endpoints

// EmployeeTasksCacheConfig returns config for employee tasks endpoint
func EmployeeTasksCacheConfig() CacheConfig {
	return CacheConfig{
		TTL:         5 * time.Minute,
		KeyPrefix:   cache.PrefixEmployee,
		IncludeUser: true,
	}
}

// ManagerDashboardCacheConfig returns config for manager dashboard endpoint
func ManagerDashboardCacheConfig() CacheConfig {
	return CacheConfig{
		TTL:         2 * time.Minute,
		KeyPrefix:   cache.PrefixManager,
		IncludeUser: true,
	}
}

// AdminDashboardCacheConfig returns config for admin dashboard endpoint
func AdminDashboardCacheConfig() CacheConfig {
	return CacheConfig{
		TTL:         2 * time.Minute,
		KeyPrefix:   cache.PrefixAdmin,
		IncludeUser: true,
	}
}

// SuperAdminAnalyticsCacheConfig returns config for superadmin analytics endpoint
func SuperAdminAnalyticsCacheConfig() CacheConfig {
	return CacheConfig{
		TTL:         5 * time.Minute,
		KeyPrefix:   cache.PrefixSuperAdmin,
		IncludeUser: false, // SuperAdmin analytics are not user-specific
	}
}
