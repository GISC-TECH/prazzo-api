package billing

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registers all billing routes for superadmin
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	billing := r.Group("/billing")
	{
		// Overview and Stats
		billing.GET("/overview", handler.GetBillingOverview)
		billing.GET("/stats", handler.GetBillingStats)

		// Revenue Report
		billing.GET("/revenue-report", handler.GetRevenueReport)

		// Plans CRUD
		billing.GET("/plans", handler.GetPlans)
		billing.POST("/plans", handler.CreatePlan)
		billing.GET("/plans/:id", handler.GetPlanByID)
		billing.PUT("/plans/:id", handler.UpdatePlan)
		billing.DELETE("/plans/:id", handler.DeletePlan)

		// Subscriptions CRUD
		billing.GET("/subscriptions", handler.GetSubscriptions)
		billing.POST("/subscriptions", handler.CreateSubscription)
		billing.GET("/subscriptions/:id", handler.GetSubscriptionByID)
		billing.PUT("/subscriptions/:id", handler.UpdateSubscription)
		billing.POST("/subscriptions/:id/cancel", handler.CancelSubscription)
		billing.POST("/subscriptions/:id/upgrade", handler.UpgradeSubscription)

		// Invoices
		billing.GET("/invoices", handler.GetInvoices)
		billing.POST("/invoices", handler.GenerateInvoice)
		billing.GET("/invoices/:id", handler.GetInvoiceByID)
		billing.POST("/invoices/:id/mark-paid", handler.MarkInvoicePaid)

		// Payments
		billing.GET("/payments", handler.GetPayments)
		billing.POST("/payments", handler.ProcessPayment)
	}
}
