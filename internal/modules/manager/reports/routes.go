package reports

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	reports := r.Group("/reports")
	{
		reports.GET("/tasks", handler.GetTasksReport)
		reports.GET("/compliance", handler.GetComplianceReport)
		reports.POST("/export", handler.ExportReport)
	}
}
