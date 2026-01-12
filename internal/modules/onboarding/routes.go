package onboarding

import (
	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/services"
	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra as rotas do modulo de onboarding
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) {
	RegisterRoutesWithRateLimiter(r, db, cfg, nil)
}

// RegisterRoutesWithRateLimiter registra as rotas com rate limiter customizado
func RegisterRoutesWithRateLimiter(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config, rateLimiter *middleware.RateLimiter) {
	// Inicializar dependencias
	repo := NewRepository(db)
	emailService := services.NewEmailService(cfg.SMTP, cfg.App)
	service := NewService(repo, emailService)
	handler := NewHandler(service)

	// ===============================================
	// ROTAS PUBLICAS (sem autenticacao)
	// ===============================================
	publicGroup := r.Group("/onboarding")
	{
		// Aplicar rate limiting mais restritivo para registro
		if rateLimiter != nil {
			publicGroup.Use(rateLimiter.AuthRateLimitMiddleware())
		}

		// POST /api/v1/onboarding/register - Registro self-service de empresa
		publicGroup.POST("/register", handler.Register)

		// GET /api/v1/onboarding/plans - Listar planos disponiveis
		publicGroup.GET("/plans", handler.GetPlans)
	}

	// ===============================================
	// ROTAS AUTENTICADAS (qualquer usuario autenticado)
	// ===============================================
	authenticatedGroup := r.Group("/onboarding")
	authenticatedGroup.Use(middleware.AuthMiddleware())
	{
		// GET /api/v1/onboarding/progress - Progresso do onboarding
		authenticatedGroup.GET("/progress", handler.GetProgress)

		// PUT /api/v1/onboarding/steps/:stepId/complete - Concluir step
		authenticatedGroup.PUT("/steps/:stepId/complete", handler.CompleteStep)

		// GET /api/v1/onboarding/trial-info - Informacoes do trial
		authenticatedGroup.GET("/trial-info", handler.GetTrialInfo)

		// POST /api/v1/onboarding/activate - Ativar subscription (apenas gestor)
		gestorGroup := authenticatedGroup.Group("")
		gestorGroup.Use(middleware.GestorOnly())
		{
			gestorGroup.POST("/activate", handler.Activate)
		}
	}

	// ===============================================
	// ROTAS SUPERADMIN
	// ===============================================
	superadminGroup := r.Group("/superadmin/onboarding")
	superadminGroup.Use(middleware.AuthMiddleware())
	superadminGroup.Use(middleware.SuperAdminOnly())
	{
		// GET /api/v1/superadmin/onboarding/pending-trials - Listar trials pendentes
		superadminGroup.GET("/pending-trials", handler.GetPendingTrials)

		// POST /api/v1/superadmin/onboarding/extend-trial/:companyId - Estender trial
		superadminGroup.POST("/extend-trial/:companyId", handler.ExtendTrial)

		// POST /api/v1/superadmin/onboarding/deactivate-expired - Desativar trials expirados
		superadminGroup.POST("/deactivate-expired", handler.DeactivateExpiredTrials)

		// POST /api/v1/superadmin/onboarding/send-expiring-emails - Enviar emails de expiracao
		superadminGroup.POST("/send-expiring-emails", handler.SendTrialExpiringEmails)

		// GET /api/v1/superadmin/onboarding/stats - Estatisticas de onboarding
		superadminGroup.GET("/stats", handler.GetOnboardingStats)
	}
}

// GetService retorna uma instancia do service para uso em outros modulos
// (para triggers de onboarding steps)
func GetService(db *mongo.Database, cfg *config.Config) *Service {
	repo := NewRepository(db)
	emailService := services.NewEmailService(cfg.SMTP, cfg.App)
	return NewService(repo, emailService)
}
