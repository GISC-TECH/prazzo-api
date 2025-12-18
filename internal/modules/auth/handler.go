package auth

import (
	"net/http"

	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

// Handler gerencia as requisições HTTP relacionadas à autenticação
type Handler struct {
	service *Service
}

// NewHandler cria uma nova instância do handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Login realiza o login do usuário
// @Summary Login do usuário
// @Description Autentica um usuário com email e senha
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Dados de login"
// @Success 200 {object} utils.SuccessResponse{data=LoginResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Autenticar usuário
	user, accessToken, refreshToken, err := h.service.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		utils.SendUnauthorized(c, err.Error())
		return
	}

	// Preparar resposta
	response := LoginResponse{
		User:         user,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}

	utils.SendSuccess(c, http.StatusOK, "Login successful", response)
}

// Logout realiza o logout do usuário
// @Summary Logout do usuário
// @Description Realiza o logout do usuário autenticado
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		utils.SendUnauthorized(c, "User not authenticated")
		return
	}

	// Realizar logout
	if err := h.service.Logout(userID); err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Logout successful", nil)
}

// ForgotPassword inicia o processo de recuperação de senha
// @Summary Esqueci minha senha
// @Description Envia um email com link para redefinição de senha
// @Tags auth
// @Accept json
// @Produce json
// @Param request body ForgotPasswordRequest true "Email do usuário"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/forgot-password [post]
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Gerar token de redefinição
	_, err := h.service.GenerateResetToken(req.Email)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	// Sempre retornar sucesso por questões de segurança
	utils.SendSuccess(c, http.StatusOK, "If the email exists, a password reset link has been sent", nil)
}

// ResetPassword redefine a senha usando o token
// @Summary Redefinir senha
// @Description Redefine a senha do usuário usando o token recebido por email
// @Tags auth
// @Accept json
// @Produce json
// @Param request body ResetPasswordRequest true "Token e nova senha"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/reset-password [post]
func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Redefinir senha
	if err := h.service.ResetPassword(req.Token, req.NewPassword); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Password reset successful", nil)
}

// VerifyToken verifica se um token é válido
// @Summary Verificar token
// @Description Verifica se um token JWT é válido
// @Tags auth
// @Accept json
// @Produce json
// @Param request body VerifyTokenRequest true "Token a ser verificado"
// @Success 200 {object} utils.SuccessResponse{data=VerifyTokenResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/auth/verify-token [post]
func (h *Handler) VerifyToken(c *gin.Context) {
	var req VerifyTokenRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Validar token
	claims, err := h.service.ValidateToken(req.Token)
	if err != nil {
		response := VerifyTokenResponse{
			Valid: false,
		}
		utils.SendSuccess(c, http.StatusOK, "Token validation result", response)
		return
	}

	// Converter UserID string para ObjectID
	userID, err := utils.GetUserIDFromClaims(claims)
	if err != nil {
		response := VerifyTokenResponse{
			Valid: false,
		}
		utils.SendSuccess(c, http.StatusOK, "Token validation result", response)
		return
	}

	// Buscar dados do usuário
	user, err := h.service.repo.FindUserByID(userID)
	if err != nil {
		response := VerifyTokenResponse{
			Valid: false,
		}
		utils.SendSuccess(c, http.StatusOK, "Token validation result", response)
		return
	}

	response := VerifyTokenResponse{
		Valid:  true,
		User:   user,
		Claims: claims,
	}

	utils.SendSuccess(c, http.StatusOK, "Token is valid", response)
}

// RefreshToken gera um novo access token
// @Summary Refresh token
// @Description Gera um novo access token usando o refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token"
// @Success 200 {object} utils.SuccessResponse{data=RefreshTokenResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/refresh-token [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Gerar novos tokens
	newAccessToken, newRefreshToken, err := h.service.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		utils.SendUnauthorized(c, err.Error())
		return
	}

	response := RefreshTokenResponse{
		Token:        newAccessToken,
		RefreshToken: newRefreshToken,
	}

	utils.SendSuccess(c, http.StatusOK, "Token refreshed successfully", response)
}

// FirstAccess processa o primeiro acesso de um usuário
// @Summary Primeiro acesso
// @Description Processa o primeiro acesso de um usuário, definindo senha e dados pessoais
// @Tags auth
// @Accept json
// @Produce json
// @Param request body FirstAccessRequest true "Dados do primeiro acesso"
// @Success 200 {object} utils.SuccessResponse{data=FirstAccessResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/auth/first-access [post]
func (h *Handler) FirstAccess(c *gin.Context) {
	var req FirstAccessRequest

	// Validar request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Processar primeiro acesso
	user, accessToken, refreshToken, err := h.service.FirstAccess(
		req.Email,
		req.Token,
		req.NewPassword,
		req.Name,
		req.Phone,
	)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response := FirstAccessResponse{
		User:         user,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}

	utils.SendSuccess(c, http.StatusOK, "First access completed successfully", response)
}
