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
		units.GET("", handler.GetUnits)
		units.GET("/:id", handler.GetUnitDetail)
		units.POST("", handler.CreateUnit)
		units.PUT("/:id", handler.UpdateUnit)
		units.DELETE("/:id", handler.DeleteUnit)
	}
}
