package backup

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	backup := r.Group("/backup")
	backup.Use(middleware.AdminOnly())
	{
		backup.POST("/create", handler.CreateBackup)
		backup.GET("/list", handler.GetBackups)
		backup.POST("/restore/:id", handler.RestoreBackup)
		backup.GET("/download/:id", handler.DownloadBackup)
	}
}
