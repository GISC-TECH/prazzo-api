package profile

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

// GetProfile godoc
// @Summary Obter perfil do colaborador
// @Description Retorna os dados completos do perfil do colaborador autenticado
// @Tags Employee Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=ProfileResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	profile, err := h.service.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Profile retrieved successfully", profile)
}

// UpdateProfile godoc
// @Summary Atualizar perfil do colaborador
// @Description Atualiza os dados do perfil do colaborador autenticado
// @Tags Employee Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateProfileRequest true "Profile data"
// @Success 200 {object} utils.SuccessResponse{data=ProfileResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse request body
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	profile, err := h.service.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		if err.Error() == "guest users cannot update profile" {
			utils.SendForbidden(c, err.Error())
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Profile updated successfully", profile)
}

// ChangePIN godoc
// @Summary Trocar PIN do colaborador
// @Description Altera o PIN de acesso do colaborador autenticado
// @Tags Employee Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ChangePINRequest true "PIN change data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/change-pin [put]
func (h *Handler) ChangePIN(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse request body
	var req ChangePINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ChangePIN(c.Request.Context(), userID, req); err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		if err.Error() == "guest users cannot have PIN" {
			utils.SendForbidden(c, err.Error())
			return
		}
		if err.Error() == "current PIN is incorrect" {
			utils.SendUnauthorized(c, err.Error())
			return
		}
		if err.Error() == "new PIN must be different from current PIN" || err.Error() == "PIN not configured for this user" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "PIN changed successfully", nil)
}
