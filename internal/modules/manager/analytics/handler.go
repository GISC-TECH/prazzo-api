package analytics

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

// GetOverview godoc
// @Summary Overview geral
// @Description Retorna overview geral de analytics
// @Tags Manager Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=OverviewResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/analytics/overview [get]
func (h *Handler) GetOverview(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	overview, err := h.service.GetOverview(c.Request.Context(), companyID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Overview retrieved successfully", overview)
}

// GetCompletionRate godoc
// @Summary Taxa de conclusão
// @Description Retorna taxa de conclusão ao longo do tempo
// @Tags Manager Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} utils.SuccessResponse{data=[]CompletionRatePoint}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/analytics/completion-rate [get]
func (h *Handler) GetCompletionRate(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query AnalyticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	completionRate, err := h.service.GetCompletionRate(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Completion rate retrieved successfully", completionRate)
}

// GetDelayTrends godoc
// @Summary Tendências de atrasos
// @Description Retorna tendências de atrasos ao longo do tempo
// @Tags Manager Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} utils.SuccessResponse{data=[]DelayTrendPoint}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/analytics/delay-trends [get]
func (h *Handler) GetDelayTrends(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query AnalyticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	delayTrends, err := h.service.GetDelayTrends(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Delay trends retrieved successfully", delayTrends)
}

// GetEmployeeRanking godoc
// @Summary Ranking de colaboradores
// @Description Retorna ranking de colaboradores por performance
// @Tags Manager Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} utils.SuccessResponse{data=[]EmployeeRankItem}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/analytics/employee-ranking [get]
func (h *Handler) GetEmployeeRanking(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query AnalyticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	ranking, err := h.service.GetEmployeeRanking(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Employee ranking retrieved successfully", ranking)
}
