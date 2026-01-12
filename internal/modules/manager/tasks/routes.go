package tasks

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	tasks := r.Group("/tasks")
	{
		// GET endpoints (no caching needed here as manager views are less frequent)
		tasks.GET("", handler.GetTasks)
		tasks.GET("/:id", handler.GetTaskDetail)
		tasks.GET("/:id/timeline", handler.GetTaskTimeline)
		tasks.GET("/:id/photos", handler.GetTaskPhotos)
		tasks.GET("/:id/extensions", handler.GetExtensions)
		tasks.GET("/:id/export", handler.ExportTask)

		// Mutation endpoints with cache invalidation
		tasks.POST("",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.CreateTask,
		)
		tasks.PUT("/:id",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.UpdateTask,
		)
		tasks.DELETE("/:id",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.DeleteTask,
		)
		tasks.POST("/:id/reminder", handler.SendReminder)
		tasks.PUT("/:id/extension",
			middleware.InvalidateDashboardsCache(),
			handler.ReviewExtension,
		)
	}
}
