package settings

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	settings := r.Group("/settings")
	settings.Use(middleware.AdminOnly())
	{
		settings.GET("/global", handler.GetGlobalSettings)
		settings.PUT("/smtp", handler.UpdateSMTP)
		settings.PUT("/api-keys", handler.UpdateAPIKeys)
		settings.PUT("/limits", handler.UpdateLimits)
		settings.PUT("/maintenance", handler.UpdateMaintenance)
	}
}
