package dashboard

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

// GetStats godoc
// @Summary Estatisticas globais SaaS
// @Description Retorna estatisticas globais do sistema para superadmin (todas empresas, usuarios, receita)
// @Tags SuperAdmin Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=DashboardStatsResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/dashboard/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.GetDashboardStats(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Dashboard statistics retrieved successfully", stats)
}

// GetQuickStats godoc
// @Summary Estatisticas rapidas
// @Description Retorna estatisticas rapidas para cards do dashboard
// @Tags SuperAdmin Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=QuickStatsResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/dashboard/quick-stats [get]
func (h *Handler) GetQuickStats(c *gin.Context) {
	stats, err := h.service.GetQuickStats(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Quick statistics retrieved successfully", stats)
}
