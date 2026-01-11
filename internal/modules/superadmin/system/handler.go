package system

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

// GetSystemHealth godoc
// @Summary Status de saude do sistema (SuperAdmin)
// @Description Retorna status de saude do sistema
// @Tags SuperAdmin System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=SystemHealthResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/system/health [get]
func (h *Handler) GetSystemHealth(c *gin.Context) {
	health, err := h.service.GetSystemHealth(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "System health retrieved successfully", health)
}

// GetSystemConfig godoc
// @Summary Configuracao do sistema (SuperAdmin)
// @Description Retorna configuracao do sistema
// @Tags SuperAdmin System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=SystemConfigResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/system/config [get]
func (h *Handler) GetSystemConfig(c *gin.Context) {
	config, err := h.service.GetSystemConfig(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "System config retrieved successfully", config)
}

// SetMaintenanceMode godoc
// @Summary Modo de manutencao (SuperAdmin)
// @Description Ativa ou desativa modo de manutencao
// @Tags SuperAdmin System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body MaintenanceModeRequest true "Maintenance mode settings"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/system/maintenance [post]
func (h *Handler) SetMaintenanceMode(c *gin.Context) {
	var req MaintenanceModeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.SetMaintenanceMode(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	message := "Maintenance mode disabled"
	if req.Enabled {
		message = "Maintenance mode enabled"
	}

	utils.SendSuccess(c, http.StatusOK, message, nil)
}
