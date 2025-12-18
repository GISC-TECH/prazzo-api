package units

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

// GetUnits godoc
// @Summary Listar unidades
// @Description Lista todas as unidades com filtros
// @Tags Admin Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Company ID filter"
// @Param status query string false "Status filter"
// @Param search query string false "Search by name or code"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/units [get]
func (h *Handler) GetUnits(c *gin.Context) {
	var query UnitListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	units, total, err := h.service.GetUnits(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, units, query.Page, query.Limit, total)
}

// GetUnitDetail godoc
// @Summary Detalhes de uma unidade
// @Description Retorna detalhes completos de uma unidade
// @Tags Admin Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Unit ID"
// @Success 200 {object} utils.SuccessResponse{data=UnitDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/units/{id} [get]
func (h *Handler) GetUnitDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid unit ID", nil)
		return
	}

	unit, err := h.service.GetUnitDetail(c.Request.Context(), id)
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

// CreateUnit godoc
// @Summary Criar unidade
// @Description Cria uma nova unidade
// @Tags Admin Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateUnitRequest true "Unit data"
// @Success 201 {object} utils.SuccessResponse{data=UnitResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/units [post]
func (h *Handler) CreateUnit(c *gin.Context) {
	var req CreateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	unit, err := h.service.CreateUnit(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "company not found" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Unit created successfully", unit)
}

// UpdateUnit godoc
// @Summary Editar unidade
// @Description Atualiza uma unidade existente
// @Tags Admin Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Unit ID"
// @Param body body UpdateUnitRequest true "Unit data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/units/{id} [put]
func (h *Handler) UpdateUnit(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid unit ID", nil)
		return
	}

	var req UpdateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateUnit(c.Request.Context(), id, req); err != nil {
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Unit updated successfully", nil)
}

// DeleteUnit godoc
// @Summary Deletar unidade
// @Description Deleta uma unidade (soft delete)
// @Tags Admin Units
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Unit ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/units/{id} [delete]
func (h *Handler) DeleteUnit(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid unit ID", nil)
		return
	}

	if err := h.service.DeleteUnit(c.Request.Context(), id); err != nil {
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Unit deleted successfully", nil)
}
