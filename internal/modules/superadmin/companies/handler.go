package companies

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

// GetCompanies godoc
// @Summary Listar todas empresas (SuperAdmin)
// @Description Lista todas as empresas do sistema com filtros
// @Tags SuperAdmin Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Status filter (active, inactive, suspended)"
// @Param plan query string false "Plan filter"
// @Param search query string false "Search by name, CNPJ, or email"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/companies [get]
func (h *Handler) GetCompanies(c *gin.Context) {
	var query CompanyListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	companies, total, err := h.service.GetCompanies(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, companies, query.Page, query.Limit, total)
}

// GetCompanyDetail godoc
// @Summary Detalhes de uma empresa (SuperAdmin)
// @Description Retorna detalhes completos de uma empresa
// @Tags SuperAdmin Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Success 200 {object} utils.SuccessResponse{data=CompanyDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/companies/{id} [get]
func (h *Handler) GetCompanyDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	company, err := h.service.GetCompanyDetail(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "company not found" {
			utils.SendNotFound(c, "Company")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Company details retrieved successfully", company)
}

// CreateCompany godoc
// @Summary Criar empresa (SuperAdmin)
// @Description Cria uma nova empresa
// @Tags SuperAdmin Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateCompanyRequest true "Company data"
// @Success 201 {object} utils.SuccessResponse{data=CompanyResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/companies [post]
func (h *Handler) CreateCompany(c *gin.Context) {
	var req CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	company, err := h.service.CreateCompany(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "CNPJ already registered" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Company created successfully", company)
}

// UpdateCompany godoc
// @Summary Editar empresa (SuperAdmin)
// @Description Atualiza uma empresa existente
// @Tags SuperAdmin Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Param body body UpdateCompanyRequest true "Company data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/companies/{id} [put]
func (h *Handler) UpdateCompany(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateCompany(c.Request.Context(), id, req); err != nil {
		if err.Error() == "company not found" {
			utils.SendNotFound(c, "Company")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Company updated successfully", nil)
}

// DeleteCompany godoc
// @Summary Deletar empresa (SuperAdmin)
// @Description Deleta uma empresa (soft delete)
// @Tags SuperAdmin Companies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Company ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/companies/{id} [delete]
func (h *Handler) DeleteCompany(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	if err := h.service.DeleteCompany(c.Request.Context(), id); err != nil {
		if err.Error() == "company not found" {
			utils.SendNotFound(c, "Company")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Company deleted successfully", nil)
}
