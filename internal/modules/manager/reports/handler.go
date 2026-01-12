package reports

import (
	"fmt"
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
// @Summary Exportar relatório (legacy)
// @Description Exporta relatório em PDF ou Excel - endpoint legacy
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

// GenerateReport godoc
// @Summary Gerar relatório
// @Description Gera e retorna relatório em PDF ou Excel
// @Tags Manager Reports
// @Accept json
// @Produce application/pdf,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Security BearerAuth
// @Param body body GenerateReportRequest true "Report generation parameters"
// @Success 200 {file} binary "Report file"
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/generate [post]
func (h *Handler) GenerateReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Validar tipo e formato
	validTypes := map[ReportType]bool{
		ReportTypeTasks:      true,
		ReportTypeExtensions: true,
		ReportTypeUsers:      true,
		ReportTypeAnalytics:  true,
		ReportTypeCompliance: true,
	}
	if !validTypes[req.Type] {
		utils.SendError(c, http.StatusBadRequest, "Tipo de relatorio invalido", nil)
		return
	}

	validFormats := map[ReportFormat]bool{
		FormatPDF:   true,
		FormatExcel: true,
	}
	if !validFormats[req.Format] {
		utils.SendError(c, http.StatusBadRequest, "Formato de relatorio invalido", nil)
		return
	}

	// Obter nome do usuario
	userName := middleware.GetUserName(c)
	if userName == "" {
		userName = "Sistema"
	}

	// Gerar relatorio
	data, filename, err := h.service.GenerateReport(c.Request.Context(), companyID, req, userName)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	// Definir content-type baseado no formato
	contentType := "application/pdf"
	if req.Format == FormatExcel {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", contentType)
	c.Header("Content-Length", fmt.Sprintf("%d", len(data)))
	c.Data(http.StatusOK, contentType, data)
}

// GetReportTemplates godoc
// @Summary Listar templates de relatório
// @Description Lista os templates de relatório disponíveis
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]ReportTemplate}
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/templates [get]
func (h *Handler) GetReportTemplates(c *gin.Context) {
	templates := h.service.GetReportTemplates()
	utils.SendSuccess(c, http.StatusOK, "Templates de relatorio listados com sucesso", templates)
}

// CreateScheduledReport godoc
// @Summary Criar relatório agendado
// @Description Cria um novo relatório agendado
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateScheduledReportRequest true "Scheduled report data"
// @Success 201 {object} utils.SuccessResponse{data=ScheduledReportResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/schedule [post]
func (h *Handler) CreateScheduledReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req CreateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	report, err := h.service.CreateScheduledReport(c.Request.Context(), companyID, userID, req)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Relatorio agendado criado com sucesso", report)
}

// GetScheduledReports godoc
// @Summary Listar relatórios agendados
// @Description Lista os relatórios agendados da empresa
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]ScheduledReportResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/schedule [get]
func (h *Handler) GetScheduledReports(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	reports, err := h.service.GetScheduledReports(c.Request.Context(), companyID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Relatorios agendados listados com sucesso", reports)
}

// UpdateScheduledReport godoc
// @Summary Atualizar relatório agendado
// @Description Atualiza um relatório agendado existente
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Scheduled Report ID"
// @Param body body UpdateScheduledReportRequest true "Update data"
// @Success 200 {object} utils.SuccessResponse{data=ScheduledReportResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/schedule/{id} [put]
func (h *Handler) UpdateScheduledReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	reportIDStr := c.Param("id")
	reportID, err := primitive.ObjectIDFromHex(reportIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid report ID", nil)
		return
	}

	var req UpdateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	report, err := h.service.UpdateScheduledReport(c.Request.Context(), companyID, reportID, req)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Relatorio agendado atualizado com sucesso", report)
}

// DeleteScheduledReport godoc
// @Summary Deletar relatório agendado
// @Description Deleta um relatório agendado
// @Tags Manager Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Scheduled Report ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/reports/schedule/{id} [delete]
func (h *Handler) DeleteScheduledReport(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	reportIDStr := c.Param("id")
	reportID, err := primitive.ObjectIDFromHex(reportIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid report ID", nil)
		return
	}

	if err := h.service.DeleteScheduledReport(c.Request.Context(), companyID, reportID); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Relatorio agendado deletado com sucesso", nil)
}
