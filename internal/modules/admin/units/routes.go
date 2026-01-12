package units

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	units := r.Group("/units")
	units.Use(middleware.AdminOnly())
	{
		// GET endpoints
		units.GET("", handler.GetUnits)
		units.GET("/:id", handler.GetUnitDetail)

		// Mutation endpoints with cache invalidation
		units.POST("",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.CreateUnit,
		)
		units.PUT("/:id",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.UpdateUnit,
		)
		units.DELETE("/:id",
			middleware.InvalidateDashboardsCache(),
			middleware.InvalidateCompanyCache(),
			handler.DeleteUnit,
		)
	}
}
