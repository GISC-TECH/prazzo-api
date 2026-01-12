package notifications

import (
	"net/http"

	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handler handles HTTP requests for notifications
type Handler struct {
	service *Service
	hub     *Hub
}

// NewHandler creates a new notification handler
func NewHandler(service *Service, hub *Hub) *Handler {
	return &Handler{
		service: service,
		hub:     hub,
	}
}

// GetNotifications godoc
// @Summary Listar notificacoes do usuario
// @Description Retorna todas as notificacoes do usuario autenticado
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param unread_only query bool false "Apenas nao lidas"
// @Param type query string false "Tipo de notificacao"
// @Param page query int false "Numero da pagina"
// @Param limit query int false "Itens por pagina"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications [get]
func (h *Handler) GetNotifications(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var query NotificationListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	notifications, total, err := h.service.GetUserNotifications(c.Request.Context(), userID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, notifications, query.Page, query.Limit, total)
}

// GetUnreadCount godoc
// @Summary Contagem de notificacoes nao lidas
// @Description Retorna a quantidade de notificacoes nao lidas do usuario
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=UnreadCountResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/unread-count [get]
func (h *Handler) GetUnreadCount(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	count, err := h.service.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Unread count retrieved successfully", UnreadCountResponse{Count: count})
}

// MarkAsRead godoc
// @Summary Marcar notificacao como lida
// @Description Marca uma notificacao especifica como lida
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da notificacao"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/{id}/read [put]
func (h *Handler) MarkAsRead(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	notificationIDStr := c.Param("id")
	notificationID, err := primitive.ObjectIDFromHex(notificationIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid notification ID", nil)
		return
	}

	if err := h.service.MarkAsRead(c.Request.Context(), notificationID, userID); err != nil {
		if err.Error() == "notification not found" {
			utils.SendNotFound(c, "Notification")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Notification marked as read", nil)
}

// MarkAllAsRead godoc
// @Summary Marcar todas notificacoes como lidas
// @Description Marca todas as notificacoes do usuario como lidas
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/read-all [put]
func (h *Handler) MarkAllAsRead(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	count, err := h.service.MarkAllAsRead(c.Request.Context(), userID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "All notifications marked as read", gin.H{"count": count})
}

// DeleteNotification godoc
// @Summary Excluir notificacao
// @Description Exclui uma notificacao especifica
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da notificacao"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/{id} [delete]
func (h *Handler) DeleteNotification(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	notificationIDStr := c.Param("id")
	notificationID, err := primitive.ObjectIDFromHex(notificationIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid notification ID", nil)
		return
	}

	if err := h.service.DeleteNotification(c.Request.Context(), notificationID, userID); err != nil {
		if err.Error() == "notification not found" {
			utils.SendNotFound(c, "Notification")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Notification deleted successfully", nil)
}

// GetPreferences godoc
// @Summary Obter preferencias de notificacao
// @Description Retorna as preferencias de notificacao do usuario
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=NotificationPreferences}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/preferences [get]
func (h *Handler) GetPreferences(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	prefs, err := h.service.GetPreferences(c.Request.Context(), userID)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Preferences retrieved successfully", prefs)
}

// UpdatePreferences godoc
// @Summary Atualizar preferencias de notificacao
// @Description Atualiza as preferencias de notificacao do usuario
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdatePreferencesRequest true "Preferencias"
// @Success 200 {object} utils.SuccessResponse{data=NotificationPreferences}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/notifications/preferences [put]
func (h *Handler) UpdatePreferences(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	prefs, err := h.service.UpdatePreferences(c.Request.Context(), userID, req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Preferences updated successfully", prefs)
}

// Broadcast godoc
// @Summary Enviar notificacao em massa (Superadmin)
// @Description Envia uma notificacao para multiplos usuarios baseado em filtros
// @Tags Superadmin Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body BroadcastRequest true "Dados do broadcast"
// @Success 200 {object} utils.SuccessResponse{data=BroadcastResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/notifications/broadcast [post]
func (h *Handler) Broadcast(c *gin.Context) {
	var req BroadcastRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Validate that at least one target is specified
	if len(req.TargetRoles) == 0 && len(req.TargetCompanies) == 0 {
		utils.SendError(c, http.StatusBadRequest, "At least one target_roles or target_companies must be specified", nil)
		return
	}

	result, err := h.service.Broadcast(c.Request.Context(), req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Broadcast sent successfully", result)
}

// GetWebSocketStats godoc
// @Summary Estatisticas do WebSocket (Superadmin)
// @Description Retorna estatisticas das conexoes WebSocket ativas
// @Tags Superadmin Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/notifications/ws-stats [get]
func (h *Handler) GetWebSocketStats(c *gin.Context) {
	stats := gin.H{
		"connected_users": h.hub.GetConnectedUsers(),
	}

	utils.SendSuccess(c, http.StatusOK, "WebSocket stats retrieved successfully", stats)
}
