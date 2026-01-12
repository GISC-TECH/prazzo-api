package superadmin

import (
	"prazzo-api/internal/infrastructure/cache"
	"prazzo-api/internal/modules/superadmin/analytics"
	"prazzo-api/internal/modules/superadmin/billing"
	"prazzo-api/internal/modules/superadmin/companies"
	"prazzo-api/internal/modules/superadmin/dashboard"
	"prazzo-api/internal/modules/superadmin/support"
	"prazzo-api/internal/modules/superadmin/system"
	"prazzo-api/internal/modules/superadmin/users"
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registers all superadmin routes (SaaS admin)
// All routes require superadmin role only
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	// Create superadmin group with authentication middleware
	superadmin := r.Group("/superadmin")
	superadmin.Use(middleware.AuthMiddleware())
	superadmin.Use(middleware.SuperAdminOnly())

	// Register all superadmin submodules
	dashboard.RegisterRoutes(superadmin, db) // Global SaaS stats
	companies.RegisterRoutes(superadmin, db) // CRUD all companies
	users.RegisterRoutes(superadmin, db)     // Manage all users
	billing.RegisterRoutes(superadmin, db)   // Global billing
	analytics.RegisterRoutes(superadmin, db) // Multi-tenant analytics
	support.RegisterRoutes(superadmin, db)   // Global support tickets
	system.RegisterRoutes(superadmin, db)    // System maintenance
	cache.RegisterRoutes(superadmin)         // Cache management
}
