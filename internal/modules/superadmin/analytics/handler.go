package analytics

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

// GetAnalyticsOverview godoc
// @Summary Visao geral de analytics (SuperAdmin)
// @Description Retorna visao geral de analytics do sistema
// @Tags SuperAdmin Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=AnalyticsOverviewResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/analytics/overview [get]
func (h *Handler) GetAnalyticsOverview(c *gin.Context) {
	overview, err := h.service.GetAnalyticsOverview(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Analytics overview retrieved successfully", overview)
}
