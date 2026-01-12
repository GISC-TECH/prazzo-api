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
		// GET endpoints with caching (5 min TTL)
		tasks.GET("/tasks",
			middleware.CacheMiddleware(middleware.EmployeeTasksCacheConfig()),
			handler.GetTasks,
		)
		tasks.GET("/tasks/:id", handler.GetTaskDetail)
		tasks.GET("/tasks/:id/photos", handler.GetTaskPhotos)
		tasks.GET("/history", handler.GetTaskHistory)

		// POST endpoints with cache invalidation
		tasks.POST("/tasks/:id/complete",
			middleware.InvalidateUserTasksCache(),
			middleware.InvalidateDashboardsCache(),
			handler.CompleteTask,
		)
		tasks.POST("/tasks/:id/photos", handler.UploadPhoto)
		tasks.POST("/tasks/:id/extend", handler.ExtendTask)
	}
}
