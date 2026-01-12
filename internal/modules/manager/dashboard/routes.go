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
	{
		// Dashboard endpoints with caching (2 min TTL)
		dashboard.GET("/stats",
			middleware.CacheMiddleware(middleware.ManagerDashboardCacheConfig()),
			handler.GetStats,
		)
		dashboard.GET("/recent-tasks",
			middleware.CacheMiddleware(middleware.ManagerDashboardCacheConfig()),
			handler.GetRecentTasks,
		)
		dashboard.GET("/team-performance",
			middleware.CacheMiddleware(middleware.ManagerDashboardCacheConfig()),
			handler.GetTeamPerformance,
		)
	}
}
