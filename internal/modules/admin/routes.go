package admin

import (
	"prazzo-api/internal/modules/admin/analytics"
	"prazzo-api/internal/modules/admin/audit"
	"prazzo-api/internal/modules/admin/backup"
	"prazzo-api/internal/modules/admin/billing"
	"prazzo-api/internal/modules/admin/companies"
	"prazzo-api/internal/modules/admin/dashboard"
	"prazzo-api/internal/modules/admin/profile"
	"prazzo-api/internal/modules/admin/settings"
	"prazzo-api/internal/modules/admin/support"
	"prazzo-api/internal/modules/admin/units"
	"prazzo-api/internal/modules/admin/users"
	"prazzo-api/internal/modules/admin/webhooks"
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registers all gestor routes (admin da empresa)
// All routes require gestor role only
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	// Create gestor group with authentication middleware
	gestor := r.Group("/gestor")
	gestor.Use(middleware.AuthMiddleware())
	// Note: GestorOnly middleware is applied at submodule level

	// Register all gestor submodules
	dashboard.RegisterRoutes(gestor, db)   // 1 endpoint
	companies.RegisterRoutes(gestor, db)   // 5 endpoints
	users.RegisterRoutes(gestor, db)       // 6 endpoints
	units.RegisterRoutes(gestor, db)       // 5 endpoints
	audit.RegisterRoutes(gestor, db)       // 2 endpoints
	settings.RegisterRoutes(gestor, db)    // 5 endpoints
	billing.RegisterRoutes(gestor, db)     // 4 endpoints
	analytics.RegisterRoutes(gestor, db)   // 3 endpoints
	support.RegisterRoutes(gestor, db)     // 5 endpoints
	backup.RegisterRoutes(gestor, db)      // 4 endpoints
	profile.RegisterRoutes(gestor, db)     // 3 endpoints
	webhooks.RegisterRoutes(gestor, db)    // 12 endpoints (webhooks + api-keys)

	// Backwards compatibility: also register on /admin path
	// TODO: Remove after frontend migration is complete
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	dashboard.RegisterRoutes(admin, db)
	companies.RegisterRoutes(admin, db)
	users.RegisterRoutes(admin, db)
	units.RegisterRoutes(admin, db)
	audit.RegisterRoutes(admin, db)
	settings.RegisterRoutes(admin, db)
	billing.RegisterRoutes(admin, db)
	analytics.RegisterRoutes(admin, db)
	support.RegisterRoutes(admin, db)
	backup.RegisterRoutes(admin, db)
	profile.RegisterRoutes(admin, db)
	webhooks.RegisterRoutes(admin, db)
}

// Total: 52 endpoints implemented
// - Dashboard: 1
// - Companies: 5
// - Users: 6
// - Units: 5
// - Audit: 2
// - Settings: 5
// - Billing: 4
// - Analytics: 3
// - Support: 5
// - Backup: 4
// - Profile: 3
// - Webhooks: 9 (including events list, test, logs, regenerate-secret)
// - API Keys: 4 (including permissions list)
