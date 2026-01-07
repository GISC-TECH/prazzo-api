package users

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

// GetUsers godoc
// @Summary Listar usuarios
// @Description Lista todos os usuarios com filtros
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param role query string false "Role filter"
// @Param company_id query string false "Company ID filter"
// @Param status query string false "Status filter"
// @Param search query string false "Search by name or email"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users [get]
func (h *Handler) GetUsers(c *gin.Context) {
	var query UserListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	users, total, err := h.service.GetUsers(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, users, query.Page, query.Limit, total)
}

// GetUserDetail godoc
// @Summary Detalhes de um usuario
// @Description Retorna detalhes completos de um usuario
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} utils.SuccessResponse{data=UserDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users/{id} [get]
func (h *Handler) GetUserDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	user, err := h.service.GetUserDetail(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User details retrieved successfully", user)
}

// CreateUser godoc
// @Summary Criar usuario
// @Description Cria um novo usuario
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateUserRequest true "User data"
// @Success 201 {object} utils.SuccessResponse{data=UserResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	user, err := h.service.CreateUser(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "email already registered" || err.Error() == "company not found" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "User created successfully", user)
}

// UpdateUser godoc
// @Summary Editar usuario
// @Description Atualiza um usuario existente
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param body body UpdateUserRequest true "User data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateUser(c.Request.Context(), id, req); err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User updated successfully", nil)
}

// DeleteUser godoc
// @Summary Deletar usuario
// @Description Deleta um usuario (soft delete)
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	if err := h.service.DeleteUser(c.Request.Context(), id); err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User deleted successfully", nil)
}

// UpdatePermissions godoc
// @Summary Atualizar permissoes
// @Description Atualiza permissoes e role de um usuario
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param body body UpdatePermissionsRequest true "Permissions data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users/{id}/permissions [put]
func (h *Handler) UpdatePermissions(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req UpdatePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdatePermissions(c.Request.Context(), id, req); err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User permissions updated successfully", nil)
}

// ResetPassword godoc
// @Summary Resetar senha do usuario
// @Description Reseta a senha de um usuario
// @Tags Admin Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param body body ResetPasswordRequest true "New password data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/users/{id}/reset-password [post]
func (h *Handler) ResetPassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.ResetPassword(c.Request.Context(), id, req.NewPassword); err != nil {
		if err.Error() == "user not found" {
			utils.SendNotFound(c, "User")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Password reset successfully", nil)
}
