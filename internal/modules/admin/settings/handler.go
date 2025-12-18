package settings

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

// GetGlobalSettings godoc
// @Summary Obter configuracoes globais
// @Description Retorna todas as configuracoes do sistema
// @Tags Admin Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=GlobalSettingsResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/settings/global [get]
func (h *Handler) GetGlobalSettings(c *gin.Context) {
	settings, err := h.service.GetGlobalSettings(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Global settings retrieved successfully", settings)
}

// UpdateSMTP godoc
// @Summary Configurar SMTP
// @Description Atualiza configuracoes de email
// @Tags Admin Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateSMTPRequest true "SMTP settings"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/settings/smtp [put]
func (h *Handler) UpdateSMTP(c *gin.Context) {
	var req UpdateSMTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateSMTP(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "SMTP settings updated successfully", nil)
}

// UpdateAPIKeys godoc
// @Summary Configurar API Keys
// @Description Atualiza chaves de APIs externas
// @Tags Admin Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateAPIKeysRequest true "API Keys"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/settings/api-keys [put]
func (h *Handler) UpdateAPIKeys(c *gin.Context) {
	var req UpdateAPIKeysRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateAPIKeys(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "API Keys updated successfully", nil)
}

// UpdateLimits godoc
// @Summary Configurar limites
// @Description Atualiza limites padroes para novas empresas
// @Tags Admin Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateLimitsRequest true "Limits"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/settings/limits [put]
func (h *Handler) UpdateLimits(c *gin.Context) {
	var req UpdateLimitsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateLimits(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Limits updated successfully", nil)
}

// UpdateMaintenance godoc
// @Summary Configurar modo manutencao
// @Description Ativa/desativa modo de manutencao
// @Tags Admin Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateMaintenanceRequest true "Maintenance settings"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/settings/maintenance [put]
func (h *Handler) UpdateMaintenance(c *gin.Context) {
	var req UpdateMaintenanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateMaintenance(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Maintenance mode updated successfully", nil)
}
