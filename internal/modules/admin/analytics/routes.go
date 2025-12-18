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
	analytics.Use(middleware.AdminOnly())
	{
		analytics.GET("/overview", handler.GetOverview)
		analytics.GET("/usage", handler.GetUsage)
		analytics.GET("/revenue", handler.GetRevenueAnalysis)
	}
}
