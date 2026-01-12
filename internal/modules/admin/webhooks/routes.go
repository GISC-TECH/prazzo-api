package webhooks

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registers all webhook and API key routes
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Webhook routes
	webhooks := r.Group("/webhooks")
	webhooks.Use(middleware.GestorOnly())
	{
		// List available events (before :id to avoid conflict)
		webhooks.GET("/events", handler.GetAvailableEvents)

		// CRUD operations
		webhooks.POST("", handler.CreateWebhook)
		webhooks.GET("", handler.GetWebhooks)
		webhooks.GET("/:id", handler.GetWebhook)
		webhooks.PUT("/:id", handler.UpdateWebhook)
		webhooks.DELETE("/:id", handler.DeleteWebhook)

		// Webhook actions
		webhooks.POST("/:id/test", handler.TestWebhook)
		webhooks.GET("/:id/logs", handler.GetWebhookLogs)
		webhooks.POST("/:id/regenerate-secret", handler.RegenerateWebhookSecret)
	}

	// API Key routes
	apiKeys := r.Group("/api-keys")
	apiKeys.Use(middleware.GestorOnly())
	{
		// List available permissions (before :id to avoid conflict)
		apiKeys.GET("/permissions", handler.GetAvailablePermissions)

		// CRUD operations
		apiKeys.POST("", handler.CreateAPIKey)
		apiKeys.GET("", handler.GetAPIKeys)
		apiKeys.GET("/:id", handler.GetAPIKey)
		apiKeys.DELETE("/:id", handler.RevokeAPIKey)
	}
}
