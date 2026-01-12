package notifications

import (
	"prazzo-api/internal/shared/middleware"
	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// Hub instance for WebSocket connections (singleton)
var hubInstance *Hub

// GetHub returns the singleton Hub instance
func GetHub() *Hub {
	return hubInstance
}

// RegisterRoutes registers all notification routes
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) *Hub {
	// Create repository
	repo := NewRepository(db)

	// Create email service
	emailService := NewEmailService(cfg.SMTP)

	// Create WebSocket hub and start it
	hubInstance = NewHub()
	go hubInstance.Run()

	// Create service with dependencies
	service := NewService(repo, emailService, hubInstance)

	// Create handler
	handler := NewHandler(service, hubInstance)

	// Public notification routes (require authentication)
	notifications := r.Group("/notifications")
	notifications.Use(middleware.AuthMiddleware())
	{
		notifications.GET("", handler.GetNotifications)
		notifications.GET("/unread-count", handler.GetUnreadCount)
		notifications.PUT("/:id/read", handler.MarkAsRead)
		notifications.PUT("/read-all", handler.MarkAllAsRead)
		notifications.DELETE("/:id", handler.DeleteNotification)
		notifications.GET("/preferences", handler.GetPreferences)
		notifications.PUT("/preferences", handler.UpdatePreferences)
	}

	// WebSocket endpoint (with token in query param for browser compatibility)
	ws := r.Group("/ws")
	{
		ws.GET("/notifications", HandleWebSocketWithToken(hubInstance))
	}

	return hubInstance
}

// RegisterSuperadminRoutes registers superadmin notification routes
func RegisterSuperadminRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) {
	// Get existing hub instance or create new one
	if hubInstance == nil {
		hubInstance = NewHub()
		go hubInstance.Run()
	}

	// Create repository and services
	repo := NewRepository(db)
	emailService := NewEmailService(cfg.SMTP)
	service := NewService(repo, emailService, hubInstance)
	handler := NewHandler(service, hubInstance)

	// Superadmin notification routes
	notifications := r.Group("/notifications")
	notifications.Use(middleware.SuperAdminOnly())
	{
		notifications.POST("/broadcast", handler.Broadcast)
		notifications.GET("/ws-stats", handler.GetWebSocketStats)
	}
}

// GetService returns a notification service instance for use in other modules
func GetService(db *mongo.Database, cfg *config.Config) *Service {
	repo := NewRepository(db)
	emailService := NewEmailService(cfg.SMTP)
	return NewService(repo, emailService, hubInstance)
}
