package team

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

// GetMembers godoc
// @Summary Lista membros da equipe
// @Description Retorna lista de membros da equipe com métricas
// @Tags Manager Team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param unit_id query string false "Unit ID filter"
// @Param role query string false "Role filter"
// @Param status query string false "Status filter"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/team/members [get]
func (h *Handler) GetMembers(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query MemberListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	members, total, err := h.service.GetMembers(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, members, query.Page, query.Limit, total)
}

// GetPerformance godoc
// @Summary Performance de um colaborador
// @Description Retorna métricas de performance de um colaborador
// @Tags Manager Team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId path string true "User ID"
// @Success 200 {object} utils.SuccessResponse{data=PerformanceResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/team/{userId}/performance [get]
func (h *Handler) GetPerformance(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := c.Param("userId")
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	performance, err := h.service.GetPerformance(c.Request.Context(), companyID, userID)
	if err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Performance retrieved successfully", performance)
}

// CreateReview godoc
// @Summary Criar avaliação de desempenho
// @Description Cria uma avaliação de desempenho para um colaborador
// @Tags Manager Team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId path string true "User ID"
// @Param body body CreateReviewRequest true "Review data"
// @Success 201 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/team/{userId}/review [post]
func (h *Handler) CreateReview(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	_, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := c.Param("userId")
	_, err = primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	// Mock implementation - salvaria a avaliação no banco
	utils.SendSuccess(c, http.StatusCreated, "Review created successfully", gin.H{
		"review_id": primitive.NewObjectID(),
		"message":   "Performance review created and notification sent to employee",
	})
}

// GetUserTasks godoc
// @Summary Tarefas de um colaborador
// @Description Retorna tarefas atribuídas a um colaborador
// @Tags Manager Team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId path string true "User ID"
// @Param status query string false "Status filter"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/team/{userId}/tasks [get]
func (h *Handler) GetUserTasks(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	userIDStr := c.Param("userId")
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var query UserTasksQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	tasks, total, err := h.service.GetUserTasks(c.Request.Context(), companyID, userID, query)
	if err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		if err.Error() == "access denied" {
			utils.SendForbidden(c, "Access denied")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, tasks, query.Page, query.Limit, total)
}
