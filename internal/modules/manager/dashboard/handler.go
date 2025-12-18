package dashboard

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

// GetStats godoc
// @Summary Estatísticas do dashboard
// @Description Retorna estatísticas completas do dashboard do gestor
// @Tags Manager Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=StatsResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/dashboard/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	// Obter company_id do contexto
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	stats, err := h.service.GetStats(c.Request.Context(), companyID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Dashboard stats retrieved successfully", stats)
}

// GetRecentTasks godoc
// @Summary Tarefas recentes
// @Description Retorna lista de tarefas recentes do dashboard
// @Tags Manager Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]RecentTaskResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/dashboard/recent-tasks [get]
func (h *Handler) GetRecentTasks(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	tasks, err := h.service.GetRecentTasks(c.Request.Context(), companyID, 10)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Recent tasks retrieved successfully", tasks)
}

// GetTeamPerformance godoc
// @Summary Performance da equipe
// @Description Retorna métricas de performance de cada membro da equipe
// @Tags Manager Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]TeamPerformanceResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/dashboard/team-performance [get]
func (h *Handler) GetTeamPerformance(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	performance, err := h.service.GetTeamPerformance(c.Request.Context(), companyID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Team performance retrieved successfully", performance)
}
