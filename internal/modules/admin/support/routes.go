package support

import (
	"prazzo-api/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	support := r.Group("/support")
	support.Use(middleware.AdminOnly())
	{
		support.GET("/tickets", handler.GetTickets)
		support.POST("/tickets", handler.CreateTicket)
		support.GET("/tickets/:id", handler.GetTicketDetail)
		support.PUT("/tickets/:id", handler.UpdateTicket)
		support.POST("/tickets/:id/reply", handler.ReplyTicket)
	}
}
