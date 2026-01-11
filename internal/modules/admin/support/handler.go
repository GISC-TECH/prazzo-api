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

// GetTickets godoc
// @Summary Listar tickets de suporte
// @Description Lista todos os tickets da empresa com filtros
// @Tags Admin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Status filter"
// @Param priority query string false "Priority filter"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/support/tickets [get]
func (h *Handler) GetTickets(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query TicketListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	tickets, total, err := h.service.GetTickets(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, tickets, query.Page, query.Limit, total)
}

// CreateTicket godoc
// @Summary Criar ticket de suporte
// @Description Cria um novo ticket de suporte para a empresa
// @Tags Admin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateTicketRequest true "Ticket data"
// @Success 201 {object} utils.SuccessResponse{data=CreateTicketResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/support/tickets [post]
func (h *Handler) CreateTicket(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	result, err := h.service.CreateTicket(c.Request.Context(), companyID, req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Ticket created successfully", result)
}

// GetTicketDetail godoc
// @Summary Detalhes de um ticket
// @Description Retorna detalhes completos de um ticket da empresa
// @Tags Admin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Success 200 {object} utils.SuccessResponse{data=TicketDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/support/tickets/{id} [get]
func (h *Handler) GetTicketDetail(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ticket ID", nil)
		return
	}

	ticket, err := h.service.GetTicketDetail(c.Request.Context(), id, companyID)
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
// @Description Atualiza status/prioridade de um ticket da empresa
// @Tags Admin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Param body body UpdateTicketRequest true "Ticket data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/support/tickets/{id} [put]
func (h *Handler) UpdateTicket(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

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

	if err := h.service.UpdateTicket(c.Request.Context(), id, companyID, req); err != nil {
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
// @Summary Responder ticket
// @Description Adiciona uma resposta ao ticket da empresa
// @Tags Admin Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID"
// @Param body body ReplyTicketRequest true "Reply data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/support/tickets/{id}/reply [post]
func (h *Handler) ReplyTicket(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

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

	// Get gestor name (mock for now)
	userName := "Gestor"

	if err := h.service.ReplyTicket(c.Request.Context(), id, companyID, userID, userName, req); err != nil {
		if err.Error() == "ticket not found" {
			utils.SendNotFound(c, "Ticket")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Reply added successfully", nil)
}
