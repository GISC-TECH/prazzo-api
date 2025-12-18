package team

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	team := r.Group("/team")
	{
		team.GET("/members", handler.GetMembers)
		team.GET("/:userId/performance", handler.GetPerformance)
		team.POST("/:userId/review", handler.CreateReview)
		team.GET("/:userId/tasks", handler.GetUserTasks)
	}
}
