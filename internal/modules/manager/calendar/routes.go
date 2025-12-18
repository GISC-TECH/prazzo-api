package calendar

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	calendar := r.Group("/calendar")
	{
		calendar.GET("/tasks", handler.GetTasksCalendar)
	}
}
