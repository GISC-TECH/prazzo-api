package billing

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	billing := r.Group("/billing")
	billing.Use(middleware.AdminOnly())
	{
		billing.GET("/invoices", handler.GetInvoices)
		billing.GET("/invoices/:id", handler.GetInvoiceDetail)
		billing.POST("/invoices/:id/send", handler.SendInvoice)
		billing.GET("/stats", handler.GetBillingStats)
	}
}
