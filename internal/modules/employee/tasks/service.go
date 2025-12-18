package tasks

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"prazzo-api/internal/core/domain"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetTasks retorna a lista de tarefas do colaborador
func (s *Service) GetTasks(ctx context.Context, userID primitive.ObjectID, query TaskListQuery) ([]TaskResponse, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Defaults de paginação
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	// Buscar tarefas
	tasks, total, err := s.repo.GetTasksByUser(ctx, userID, query.Status, query.Page, query.Limit)
	if err != nil {
		return nil, 0, err
	}

	// Converter para response - usar make para garantir array vazio ao invés de nil
	responses := make([]TaskResponse, 0)
	for _, task := range tasks {
		taskResp := TaskResponse{
			ID:             task.ID,
			Title:          task.Title,
			Description:    task.Description,
			OccurrenceType: task.OccurrenceType,
			DueDate:        task.DueDate,
			DueTime:        task.DueTime,
			DaysInterval:   task.DaysInterval,
			Priority:       task.Priority,
			Category:       task.Category,
			RequirePhoto:   task.RequirePhoto,
			RequireNote:    task.RequireNote,
			IsRecurring:    task.IsRecurring,
			Status:         task.Status,
			AssignedToID:   task.AssignedToID,
			CreatedAt:      task.CreatedAt,
			IsOverdue:      task.IsOverdue(),
		}

		// Buscar status de execução
		execution, _ := s.repo.GetTaskExecution(ctx, task.ID)
		if execution != nil {
			taskResp.ExecutionStatus = execution.Status
			taskResp.CompletedAt = execution.CompletedAt
		} else {
			taskResp.ExecutionStatus = "pending"
		}

		responses = append(responses, taskResp)
	}

	return responses, total, nil
}

// GetTaskDetail retorna os detalhes completos de uma tarefa
func (s *Service) GetTaskDetail(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) (*TaskDetailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Verificar permissão (tarefa atribuída ao usuário ou não atribuída)
	if task.AssignedToID != nil && *task.AssignedToID != userID {
		return nil, errors.New("access denied")
	}

	// Montar resposta básica
	response := &TaskDetailResponse{
		TaskResponse: TaskResponse{
			ID:             task.ID,
			Title:          task.Title,
			Description:    task.Description,
			OccurrenceType: task.OccurrenceType,
			DueDate:        task.DueDate,
			DueTime:        task.DueTime,
			DaysInterval:   task.DaysInterval,
			Priority:       task.Priority,
			Category:       task.Category,
			RequirePhoto:   task.RequirePhoto,
			RequireNote:    task.RequireNote,
			IsRecurring:    task.IsRecurring,
			Status:         task.Status,
			AssignedToID:   task.AssignedToID,
			CreatedAt:      task.CreatedAt,
			IsOverdue:      task.IsOverdue(),
		},
	}

	// Buscar execução
	execution, _ := s.repo.GetTaskExecution(ctx, task.ID)
	if execution != nil {
		// Buscar fotos
		photos, _ := s.repo.GetTaskPhotos(ctx, execution.ID)
		var photoResponses []TaskPhotoResponse
		for _, photo := range photos {
			photoResponses = append(photoResponses, TaskPhotoResponse{
				ID:        photo.ID,
				URL:       photo.URL,
				FileName:  photo.FileName,
				FileSize:  photo.FileSize,
				CreatedAt: photo.CreatedAt,
			})
		}

		response.Execution = &TaskExecutionResponse{
			ID:                 execution.ID,
			Status:             execution.Status,
			CompletedAt:        execution.CompletedAt,
			Note:               execution.Note,
			ExtensionRequested: execution.ExtensionRequested,
			ExtensionReason:    execution.ExtensionReason,
			ExtensionNewDate:   execution.ExtensionNewDate,
			ExtensionStatus:    execution.ExtensionStatus,
			PhotoCount:         len(photoResponses),
			Photos:             photoResponses,
		}
		response.ExecutionStatus = execution.Status
		response.CompletedAt = execution.CompletedAt
	} else {
		response.ExecutionStatus = "pending"
	}

	return response, nil
}

// CompleteTask marca uma tarefa como concluída
func (s *Service) CompleteTask(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID, req CompleteTaskRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return err
	}

	// Verificar permissão
	if task.AssignedToID != nil && *task.AssignedToID != userID {
		return errors.New("access denied")
	}

	// Verificar se já tem execução
	execution, _ := s.repo.GetTaskExecution(ctx, task.ID)
	if execution != nil && execution.IsCompleted() {
		return errors.New("task already completed")
	}

	// Validar requisitos
	if task.RequireNote && req.Note == "" {
		return errors.New("note is required for this task")
	}

	// Determinar status (completed ou late)
	status := "completed"
	if task.IsOverdue() {
		status = "late"
	}

	now := time.Now()

	if execution != nil {
		// Atualizar execução existente
		update := bson.M{
			"status":         status,
			"completed_at":   now,
			"note":           req.Note,
			"completed_by_id": userID,
		}
		err = s.repo.UpdateTaskExecution(ctx, execution.ID, update)
	} else {
		// Criar nova execução
		execution = &domain.TaskExecution{
			TaskID:        task.ID,
			Status:        status,
			CompletedAt:   &now,
			Note:          req.Note,
			CompletedByID: &userID,
		}
		err = s.repo.CreateTaskExecution(ctx, execution)
	}

	return err
}

// UploadPhoto faz upload de uma foto para a tarefa
func (s *Service) UploadPhoto(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID, req UploadPhotoRequest) (*TaskPhotoResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Verificar permissão
	if task.AssignedToID != nil && *task.AssignedToID != userID {
		return nil, errors.New("access denied")
	}

	// Buscar ou criar execução
	execution, err := s.repo.GetTaskExecution(ctx, task.ID)
	if err != nil {
		return nil, err
	}

	if execution == nil {
		// Criar execução pendente
		execution = &domain.TaskExecution{
			TaskID:        task.ID,
			Status:        "pending",
			CompletedByID: &userID,
		}
		if err := s.repo.CreateTaskExecution(ctx, execution); err != nil {
			return nil, err
		}
	}

	// Decodificar base64
	photoData, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		return nil, errors.New("invalid base64 data")
	}

	// Criar diretório de uploads se não existir
	uploadDir := "uploads/task_photos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}

	// Gerar nome único para o arquivo
	ext := filepath.Ext(req.FileName)
	if ext == "" {
		ext = ".jpg"
	}
	fileName := fmt.Sprintf("%s_%d%s", execution.ID.Hex(), time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, fileName)

	// Salvar arquivo
	if err := ioutil.WriteFile(filePath, photoData, 0644); err != nil {
		return nil, err
	}

	// Criar registro no banco
	photo := &domain.TaskPhoto{
		URL:          fmt.Sprintf("/uploads/task_photos/%s", fileName),
		FileName:     req.FileName,
		FileSize:     int64(len(photoData)),
		MimeType:     getMimeTypeFromExt(ext),
		ExecutionID:  execution.ID,
		UploadedByID: userID,
	}

	if err := s.repo.CreateTaskPhoto(ctx, photo); err != nil {
		// Tentar deletar arquivo se falhar o registro
		os.Remove(filePath)
		return nil, err
	}

	return &TaskPhotoResponse{
		ID:        photo.ID,
		URL:       photo.URL,
		FileName:  photo.FileName,
		FileSize:  photo.FileSize,
		CreatedAt: photo.CreatedAt,
	}, nil
}

// ExtendTask solicita prorrogação de prazo
func (s *Service) ExtendTask(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID, req ExtendTaskRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return err
	}

	// Verificar permissão
	if task.AssignedToID != nil && *task.AssignedToID != userID {
		return errors.New("access denied")
	}

	// Validar nova data
	if req.NewDate.Before(time.Now()) {
		return errors.New("new date must be in the future")
	}

	// Buscar ou criar execução
	execution, _ := s.repo.GetTaskExecution(ctx, task.ID)
	if execution == nil {
		execution = &domain.TaskExecution{
			TaskID:        task.ID,
			Status:        "pending",
			CompletedByID: &userID,
		}
		if err := s.repo.CreateTaskExecution(ctx, execution); err != nil {
			return err
		}
	}

	// Verificar se já tem solicitação pendente
	if execution.HasExtensionRequest() {
		return errors.New("there is already a pending extension request")
	}

	// Atualizar com solicitação de extensão
	update := bson.M{
		"extension_requested": true,
		"extension_reason":    req.Reason,
		"extension_new_date":  req.NewDate,
		"extension_status":    "pending",
	}

	return s.repo.UpdateTaskExecution(ctx, execution.ID, update)
}

// GetTaskPhotos retorna as fotos de uma tarefa
func (s *Service) GetTaskPhotos(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) ([]TaskPhotoResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Verificar permissão
	if task.AssignedToID != nil && *task.AssignedToID != userID {
		return nil, errors.New("access denied")
	}

	// Buscar execução
	execution, err := s.repo.GetTaskExecution(ctx, task.ID)
	if err != nil || execution == nil {
		return []TaskPhotoResponse{}, nil
	}

	// Buscar fotos
	photos, err := s.repo.GetTaskPhotos(ctx, execution.ID)
	if err != nil {
		return nil, err
	}

	// Usar make para garantir array vazio ao invés de nil
	responses := make([]TaskPhotoResponse, 0)
	for _, photo := range photos {
		responses = append(responses, TaskPhotoResponse{
			ID:        photo.ID,
			URL:       photo.URL,
			FileName:  photo.FileName,
			FileSize:  photo.FileSize,
			CreatedAt: photo.CreatedAt,
		})
	}

	return responses, nil
}

// GetTaskHistory retorna o histórico de tarefas concluídas
func (s *Service) GetTaskHistory(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]TaskHistoryResponse, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Defaults de paginação
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	// Buscar execuções concluídas
	executions, total, err := s.repo.GetCompletedTasksByUser(ctx, userID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Buscar tarefas relacionadas
	var taskIDs []primitive.ObjectID
	for _, exec := range executions {
		taskIDs = append(taskIDs, exec.TaskID)
	}

	tasksMap := make(map[primitive.ObjectID]*domain.Task)
	if len(taskIDs) > 0 {
		tasksMap, err = s.repo.GetTasksByIDs(ctx, taskIDs)
		if err != nil {
			return nil, 0, err
		}
	}

	// Montar respostas - usar make para garantir array vazio ao invés de nil
	responses := make([]TaskHistoryResponse, 0)
	for _, exec := range executions {
		task := tasksMap[exec.TaskID]
		if task == nil {
			continue
		}

		// Contar fotos
		photoCount, _ := s.repo.CountTaskPhotosByExecution(ctx, exec.ID)

		responses = append(responses, TaskHistoryResponse{
			ID:          task.ID,
			Title:       task.Title,
			Priority:    task.Priority,
			CompletedAt: *exec.CompletedAt,
			Status:      exec.Status,
			PhotoCount:  int(photoCount),
		})
	}

	return responses, total, nil
}

// getMimeTypeFromExt retorna o mime type baseado na extensão
func getMimeTypeFromExt(ext string) string {
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}
