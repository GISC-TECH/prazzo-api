package audit

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	audit := r.Group("/audit-logs")
	audit.Use(middleware.AdminOnly())
	{
		audit.GET("", handler.GetAuditLogs)
		audit.GET("/:id", handler.GetAuditLogDetail)
	}
}
