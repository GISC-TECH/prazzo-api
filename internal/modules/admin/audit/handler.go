package audit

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

// GetAuditLogs godoc
// @Summary Listar logs de auditoria
// @Description Lista todos os logs de auditoria com filtros
// @Tags Admin Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id query string false "User ID filter"
// @Param action query string false "Action filter"
// @Param entity_type query string false "Entity type filter"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/audit-logs [get]
func (h *Handler) GetAuditLogs(c *gin.Context) {
	var query AuditLogListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	logs, total, err := h.service.GetAuditLogs(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, logs, query.Page, query.Limit, total)
}

// GetAuditLogDetail godoc
// @Summary Detalhes de um log de auditoria
// @Description Retorna detalhes completos de um log de auditoria
// @Tags Admin Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Audit Log ID"
// @Success 200 {object} utils.SuccessResponse{data=AuditLogDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/audit-logs/{id} [get]
func (h *Handler) GetAuditLogDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid audit log ID", nil)
		return
	}

	log, err := h.service.GetAuditLogDetail(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "audit log not found" {
			utils.SendNotFound(c, "Audit log")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Audit log details retrieved successfully", log)
}
