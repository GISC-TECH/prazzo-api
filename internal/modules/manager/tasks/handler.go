package tasks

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

// GetTasks godoc
// @Summary Lista tarefas
// @Description Retorna lista de tarefas com filtros
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Status filter"
// @Param unit_id query string false "Unit ID"
// @Param priority query string false "Priority"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks [get]
func (h *Handler) GetTasks(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query TaskListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	tasks, total, err := h.service.GetTasks(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, tasks, query.Page, query.Limit, total)
}

// GetTaskDetail godoc
// @Summary Detalhes de uma tarefa
// @Description Retorna os detalhes completos de uma tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=TaskDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id} [get]
func (h *Handler) GetTaskDetail(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	task, err := h.service.GetTaskDetail(c.Request.Context(), companyID, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Task details retrieved successfully", task)
}

// CreateTask godoc
// @Summary Criar nova tarefa
// @Description Cria uma nova tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateTaskRequest true "Task data"
// @Success 201 {object} utils.SuccessResponse{data=TaskResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks [post]
func (h *Handler) CreateTask(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), companyID, userID, req)
	if err != nil {
		if err.Error() == "unit not found" || err.Error() == "assigned user not found" {
			utils.SendNotFound(c, err.Error())
			return
		}
		if err.Error() == "unit does not belong to your company" || err.Error() == "assigned user does not belong to your company" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Task created successfully", task)
}

// UpdateTask godoc
// @Summary Editar tarefa
// @Description Atualiza uma tarefa existente
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param body body UpdateTaskRequest true "Task data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id} [put]
func (h *Handler) UpdateTask(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateTask(c.Request.Context(), companyID, taskID, req); err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Task updated successfully", nil)
}

// DeleteTask godoc
// @Summary Deletar tarefa
// @Description Deleta uma tarefa (soft delete)
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id} [delete]
func (h *Handler) DeleteTask(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	if err := h.service.DeleteTask(c.Request.Context(), companyID, taskID); err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Task deleted successfully", nil)
}

// GetTaskTimeline godoc
// @Summary Timeline de execuções
// @Description Retorna timeline de execuções de uma tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=[]TimelineResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id}/timeline [get]
func (h *Handler) GetTaskTimeline(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	timeline, err := h.service.GetTaskTimeline(c.Request.Context(), companyID, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Timeline retrieved successfully", timeline)
}

// GetTaskPhotos godoc
// @Summary Galeria de fotos
// @Description Retorna galeria de fotos de uma tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=[]TaskPhotoResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id}/photos [get]
func (h *Handler) GetTaskPhotos(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	photos, err := h.service.GetTaskPhotos(c.Request.Context(), companyID, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Photos retrieved successfully", photos)
}

// SendReminder godoc
// @Summary Enviar lembrete
// @Description Envia lembrete para colaborador sobre a tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Param body body SendReminderRequest true "Reminder data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id}/reminder [post]
func (h *Handler) SendReminder(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	var req SendReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.SendReminder(c.Request.Context(), companyID, taskID, req); err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		if err.Error() == "task has no assigned user" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Reminder sent successfully", nil)
}

// ReviewExtension godoc
// @Summary Aprovar/rejeitar prorrogação
// @Description Aprova ou rejeita solicitação de prorrogação
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Execution ID"
// @Param body body ReviewExtensionRequest true "Review data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/:id/extension [put]
func (h *Handler) ReviewExtension(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	executionIDStr := c.Param("id")
	executionID, err := primitive.ObjectIDFromHex(executionIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid execution ID", nil)
		return
	}

	var req ReviewExtensionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ReviewExtension(c.Request.Context(), companyID, userID, executionID, req); err != nil {
		if err.Error() == "execution not found" || err.Error() == "task not found" {
			utils.SendNotFound(c, err.Error())
			return
		}
		if err.Error() == "no pending extension request" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Extension reviewed successfully", nil)
}

// GetExtensions godoc
// @Summary Listar solicitações de prorrogação
// @Description Retorna solicitações de prorrogação de uma tarefa
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse{data=[]ExtensionRequestResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id}/extensions [get]
func (h *Handler) GetExtensions(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	extensions, err := h.service.GetExtensions(c.Request.Context(), companyID, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Extensions retrieved successfully", extensions)
}

// ExportTask godoc
// @Summary Exportar dados da tarefa
// @Description Exporta dados da tarefa (mock por enquanto)
// @Tags Manager Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/tasks/{id}/export [get]
func (h *Handler) ExportTask(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	taskIDStr := c.Param("id")
	taskID, err := primitive.ObjectIDFromHex(taskIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid task ID", nil)
		return
	}

	// Buscar tarefa para verificar acesso
	task, err := h.service.GetTaskDetail(c.Request.Context(), companyID, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			utils.SendNotFound(c, "Task")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	// Mock de export - retorna URL para download
	exportURL := "/exports/task_" + taskIDStr + "_export.pdf"

	utils.SendSuccess(c, http.StatusOK, "Export generated successfully", gin.H{
		"export_url": exportURL,
		"task_id":    task.ID,
	})
}
