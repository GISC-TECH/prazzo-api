package tasks

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra as rotas de tarefas de colaboradores
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Todas as rotas de tarefas requerem autenticação
	tasks := r.Group("", middleware.AuthMiddleware())
	{
		tasks.GET("/tasks", handler.GetTasks)
		tasks.GET("/tasks/:id", handler.GetTaskDetail)
		tasks.POST("/tasks/:id/complete", handler.CompleteTask)
		tasks.POST("/tasks/:id/photos", handler.UploadPhoto)
		tasks.POST("/tasks/:id/extend", handler.ExtendTask)
		tasks.GET("/tasks/:id/photos", handler.GetTaskPhotos)
		tasks.GET("/history", handler.GetTaskHistory)
	}
}
