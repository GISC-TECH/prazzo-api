package companies

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	companies := r.Group("/companies")
	companies.Use(middleware.AdminOnly())
	{
		companies.GET("", handler.GetCompanies)
		companies.GET("/:id", handler.GetCompanyDetail)
		companies.POST("", handler.CreateCompany)
		companies.PUT("/:id", handler.UpdateCompany)
		companies.DELETE("/:id", handler.DeleteCompany)
	}
}
