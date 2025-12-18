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

// GetOverview godoc
// @Summary Overview SaaS
// @Description Retorna overview do sistema (MRR, churn, usuarios ativos)
// @Tags Admin Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=OverviewResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/analytics/overview [get]
func (h *Handler) GetOverview(c *gin.Context) {
	overview, err := h.service.GetOverview(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Overview retrieved successfully", overview)
}

// GetUsage godoc
// @Summary Uso por empresa
// @Description Retorna uso de recursos por empresa
// @Tags Admin Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]UsageResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/analytics/usage [get]
func (h *Handler) GetUsage(c *gin.Context) {
	usage, err := h.service.GetUsage(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Usage statistics retrieved successfully", usage)
}

// GetRevenueAnalysis godoc
// @Summary Analise de receita
// @Description Retorna analise completa de receita (MRR, ARR, churn)
// @Tags Admin Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=RevenueAnalysisResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/analytics/revenue [get]
func (h *Handler) GetRevenueAnalysis(c *gin.Context) {
	revenue, err := h.service.GetRevenueAnalysis(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Revenue analysis retrieved successfully", revenue)
}
