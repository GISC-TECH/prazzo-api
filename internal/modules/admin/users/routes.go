package users

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	users := r.Group("/users")
	users.Use(middleware.AdminOnly())
	{
		users.GET("", handler.GetUsers)
		users.GET("/:id", handler.GetUserDetail)
		users.POST("", handler.CreateUser)
		users.PUT("/:id", handler.UpdateUser)
		users.DELETE("/:id", handler.DeleteUser)
		users.PUT("/:id/permissions", handler.UpdatePermissions)
		users.POST("/:id/reset-password", handler.ResetPassword)
	}
}
