package profile

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra as rotas de perfil de colaboradores
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Todas as rotas de perfil requerem autenticação
	profile := r.Group("", middleware.AuthMiddleware())
	{
		profile.GET("/profile", handler.GetProfile)
		profile.PUT("/profile", handler.UpdateProfile)
		profile.PUT("/change-pin", handler.ChangePIN)
	}
}
