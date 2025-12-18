package profile

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	// Profile routes
	r.GET("/profile", handler.GetProfile)
	r.PUT("/profile", handler.UpdateProfile)
	r.PUT("/change-password", handler.ChangePassword)

	// Settings routes
	r.GET("/settings", handler.GetSettings)
	r.PUT("/settings", handler.UpdateSettings)
}
