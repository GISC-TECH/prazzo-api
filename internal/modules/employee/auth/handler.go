package auth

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
// @Summary Lista todas as unidades disponíveis
// @Description Retorna lista de unidades ativas para seleção no login
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/units [get]
func (h *Handler) GetUnits(c *gin.Context) {
	units, err := h.service.GetAllUnits(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	// Converter para response
	var unitsResponse []UnitResponse
	for _, unit := range units {
		unitsResponse = append(unitsResponse, UnitResponse{
			ID:     unit.ID,
			Name:   unit.Name,
			Code:   unit.Code,
			Status: unit.Status,
		})
	}

	utils.SendSuccess(c, http.StatusOK, "Units retrieved successfully", unitsResponse)
}

// GetUnitUsers godoc
// @Summary Lista usuários de uma unidade
// @Description Retorna lista de colaboradores ativos de uma unidade específica
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param unitId path string true "Unit ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/units/{unitId}/users [get]
func (h *Handler) GetUnitUsers(c *gin.Context) {
	unitIDStr := c.Param("unitId")
	unitID, err := primitive.ObjectIDFromHex(unitIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid unit ID", nil)
		return
	}

	users, err := h.service.GetUsersByUnitID(c.Request.Context(), unitID)
	if err != nil {
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	// Converter para response
	var usersResponse []UserResponse
	for _, user := range users {
		usersResponse = append(usersResponse, UserResponse{
			ID:     user.ID,
			Name:   user.Name,
			Email:  user.Email,
			Role:   user.Role,
			Status: user.Status,
			Avatar: user.Avatar,
		})
	}

	utils.SendSuccess(c, http.StatusOK, "Users retrieved successfully", usersResponse)
}

// LoginWithPIN godoc
// @Summary Login com PIN
// @Description Autentica um colaborador usando email e PIN de 6 dígitos
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body PINLoginRequest true "Login credentials"
// @Success 200 {object} utils.SuccessResponse{data=LoginResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/auth/pin [post]
func (h *Handler) LoginWithPIN(c *gin.Context) {
	var req PINLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	response, err := h.service.LoginWithPIN(c.Request.Context(), req)
	if err != nil {
		utils.SendUnauthorized(c, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Login successful", response)
}

// LoginAsGuest godoc
// @Summary Login modo visitante
// @Description Cria um usuário temporário para acesso como visitante
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body GuestLoginRequest true "Guest login data"
// @Success 200 {object} utils.SuccessResponse{data=LoginResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/auth/guest [post]
func (h *Handler) LoginAsGuest(c *gin.Context) {
	var req GuestLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	response, err := h.service.LoginAsGuest(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Guest login successful", response)
}

// Register godoc
// @Summary Auto-cadastro de colaborador
// @Description Permite que um colaborador se cadastre na plataforma
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body RegisterRequest true "Registration data"
// @Success 201 {object} utils.SuccessResponse{data=LoginResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	response, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "email already registered" {
			utils.SendError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		if err.Error() == "unit not found" {
			utils.SendNotFound(c, "Unit")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Registration successful", response)
}

// ForgotPIN godoc
// @Summary Solicitar reset de PIN
// @Description Inicia o processo de recuperação de PIN enviando um token por email
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body ForgotPINRequest true "Email"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/forgot-pin [post]
func (h *Handler) ForgotPIN(c *gin.Context) {
	var req ForgotPINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ForgotPIN(c.Request.Context(), req); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "If the email exists, a reset token has been sent", nil)
}

// VerifyPINToken godoc
// @Summary Verificar token de reset de PIN
// @Description Valida se o token de reset é válido antes de permitir a redefinição
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body VerifyPINTokenRequest true "Token"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/employee/verify-pin [post]
func (h *Handler) VerifyPINToken(c *gin.Context) {
	var req VerifyPINTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.VerifyPINToken(c.Request.Context(), req); err != nil {
		utils.SendUnauthorized(c, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Token is valid", nil)
}

// ResetPIN godoc
// @Summary Redefinir PIN
// @Description Redefine o PIN do usuário usando um token válido
// @Tags Employee Auth
// @Accept json
// @Produce json
// @Param body body ResetPINRequest true "Reset PIN data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/reset-pin [put]
func (h *Handler) ResetPIN(c *gin.Context) {
	var req ResetPINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ResetPIN(c.Request.Context(), req); err != nil {
		if err.Error() == "invalid or expired token" {
			utils.SendUnauthorized(c, err.Error())
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "PIN reset successful", nil)
}
