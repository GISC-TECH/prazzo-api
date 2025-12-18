package billing

import (
	"net/http"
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

// GetInvoices godoc
// @Summary Listar invoices
// @Description Lista todas as invoices com filtros
// @Tags Admin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Company ID filter"
// @Param status query string false "Status filter"
// @Param month query int false "Month filter"
// @Param year query int false "Year filter"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/billing/invoices [get]
func (h *Handler) GetInvoices(c *gin.Context) {
	var query InvoiceListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	invoices, total, err := h.service.GetInvoices(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, invoices, query.Page, query.Limit, total)
}

// GetInvoiceDetail godoc
// @Summary Detalhes de uma invoice
// @Description Retorna detalhes completos de uma invoice
// @Tags Admin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invoice ID"
// @Success 200 {object} utils.SuccessResponse{data=InvoiceDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/billing/invoices/{id} [get]
func (h *Handler) GetInvoiceDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid invoice ID", nil)
		return
	}

	invoice, err := h.service.GetInvoiceDetail(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "invoice not found" {
			utils.SendNotFound(c, "Invoice")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Invoice details retrieved successfully", invoice)
}

// SendInvoice godoc
// @Summary Enviar invoice por email
// @Description Envia invoice para o email da empresa
// @Tags Admin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invoice ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/billing/invoices/{id}/send [post]
func (h *Handler) SendInvoice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid invoice ID", nil)
		return
	}

	if err := h.service.SendInvoice(c.Request.Context(), id); err != nil {
		if err.Error() == "invoice not found" {
			utils.SendNotFound(c, "Invoice")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Invoice sent successfully", nil)
}

// GetBillingStats godoc
// @Summary Estatisticas de faturamento
// @Description Retorna estatisticas de faturamento do sistema
// @Tags Admin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=BillingStatsResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/billing/stats [get]
func (h *Handler) GetBillingStats(c *gin.Context) {
	stats, err := h.service.GetBillingStats(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Billing statistics retrieved successfully", stats)
}
