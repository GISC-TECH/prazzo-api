package backup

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

// CreateBackup godoc
// @Summary Criar backup manual
// @Description Cria um backup do banco de dados
// @Tags Admin Backup
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateBackupRequest true "Backup configuration"
// @Success 200 {object} utils.SuccessResponse{data=CreateBackupResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/backup/create [post]
func (h *Handler) CreateBackup(c *gin.Context) {
	var req CreateBackupRequest
	// Ignore binding errors for empty body - use defaults
	c.ShouldBindJSON(&req)

	// Set defaults
	if req.Type == "" {
		req.Type = "manual"
	}

	backup, err := h.service.CreateBackup(c.Request.Context(), req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Backup created successfully", backup)
}

// GetBackups godoc
// @Summary Listar backups
// @Description Lista todos os backups disponiveis
// @Tags Admin Backup
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]BackupResponse}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/backup/list [get]
func (h *Handler) GetBackups(c *gin.Context) {
	backups, err := h.service.GetBackups(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Backups retrieved successfully", backups)
}

// RestoreBackup godoc
// @Summary Restaurar backup
// @Description Restaura o banco de dados a partir de um backup
// @Tags Admin Backup
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Backup ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/backup/restore/{id} [post]
func (h *Handler) RestoreBackup(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid backup ID", nil)
		return
	}

	if err := h.service.RestoreBackup(c.Request.Context(), id); err != nil {
		if err.Error() == "backup not found" {
			utils.SendNotFound(c, "Backup")
			return
		}
		if err.Error() == "backup is not completed" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Backup restored successfully", nil)
}

// DownloadBackup godoc
// @Summary Download de backup
// @Description Faz download de um arquivo de backup
// @Tags Admin Backup
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Backup ID"
// @Success 200 {object} utils.SuccessResponse{data=BackupDetailResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/admin/backup/download/{id} [get]
func (h *Handler) DownloadBackup(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid backup ID", nil)
		return
	}

	backup, err := h.service.DownloadBackup(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "backup not found" {
			utils.SendNotFound(c, "Backup")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Backup download ready", backup)
}
