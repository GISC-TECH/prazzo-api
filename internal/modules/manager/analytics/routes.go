package analytics

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	analytics := r.Group("/analytics")
	{
		analytics.GET("/overview", handler.GetOverview)
		analytics.GET("/completion-rate", handler.GetCompletionRate)
		analytics.GET("/delay-trends", handler.GetDelayTrends)
		analytics.GET("/employee-ranking", handler.GetEmployeeRanking)
	}
}
