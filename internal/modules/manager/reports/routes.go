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
		// Endpoints de dados de relatorio
		reports.GET("/tasks", handler.GetTasksReport)
		reports.GET("/compliance", handler.GetComplianceReport)

		// Geracao de relatorios (PDF/Excel)
		reports.GET("/templates", handler.GetReportTemplates)
		reports.POST("/generate", handler.GenerateReport)
		reports.POST("/export", handler.ExportReport) // Legacy

		// Relatorios agendados
		reports.GET("/schedule", handler.GetScheduledReports)
		reports.POST("/schedule", handler.CreateScheduledReport)
		reports.PUT("/schedule/:id", handler.UpdateScheduledReport)
		reports.DELETE("/schedule/:id", handler.DeleteScheduledReport)
	}
}
