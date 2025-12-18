package calendar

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

// GetTasksCalendar godoc
// @Summary Tarefas para o calendário
// @Description Retorna tarefas para exibição no calendário
// @Tags Manager Calendar
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param month query int false "Month (1-12)"
// @Param year query int false "Year (YYYY)"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param unit_id query string false "Unit ID filter"
// @Success 200 {object} utils.SuccessResponse{data=[]CalendarTaskResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/manager/calendar/tasks [get]
func (h *Handler) GetTasksCalendar(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	companyID, err := primitive.ObjectIDFromHex(companyIDStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var query CalendarQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// Continue with defaults
	}

	calendar, err := h.service.GetTasksCalendar(c.Request.Context(), companyID, query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Calendar retrieved successfully", calendar)
}
