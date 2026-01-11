package billing

import (
	"net/http"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetBillingOverview godoc
// @Summary Visao geral de billing (SuperAdmin)
// @Description Retorna visao geral de faturamento do sistema
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=BillingOverviewResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/overview [get]
func (h *Handler) GetBillingOverview(c *gin.Context) {
	overview, err := h.service.GetBillingOverview(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Billing overview retrieved successfully", overview)
}
