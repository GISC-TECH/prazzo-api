package dashboard

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	dashboard := r.Group("/dashboard")
	dashboard.Use(middleware.AdminOnly())
	{
		// Dashboard stats with caching (2 min TTL)
		dashboard.GET("/stats",
			middleware.CacheMiddleware(middleware.AdminDashboardCacheConfig()),
			handler.GetStats,
		)
	}
}
