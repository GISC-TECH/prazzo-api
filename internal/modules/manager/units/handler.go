package units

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

// GetUnits godoc
// @Summary Listar unidades
// @Description Lista todas as unidades da empresa do gestor
// @Tags Manager Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Status filter"
// @Param search query string false "Search by name or code"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/units [get]
func (h *Handler) GetUnits(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query UnitListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	units, total, err := h.service.GetUnits(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, units, query.Page, query.Limit, total)
}

// GetUnitDetail godoc
// @Summary Detalhes de uma unidade
// @Description Retorna detalhes completos de uma unidade
// @Tags Manager Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Unit ID"
// @Success 200 {object} utils.SuccessResponse{data=UnitDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/units/{id} [get]
func (h *Handler) GetUnitDetail(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid unit ID", nil)
		return
	}

	unit, err := h.service.GetUnitDetail(c.Request.Context(), id, companyID)
	if err != nil {
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Unit details retrieved successfully", unit)
}
