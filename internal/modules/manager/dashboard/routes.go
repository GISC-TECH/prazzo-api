package dashboard

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	dashboard := r.Group("/dashboard")
	{
		dashboard.GET("/stats", handler.GetStats)
		dashboard.GET("/recent-tasks", handler.GetRecentTasks)
		dashboard.GET("/team-performance", handler.GetTeamPerformance)
	}
}
