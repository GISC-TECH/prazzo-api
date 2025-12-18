package manager

import (
	"prazzo-api/internal/modules/manager/analytics"
	"prazzo-api/internal/modules/manager/calendar"
	"prazzo-api/internal/modules/manager/dashboard"
	"prazzo-api/internal/modules/manager/notifications"
	"prazzo-api/internal/modules/manager/profile"
	"prazzo-api/internal/modules/manager/reports"
	"prazzo-api/internal/modules/manager/tasks"
	"prazzo-api/internal/modules/manager/team"
	"prazzo-api/internal/modules/manager/units"
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra todas as rotas do módulo Manager
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	// Grupo de rotas do manager com autenticação e autorização
	managerGroup := r.Group("/manager")
	managerGroup.Use(middleware.AuthMiddleware())
	managerGroup.Use(middleware.ManagerOnly())
	{
		// Dashboard
		dashboard.RegisterRoutes(managerGroup, db)

		// Tasks (Tarefas)
		tasks.RegisterRoutes(managerGroup, db)

		// Team (Equipe)
		team.RegisterRoutes(managerGroup, db)

		// Calendar (Calendário)
		calendar.RegisterRoutes(managerGroup, db)

		// Notifications (Notificações)
		notifications.RegisterRoutes(managerGroup, db)

		// Reports (Relatórios)
		reports.RegisterRoutes(managerGroup, db)

		// Analytics (Análises)
		analytics.RegisterRoutes(managerGroup, db)

		// Profile and Settings (Perfil e Configurações)
		profile.RegisterRoutes(managerGroup, db)

		// Units (Unidades)
		units.RegisterRoutes(managerGroup, db)
	}
}
