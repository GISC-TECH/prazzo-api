package webhooks

import (
	"net/http"

	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handler handles HTTP requests for webhooks and API keys
type Handler struct {
	service *Service
}

// NewHandler creates a new webhooks handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Webhook handlers

// CreateWebhook godoc
// @Summary Criar webhook
// @Description Cria um novo webhook para receber notificacoes de eventos
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateWebhookRequest true "Dados do webhook"
// @Success 201 {object} utils.SuccessResponse{data=WebhookWithSecretResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks [post]
func (h *Handler) CreateWebhook(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	webhook, err := h.service.CreateWebhook(c.Request.Context(), companyID, req)
	if err != nil {
		if err.Error()[:7] == "invalid" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Webhook criado com sucesso. Guarde o secret, ele nao sera exibido novamente.", webhook)
}

// GetWebhooks godoc
// @Summary Listar webhooks
// @Description Lista todos os webhooks da empresa
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param is_active query bool false "Filtrar por status ativo"
// @Param page query int false "Numero da pagina"
// @Param limit query int false "Itens por pagina"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks [get]
func (h *Handler) GetWebhooks(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query WebhookListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	webhooks, total, err := h.service.GetWebhooks(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, webhooks, query.Page, query.Limit, total)
}

// GetWebhook godoc
// @Summary Obter webhook
// @Description Obtem detalhes de um webhook especifico
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Success 200 {object} utils.SuccessResponse{data=WebhookResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id} [get]
func (h *Handler) GetWebhook(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	webhook, err := h.service.GetWebhook(c.Request.Context(), webhookID, companyID)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Webhook encontrado", webhook)
}

// UpdateWebhook godoc
// @Summary Atualizar webhook
// @Description Atualiza as configuracoes de um webhook
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Param request body UpdateWebhookRequest true "Dados para atualizar"
// @Success 200 {object} utils.SuccessResponse{data=WebhookResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id} [put]
func (h *Handler) UpdateWebhook(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	var req UpdateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	webhook, err := h.service.UpdateWebhook(c.Request.Context(), webhookID, companyID, req)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		if err.Error()[:7] == "invalid" || err.Error() == "no fields to update" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Webhook atualizado com sucesso", webhook)
}

// DeleteWebhook godoc
// @Summary Excluir webhook
// @Description Remove um webhook
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id} [delete]
func (h *Handler) DeleteWebhook(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	err = h.service.DeleteWebhook(c.Request.Context(), webhookID, companyID)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Webhook excluido com sucesso", nil)
}

// TestWebhook godoc
// @Summary Testar webhook
// @Description Envia um evento de teste para o webhook
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Param request body TestWebhookRequest true "Dados do teste"
// @Success 200 {object} utils.SuccessResponse{data=TestWebhookResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id}/test [post]
func (h *Handler) TestWebhook(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	var req TestWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	result, err := h.service.TestWebhook(c.Request.Context(), webhookID, companyID, req)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	message := "Teste enviado com sucesso"
	if !result.Success {
		message = "Teste enviado, mas o webhook retornou erro"
	}

	utils.SendSuccess(c, http.StatusOK, message, result)
}

// GetWebhookLogs godoc
// @Summary Listar logs do webhook
// @Description Lista o historico de entregas de um webhook
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Param event query string false "Filtrar por evento"
// @Param success query bool false "Filtrar por sucesso"
// @Param page query int false "Numero da pagina"
// @Param limit query int false "Itens por pagina"
// @Success 200 {object} utils.PaginationResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id}/logs [get]
func (h *Handler) GetWebhookLogs(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	var query WebhookLogListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	logs, total, err := h.service.GetWebhookLogs(c.Request.Context(), webhookID, companyID, query)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, logs, query.Page, query.Limit, total)
}

// RegenerateWebhookSecret godoc
// @Summary Regenerar secret do webhook
// @Description Gera um novo secret para o webhook
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID do webhook"
// @Success 200 {object} utils.SuccessResponse{data=map[string]string}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/webhooks/{id}/regenerate-secret [post]
func (h *Handler) RegenerateWebhookSecret(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	webhookID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid webhook ID", nil)
		return
	}

	secret, err := h.service.RegenerateSecret(c.Request.Context(), webhookID, companyID)
	if err != nil {
		if err.Error() == "webhook not found" {
			utils.SendNotFound(c, "Webhook")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Secret regenerado com sucesso. Guarde o novo secret, ele nao sera exibido novamente.", map[string]string{
		"secret": secret,
	})
}

// GetAvailableEvents godoc
// @Summary Listar eventos disponiveis
// @Description Lista todos os eventos disponiveis para webhooks
// @Tags Gestor Webhooks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=AvailableEventsResponse}
// @Router /api/v1/gestor/webhooks/events [get]
func (h *Handler) GetAvailableEvents(c *gin.Context) {
	events := h.service.GetAvailableEvents()
	utils.SendSuccess(c, http.StatusOK, "Eventos disponiveis", AvailableEventsResponse{Events: events})
}

// API Key handlers

// CreateAPIKey godoc
// @Summary Criar API Key
// @Description Cria uma nova API Key para acesso programatico
// @Tags Gestor API Keys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateAPIKeyRequest true "Dados da API Key"
// @Success 201 {object} utils.SuccessResponse{data=APIKeyWithKeyResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/api-keys [post]
func (h *Handler) CreateAPIKey(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	apiKey, err := h.service.CreateAPIKey(c.Request.Context(), companyID, req)
	if err != nil {
		if err.Error()[:7] == "invalid" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "API Key criada com sucesso. Guarde a chave, ela nao sera exibida novamente.", apiKey)
}

// GetAPIKeys godoc
// @Summary Listar API Keys
// @Description Lista todas as API Keys da empresa
// @Tags Gestor API Keys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param is_active query bool false "Filtrar por status ativo"
// @Param page query int false "Numero da pagina"
// @Param limit query int false "Itens por pagina"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/api-keys [get]
func (h *Handler) GetAPIKeys(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query APIKeyListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	apiKeys, total, err := h.service.GetAPIKeys(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, apiKeys, query.Page, query.Limit, total)
}

// GetAPIKey godoc
// @Summary Obter API Key
// @Description Obtem detalhes de uma API Key especifica
// @Tags Gestor API Keys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da API Key"
// @Success 200 {object} utils.SuccessResponse{data=APIKeyResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/api-keys/{id} [get]
func (h *Handler) GetAPIKey(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	apiKeyID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid API Key ID", nil)
		return
	}

	apiKey, err := h.service.GetAPIKey(c.Request.Context(), apiKeyID, companyID)
	if err != nil {
		if err.Error() == "API key not found" {
			utils.SendNotFound(c, "API Key")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "API Key encontrada", apiKey)
}

// RevokeAPIKey godoc
// @Summary Revogar API Key
// @Description Revoga uma API Key, impedindo seu uso futuro
// @Tags Gestor API Keys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da API Key"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/gestor/api-keys/{id} [delete]
func (h *Handler) RevokeAPIKey(c *gin.Context) {
	companyID, err := h.getCompanyID(c)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	apiKeyID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid API Key ID", nil)
		return
	}

	err = h.service.RevokeAPIKey(c.Request.Context(), apiKeyID, companyID)
	if err != nil {
		if err.Error() == "API key not found" {
			utils.SendNotFound(c, "API Key")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "API Key revogada com sucesso", nil)
}

// GetAvailablePermissions godoc
// @Summary Listar permissoes disponiveis
// @Description Lista todas as permissoes disponiveis para API Keys
// @Tags Gestor API Keys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=AvailablePermissionsResponse}
// @Router /api/v1/gestor/api-keys/permissions [get]
func (h *Handler) GetAvailablePermissions(c *gin.Context) {
	permissions := h.service.GetAvailablePermissions()
	utils.SendSuccess(c, http.StatusOK, "Permissoes disponiveis", AvailablePermissionsResponse{Permissions: permissions})
}

// Helper functions

func (h *Handler) getCompanyID(c *gin.Context) (primitive.ObjectID, error) {
	companyIDStr := middleware.GetCompanyID(c)
	return primitive.ObjectIDFromHex(companyIDStr)
}
