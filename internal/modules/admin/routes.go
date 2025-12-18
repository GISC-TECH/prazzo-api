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
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registers all admin routes
// All routes require admin role only
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	// Create admin group with authentication middleware
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	// Note: AdminOnly middleware is applied at submodule level

	// Register all admin submodules
	dashboard.RegisterRoutes(admin, db)   // 1 endpoint
	companies.RegisterRoutes(admin, db)   // 5 endpoints
	users.RegisterRoutes(admin, db)       // 6 endpoints
	units.RegisterRoutes(admin, db)       // 5 endpoints
	audit.RegisterRoutes(admin, db)       // 2 endpoints
	settings.RegisterRoutes(admin, db)    // 5 endpoints
	billing.RegisterRoutes(admin, db)     // 4 endpoints
	analytics.RegisterRoutes(admin, db)   // 3 endpoints
	support.RegisterRoutes(admin, db)     // 4 endpoints
	backup.RegisterRoutes(admin, db)      // 4 endpoints
	profile.RegisterRoutes(admin, db)     // 3 endpoints
}

// Total: 39 endpoints implemented
// - Dashboard: 1
// - Companies: 5
// - Users: 6
// - Units: 5
// - Audit: 2
// - Settings: 5
// - Billing: 4
// - Analytics: 3
// - Support: 4
// - Backup: 4
