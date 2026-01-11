package support

import (
	"net/http"
	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetTicketStats godoc
// @Summary Estatisticas de tickets de suporte
// @Description Retorna estatisticas globais de tickets
// @Tags SuperAdmin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=TicketStatsResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/support/stats [get]
func (h *Handler) GetTicketStats(c *gin.Context) {
	stats, err := h.service.GetTicketStats(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Ticket statistics retrieved successfully", stats)
}

// GetTickets godoc
// @Summary Listar todos os tickets de suporte
// @Description Lista todos os tickets de todas as empresas com filtros
// @Tags SuperAdmin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Company ID filter"
// @Param status query string false "Status filter"
// @Param priority query string false "Priority filter"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/support/tickets [get]
func (h *Handler) GetTickets(c *gin.Context) {
	var query TicketListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	tickets, total, err := h.service.GetTickets(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, tickets, query.Page, query.Limit, total)
}

// GetTicketDetail godoc
// @Summary Detalhes de um ticket
// @Description Retorna detalhes completos de um ticket
// @Tags SuperAdmin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Success 200 {object} utils.SuccessResponse{data=TicketDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/support/tickets/{id} [get]
func (h *Handler) GetTicketDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ticket ID", nil)
		return
	}

	ticket, err := h.service.GetTicketDetail(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "ticket not found" {
			utils.SendNotFound(c, "Ticket")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Ticket details retrieved successfully", ticket)
}

// UpdateTicket godoc
// @Summary Atualizar ticket
// @Description Atualiza status/prioridade de um ticket
// @Tags SuperAdmin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Param body body UpdateTicketRequest true "Ticket data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/support/tickets/{id} [put]
func (h *Handler) UpdateTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ticket ID", nil)
		return
	}

	var req UpdateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateTicket(c.Request.Context(), id, req); err != nil {
		if err.Error() == "ticket not found" {
			utils.SendNotFound(c, "Ticket")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Ticket updated successfully", nil)
}

// ReplyTicket godoc
// @Summary Responder ticket como SuperAdmin
// @Description Adiciona uma resposta ao ticket como SuperAdmin
// @Tags SuperAdmin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Param body body ReplyTicketRequest true "Reply data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/support/tickets/{id}/reply [post]
func (h *Handler) ReplyTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ticket ID", nil)
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req ReplyTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Get superadmin name
	userName := "SuperAdmin"

	if err := h.service.ReplyTicket(c.Request.Context(), id, userID, userName, req); err != nil {
		if err.Error() == "ticket not found" {
			utils.SendNotFound(c, "Ticket")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Reply added successfully", nil)
}
