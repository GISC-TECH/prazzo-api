package auth

import (
	"prazzo-api/internal/shared/services"
	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra as rotas de autenticação de colaboradores
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) {
	repo := NewRepository(db)
	emailService := services.NewEmailService(cfg.SMTP, cfg.App)
	service := NewService(repo, emailService)
	handler := NewHandler(service)

	// Rotas públicas (sem autenticação)
	r.GET("/units", handler.GetUnits)
	r.GET("/units/:unitId/users", handler.GetUnitUsers)
	r.POST("/auth/pin", handler.LoginWithPIN)
	r.POST("/auth/guest", handler.LoginAsGuest)
	r.POST("/register", handler.Register)
	r.POST("/forgot-pin", handler.ForgotPIN)
	r.POST("/verify-pin", handler.VerifyPINToken)
	r.PUT("/reset-pin", handler.ResetPIN)
}
