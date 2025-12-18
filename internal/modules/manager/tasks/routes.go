package tasks

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	tasks := r.Group("/tasks")
	{
		tasks.GET("", handler.GetTasks)
		tasks.POST("", handler.CreateTask)
		tasks.GET("/:id", handler.GetTaskDetail)
		tasks.PUT("/:id", handler.UpdateTask)
		tasks.DELETE("/:id", handler.DeleteTask)
		tasks.GET("/:id/timeline", handler.GetTaskTimeline)
		tasks.GET("/:id/photos", handler.GetTaskPhotos)
		tasks.POST("/:id/reminder", handler.SendReminder)
		tasks.PUT("/:id/extension", handler.ReviewExtension)
		tasks.GET("/:id/extensions", handler.GetExtensions)
		tasks.GET("/:id/export", handler.ExportTask)
	}
}
