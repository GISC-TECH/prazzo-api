package system

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	system := r.Group("/system")
	{
		system.GET("/health", handler.GetSystemHealth)
		system.GET("/config", handler.GetSystemConfig)
		system.POST("/maintenance", handler.SetMaintenanceMode)
	}
}
