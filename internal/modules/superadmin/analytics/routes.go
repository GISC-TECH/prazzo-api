package analytics

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	analytics := r.Group("/analytics")
	{
		// SuperAdmin analytics with caching (5 min TTL)
		analytics.GET("/overview",
			middleware.CacheMiddleware(middleware.SuperAdminAnalyticsCacheConfig()),
			handler.GetAnalyticsOverview,
		)
	}
}
