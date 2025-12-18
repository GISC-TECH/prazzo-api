package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SuccessResponse representa uma resposta de sucesso padronizada
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse representa uma resposta de erro padronizada
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   string      `json:"error"`
	Details interface{} `json:"details,omitempty"`
}

// PaginationResponse representa uma resposta paginada
type PaginationResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination struct {
		Page       int   `json:"page"`
		Limit      int   `json:"limit"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"total_pages"`
	} `json:"pagination"`
}

// SendSuccess envia uma resposta de sucesso
func SendSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SendError envia uma resposta de erro
func SendError(c *gin.Context, statusCode int, errorMsg string, details interface{}) {
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Error:   errorMsg,
		Details: details,
	})
}

// SendValidationError envia um erro de validação
func SendValidationError(c *gin.Context, details interface{}) {
	SendError(c, http.StatusBadRequest, "Validation error", details)
}

// SendUnauthorized envia um erro de não autorizado
func SendUnauthorized(c *gin.Context, message string) {
	SendError(c, http.StatusUnauthorized, message, nil)
}

// SendForbidden envia um erro de proibido
func SendForbidden(c *gin.Context, message string) {
	SendError(c, http.StatusForbidden, message, nil)
}

// SendNotFound envia um erro de não encontrado
func SendNotFound(c *gin.Context, resource string) {
	SendError(c, http.StatusNotFound, resource+" not found", nil)
}

// SendInternalError envia um erro interno do servidor
func SendInternalError(c *gin.Context, err error) {
	SendError(c, http.StatusInternalServerError, "Internal server error", err.Error())
}

// SendPaginated envia uma resposta paginada
func SendPaginated(c *gin.Context, data interface{}, page, perPage int, total int64) {
	// Prevent division by zero
	if perPage <= 0 {
		perPage = 20
	}
	if page <= 0 {
		page = 1
	}

	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

	response := PaginationResponse{
		Success: true,
		Data:    data,
	}
	response.Pagination.Page = page
	response.Pagination.Limit = perPage
	response.Pagination.Total = total
	response.Pagination.TotalPages = totalPages

	c.JSON(http.StatusOK, response)
}
