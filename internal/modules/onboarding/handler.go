package onboarding

import (
	"net/http"

	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handler gerencia as requisicoes HTTP do modulo de onboarding
type Handler struct {
	service *Service
}

// NewHandler cria uma nova instancia do handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ===============================================
// ROTAS PUBLICAS (SEM AUTENTICACAO)
// ===============================================

// Register registra uma nova empresa (self-service)
// @Summary Registrar nova empresa
// @Description Registro self-service de nova empresa com trial de 14 dias
// @Tags onboarding
// @Accept json
// @Produce json
// @Param request body CompanyRegistrationRequest true "Dados de registro"
// @Success 201 {object} utils.SuccessResponse{data=CompanyRegistrationResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/onboarding/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req CompanyRegistrationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	result, err := h.service.RegisterCompany(&req)
	if err != nil {
		// Verificar se e erro de duplicidade
		if err.Error() == "email already registered" || err.Error() == "CNPJ already registered" {
			utils.SendError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Empresa registrada com sucesso", result)
}

// GetPlans retorna os planos disponiveis
// @Summary Listar planos disponiveis
// @Description Retorna todos os planos disponiveis para registro
// @Tags onboarding
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=[]Plan}
// @Router /api/v1/onboarding/plans [get]
func (h *Handler) GetPlans(c *gin.Context) {
	plans := AvailablePlans()
	utils.SendSuccess(c, http.StatusOK, "Planos disponiveis", plans)
}

// ===============================================
// ROTAS AUTENTICADAS
// ===============================================

// GetProgress retorna o progresso do onboarding
// @Summary Obter progresso do onboarding
// @Description Retorna o progresso atual do onboarding da empresa
// @Tags onboarding
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=OnboardingProgressResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/onboarding/progress [get]
func (h *Handler) GetProgress(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		utils.SendUnauthorized(c, "Company ID not found in token")
		return
	}

	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	progress, err := h.service.GetOnboardingProgress(companyID)
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Onboarding progress not found", nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Progresso do onboarding", progress)
}

// CompleteStep marca um step como concluido
// @Summary Concluir step do onboarding
// @Description Marca um step especifico como concluido
// @Tags onboarding
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param stepId path string true "ID do step"
// @Param request body CompleteStepRequest false "Metadata opcional"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/onboarding/steps/{stepId}/complete [put]
func (h *Handler) CompleteStep(c *gin.Context) {
	stepID := c.Param("stepId")
	if stepID == "" {
		utils.SendValidationError(c, "Step ID is required")
		return
	}

	if !ValidateStepID(stepID) {
		utils.SendError(c, http.StatusBadRequest, "Invalid step ID", nil)
		return
	}

	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		utils.SendUnauthorized(c, "Company ID not found in token")
		return
	}

	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req CompleteStepRequest
	// Metadata e opcional, entao ignora erro de binding
	_ = c.ShouldBindJSON(&req)

	err = h.service.CompleteOnboardingStep(companyID, stepID, req.Metadata)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Step concluido com sucesso", nil)
}

// GetTrialInfo retorna informacoes do trial
// @Summary Obter informacoes do trial
// @Description Retorna informacoes sobre o periodo de trial da empresa
// @Tags onboarding
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=TrialInfoResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/onboarding/trial-info [get]
func (h *Handler) GetTrialInfo(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		utils.SendUnauthorized(c, "Company ID not found in token")
		return
	}

	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	trialInfo, err := h.service.CheckTrialStatus(companyID)
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Trial info not found", nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Informacoes do trial", trialInfo)
}

// Activate ativa a subscription apos o trial
// @Summary Ativar assinatura
// @Description Ativa a assinatura apos o periodo de trial
// @Tags onboarding
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body ActivationRequest true "Dados de ativacao"
// @Success 200 {object} utils.SuccessResponse{data=ActivationResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/onboarding/activate [post]
func (h *Handler) Activate(c *gin.Context) {
	var req ActivationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Verificar se o usuario tem permissao para ativar esta empresa
	userCompanyIDStr := middleware.GetCompanyID(c)
	if userCompanyIDStr != req.CompanyID {
		utils.SendForbidden(c, "You can only activate your own company")
		return
	}

	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	result, err := h.service.ActivateAfterTrial(companyID, req.PaymentMethod, req.BillingInfo)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Assinatura ativada com sucesso", result)
}

// ===============================================
// ROTAS SUPERADMIN
// ===============================================

// GetPendingTrials retorna trials pendentes
// @Summary Listar trials pendentes
// @Description Retorna empresas com trial expirando ou expirado
// @Tags superadmin-onboarding
// @Security BearerAuth
// @Produce json
// @Param include_expired query bool false "Incluir trials expirados"
// @Success 200 {object} utils.SuccessResponse{data=[]PendingTrialResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/onboarding/pending-trials [get]
func (h *Handler) GetPendingTrials(c *gin.Context) {
	includeExpired := c.Query("include_expired") == "true"

	trials, err := h.service.GetPendingTrials(includeExpired)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Trials pendentes", trials)
}

// ExtendTrial estende o trial de uma empresa
// @Summary Estender trial
// @Description Estende o periodo de trial de uma empresa
// @Tags superadmin-onboarding
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param companyId path string true "ID da empresa"
// @Param request body ExtendTrialRequest true "Dados da extensao"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/onboarding/extend-trial/{companyId} [post]
func (h *Handler) ExtendTrial(c *gin.Context) {
	companyIDStr := c.Param("companyId")
	if companyIDStr == "" {
		utils.SendValidationError(c, "Company ID is required")
		return
	}

	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req ExtendTrialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Obter ID do superadmin
	superAdminIDStr := middleware.GetUserID(c)
	superAdminID, err := primitive.ObjectIDFromHex(superAdminIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid superadmin ID", nil)
		return
	}

	err = h.service.ExtendTrial(companyID, superAdminID, req.Days, req.Reason)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Trial estendido com sucesso", nil)
}

// DeactivateExpiredTrials desativa trials expirados (job manual ou cron)
// @Summary Desativar trials expirados
// @Description Desativa todas as empresas com trial expirado
// @Tags superadmin-onboarding
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/onboarding/deactivate-expired [post]
func (h *Handler) DeactivateExpiredTrials(c *gin.Context) {
	count, err := h.service.DeactivateExpiredTrials()
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Trials expirados desativados", gin.H{
		"deactivated_count": count,
	})
}

// SendTrialExpiringEmails envia emails para trials expirando
// @Summary Enviar emails de trial expirando
// @Description Envia emails para empresas com trial prestes a expirar
// @Tags superadmin-onboarding
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/onboarding/send-expiring-emails [post]
func (h *Handler) SendTrialExpiringEmails(c *gin.Context) {
	count, err := h.service.SendTrialExpiringEmails()
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Emails enviados", gin.H{
		"emails_sent": count,
	})
}

// GetOnboardingStats retorna estatisticas de onboarding
// @Summary Estatisticas de onboarding
// @Description Retorna estatisticas gerais de onboarding
// @Tags superadmin-onboarding
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/onboarding/stats [get]
func (h *Handler) GetOnboardingStats(c *gin.Context) {
	// TODO: Implementar estatisticas detalhadas
	// Por enquanto, retornar dados basicos

	pendingTrials, _ := h.service.GetPendingTrials(true)

	expiringSoon := 0
	expired := 0
	for _, trial := range pendingTrials {
		if trial.DaysRemaining <= 0 {
			expired++
		} else {
			expiringSoon++
		}
	}

	stats := gin.H{
		"pending_trials_count": len(pendingTrials),
		"expiring_soon_count":  expiringSoon,
		"expired_count":        expired,
	}

	utils.SendSuccess(c, http.StatusOK, "Estatisticas de onboarding", stats)
}
