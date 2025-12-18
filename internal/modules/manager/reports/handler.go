package reports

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

// GetTasksReport godoc
// @Summary Relatório de tarefas
// @Description Gera relatório detalhado de tarefas
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param unit_id query string false "Unit ID filter"
// @Success 200 {object} utils.SuccessResponse{data=TasksReportResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/tasks [get]
func (h *Handler) GetTasksReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query ReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	report, err := h.service.GetTasksReport(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Tasks report generated successfully", report)
}

// GetComplianceReport godoc
// @Summary Relatório de compliance
// @Description Gera relatório de compliance de tarefas
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} utils.SuccessResponse{data=ComplianceReportResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/compliance [get]
func (h *Handler) GetComplianceReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query ReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	report, err := h.service.GetComplianceReport(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Compliance report generated successfully", report)
}

// ExportReport godoc
// @Summary Exportar relatório
// @Description Exporta relatório em PDF ou Excel
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ExportRequest true "Export parameters"
// @Success 200 {object} utils.SuccessResponse{data=ExportResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/export [post]
func (h *Handler) ExportReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	export, err := h.service.ExportReport(c.Request.Context(), companyID, req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Report exported successfully", export)
}
