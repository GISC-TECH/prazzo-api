package tasks

import (
	"net/http"
	"prazzo-api/internal/shared/middleware"
	"prazzo-api/internal/shared/utils"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetTasks godoc
// @Summary Lista tarefas do colaborador
// @Description Retorna lista de tarefas pendentes ou atrasadas do colaborador autenticado
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Status filter: pending, overdue, all"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks [get]
func (h *Handler) GetTasks(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse query params
	var query TaskListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Status = "all"
		query.Page = 1
		query.Limit = 20
	}

	tasks, total, err := h.service.GetTasks(c.Request.Context(), userID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, tasks, query.Page, query.Limit, total)
}

// GetTaskDetail godoc
// @Summary Detalhes de uma tarefa
// @Description Retorna os detalhes completos de uma tarefa específica
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=TaskDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks/{id} [get]
func (h *Handler) GetTaskDetail(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse task ID
	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	task, err := h.service.GetTaskDetail(c.Request.Context(), taskID, userID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "You don't have permission to view this task")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Task details retrieved successfully", task)
}

// CompleteTask godoc
// @Summary Marcar tarefa como completa
// @Description Marca uma tarefa como concluída pelo colaborador
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param body body CompleteTaskRequest true "Completion data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks/{id}/complete [post]
func (h *Handler) CompleteTask(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse task ID
	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	// Parse request body
	var req CompleteTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.CompleteTask(c.Request.Context(), taskID, userID, req); err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "You don't have permission to complete this task")
			return
		}
		if err.Error() == "task already completed" {
			utils.SendError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		if err.Error() == "note is required for this task" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Task completed successfully", nil)
}

// UploadPhoto godoc
// @Summary Upload de foto de tarefa
// @Description Faz upload de uma foto em base64 como comprovação da tarefa
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param body body UploadPhotoRequest true "Photo data in base64"
// @Success 201 {object} utils.SuccessResponse{data=TaskPhotoResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks/{id}/photos [post]
func (h *Handler) UploadPhoto(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse task ID
	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	// Parse request body
	var req UploadPhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	photo, err := h.service.UploadPhoto(c.Request.Context(), taskID, userID, req)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "You don't have permission to upload photos to this task")
			return
		}
		if err.Error() == "invalid base64 data" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Photo uploaded successfully", photo)
}

// ExtendTask godoc
// @Summary Solicitar prorrogação de prazo
// @Description Colaborador solicita extensão de prazo para uma tarefa
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param body body ExtendTaskRequest true "Extension data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks/{id}/extend [post]
func (h *Handler) ExtendTask(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse task ID
	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	// Parse request body
	var req ExtendTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ExtendTask(c.Request.Context(), taskID, userID, req); err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "You don't have permission to extend this task")
			return
		}
		if err.Error() == "there is already a pending extension request" || err.Error() == "new date must be in the future" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Extension request submitted successfully", nil)
}

// GetTaskPhotos godoc
// @Summary Lista fotos de uma tarefa
// @Description Retorna todas as fotos enviadas para uma tarefa específica
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=[]TaskPhotoResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/tasks/{id}/photos [get]
func (h *Handler) GetTaskPhotos(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse task ID
	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	photos, err := h.service.GetTaskPhotos(c.Request.Context(), taskID, userID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "You don't have permission to view photos of this task")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Photos retrieved successfully", photos)
}

// GetTaskHistory godoc
// @Summary Histórico de tarefas concluídas
// @Description Retorna o histórico de tarefas que o colaborador já concluiu
// @Tags Employee Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/employee/history [get]
func (h *Handler) GetTaskHistory(c *gin.Context) {
	// Obter ID do usuário do contexto
	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Parse pagination params
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	history, total, err := h.service.GetTaskHistory(c.Request.Context(), userID, page, limit)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, history, page, limit, total)
}
