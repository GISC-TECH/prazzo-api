package auth

import (
	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/services"
	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra as rotas do módulo de autenticação
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) {
	RegisterRoutesWithRateLimiter(r, db, cfg, nil)
}

// RegisterRoutesWithRateLimiter registra as rotas com rate limiter customizado
func RegisterRoutesWithRateLimiter(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config, rateLimiter *middleware.RateLimiter) {
	// Inicializar dependências
	repo := NewRepository(db)
	emailService := services.NewEmailService(cfg.SMTP, cfg.App)
	service := NewService(repo, emailService)
	handler := NewHandler(service)

	// Grupo de rotas de autenticação
	authGroup := r.Group("/auth")

	// Aplicar rate limiting mais restritivo para endpoints de auth
	if rateLimiter != nil {
		authGroup.Use(rateLimiter.AuthRateLimitMiddleware())
	}

	{
		// Rotas públicas (não requerem autenticação)
		authGroup.POST("/login", handler.Login)
		authGroup.POST("/forgot-password", handler.ForgotPassword)
		authGroup.POST("/reset-password", handler.ResetPassword)
		authGroup.POST("/verify-token", handler.VerifyToken)
		authGroup.POST("/refresh-token", handler.RefreshToken)
		authGroup.POST("/first-access", handler.FirstAccess)

		// Rotas protegidas (requerem autenticação)
		protected := authGroup.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/logout", handler.Logout)
		}
	}
}
