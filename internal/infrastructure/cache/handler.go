package cache

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers cache management routes
func RegisterRoutes(r *gin.RouterGroup) {
	cacheGroup := r.Group("/cache")
	{
		cacheGroup.GET("/stats", GetCacheStats)
		cacheGroup.GET("/health", GetCacheHealth)
		cacheGroup.POST("/invalidate", InvalidateCacheHandler)
	}
}

// GetCacheStats returns cache statistics
// @Summary Get cache statistics
// @Description Returns Redis cache hit/miss statistics
// @Tags Cache
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/superadmin/cache/stats [get]
func GetCacheStats(c *gin.Context) {
	cacheInstance := GetInstance()
	if cacheInstance == nil || !cacheInstance.IsEnabled() {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Cache is disabled",
			"data": gin.H{
				"enabled": false,
			},
		})
		return
	}

	stats, err := cacheInstance.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get cache stats",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache stats retrieved successfully",
		"data": gin.H{
			"enabled":   true,
			"hits":      stats.Hits,
			"misses":    stats.Misses,
			"keys":      stats.Keys,
			"hit_rate":  stats.HitRate,
			"memory":    stats.Memory,
		},
	})
}

// GetCacheHealth returns cache health status
// @Summary Get cache health status
// @Description Returns Redis connection health
// @Tags Cache
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/superadmin/cache/health [get]
func GetCacheHealth(c *gin.Context) {
	cacheInstance := GetInstance()
	if cacheInstance == nil || !cacheInstance.IsEnabled() {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"status":  "disabled",
				"enabled": false,
			},
		})
		return
	}

	err := cacheInstance.HealthCheck(c.Request.Context())
	status := "healthy"
	if err != nil {
		status = "unhealthy"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"status":  status,
			"enabled": true,
		},
	})
}

// InvalidateCacheRequest represents a cache invalidation request
type InvalidateCacheRequest struct {
	Pattern string `json:"pattern" binding:"required"`
}

// InvalidateCacheHandler invalidates cache entries by pattern
// @Summary Invalidate cache
// @Description Invalidates cache entries matching the given pattern
// @Tags Cache
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body InvalidateCacheRequest true "Invalidation pattern"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/superadmin/cache/invalidate [post]
func InvalidateCacheHandler(c *gin.Context) {
	cacheInstance := GetInstance()
	if cacheInstance == nil || !cacheInstance.IsEnabled() {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Cache is disabled, nothing to invalidate",
		})
		return
	}

	var req InvalidateCacheRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request",
			"error":   err.Error(),
		})
		return
	}

	if err := cacheInstance.Invalidate(c.Request.Context(), req.Pattern); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to invalidate cache",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache invalidated successfully",
		"data": gin.H{
			"pattern": req.Pattern,
		},
	})
}
