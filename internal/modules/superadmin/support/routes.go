package support

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	support := r.Group("/support")
	{
		support.GET("/stats", handler.GetTicketStats)
		support.GET("/tickets", handler.GetTickets)
		support.GET("/tickets/:id", handler.GetTicketDetail)
		support.PUT("/tickets/:id", handler.UpdateTicket)
		support.POST("/tickets/:id/reply", handler.ReplyTicket)
	}
}
