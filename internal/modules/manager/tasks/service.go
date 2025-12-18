package tasks

import (
	"context"
	"errors"
	"fmt"
	"prazzo-api/internal/core/domain"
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

// GetTasks lista tarefas com filtros
func (s *Service) GetTasks(ctx context.Context, companyID primitive.ObjectID, query TaskListQuery) ([]TaskResponse, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Defaults de paginação
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	// Construir filtros
	filters := bson.M{}

	if query.Status != "" && query.Status != "all" {
		if query.Status == "overdue" {
			filters["status"] = "active"
			filters["due_date"] = bson.M{"$lt": time.Now()}
		} else {
			filters["status"] = query.Status
		}
	}

	if query.UnitID != "" {
		unitID, err := primitive.ObjectIDFromHex(query.UnitID)
		if err == nil {
			filters["unit_id"] = unitID
		}
	}

	if query.Priority != "" {
		filters["priority"] = query.Priority
	}

	if query.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", query.StartDate)
		if err == nil {
			filters["created_at"] = bson.M{"$gte": startDate}
		}
	}

	if query.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", query.EndDate)
		if err == nil {
			if filters["created_at"] != nil {
				filters["created_at"].(bson.M)["$lte"] = endDate
			} else {
				filters["created_at"] = bson.M{"$lte": endDate}
			}
		}
	}

	// Buscar tarefas
	tasks, total, err := s.repo.GetTasks(ctx, companyID, filters, query.Page, query.Limit)
	if err != nil {
		return nil, 0, err
	}

	// Converter para response
	var responses []TaskResponse
	for _, task := range tasks {
		response := s.taskToResponse(task)

		// Buscar nome da unidade
		if unit, _ := s.repo.GetUnitByID(ctx, task.UnitID); unit != nil {
			response.UnitName = unit.Name
		}

		// Buscar nome do responsável
		if task.AssignedToID != nil {
			if user, _ := s.repo.GetUserByID(ctx, *task.AssignedToID); user != nil {
				response.AssignedToName = user.Name
			}
		}

		responses = append(responses, response)
	}

	return responses, total, nil
}

// GetTaskDetail retorna detalhes de uma tarefa
func (s *Service) GetTaskDetail(ctx context.Context, companyID, taskID primitive.ObjectID) (*TaskDetailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return nil, errors.New("access denied")
	}

	response := &TaskDetailResponse{
		TaskResponse: s.taskToResponse(task),
	}

	// Buscar nome da unidade
	if unit, _ := s.repo.GetUnitByID(ctx, task.UnitID); unit != nil {
		response.UnitName = unit.Name
	}

	// Buscar nome do responsável
	if task.AssignedToID != nil {
		if user, _ := s.repo.GetUserByID(ctx, *task.AssignedToID); user != nil {
			response.AssignedToName = user.Name
		}
	}

	// Buscar execuções
	executions, err := s.repo.GetTaskExecutions(ctx, taskID)
	if err != nil {
		return nil, err
	}

	for _, exec := range executions {
		execResp := TaskExecutionResponse{
			ID:                  exec.ID,
			Status:              exec.Status,
			CompletedAt:         exec.CompletedAt,
			Note:                exec.Note,
			ExtensionRequested:  exec.ExtensionRequested,
			ExtensionReason:     exec.ExtensionReason,
			ExtensionNewDate:    exec.ExtensionNewDate,
			ExtensionStatus:     exec.ExtensionStatus,
			ExtensionReviewedAt: exec.ExtensionReviewedAt,
			CompletedByID:       exec.CompletedByID,
			CreatedAt:           exec.CreatedAt,
		}

		// Buscar nome do responsável
		if exec.CompletedByID != nil {
			if user, _ := s.repo.GetUserByID(ctx, *exec.CompletedByID); user != nil {
				execResp.CompletedByName = user.Name
			}
		}

		// Contar fotos
		photos, _ := s.repo.GetTaskPhotos(ctx, exec.ID)
		execResp.PhotoCount = len(photos)

		response.Executions = append(response.Executions, execResp)
	}

	return response, nil
}

// CreateTask cria nova tarefa
func (s *Service) CreateTask(ctx context.Context, companyID, managerID primitive.ObjectID, req CreateTaskRequest) (*TaskResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validar occurrence_type
	if req.OccurrenceType == "date" && req.GetDueDate() == nil {
		return nil, errors.New("due_date is required when occurrence_type is 'date'")
	}
	if req.OccurrenceType == "days" && req.DaysInterval <= 0 {
		return nil, errors.New("days_interval must be greater than 0 when occurrence_type is 'days'")
	}

	// Verificar se unidade pertence à empresa
	unit, err := s.repo.GetUnitByID(ctx, req.UnitID)
	if err != nil {
		return nil, err
	}
	if unit == nil {
		return nil, errors.New("unit not found")
	}
	if unit.CompanyID != companyID {
		return nil, errors.New("unit does not belong to your company")
	}

	// Verificar assigned_to_id se fornecido
	if req.AssignedToID != nil {
		user, err := s.repo.GetUserByID(ctx, *req.AssignedToID)
		if err != nil {
			return nil, err
		}
		if user == nil {
			return nil, errors.New("assigned user not found")
		}
		if user.CompanyID != companyID {
			return nil, errors.New("assigned user does not belong to your company")
		}
	}

	// Criar tarefa
	task := &domain.Task{
		Title:          req.Title,
		Description:    req.Description,
		OccurrenceType: req.OccurrenceType,
		DueDate:        req.GetDueDate(),
		DueTime:        req.DueTime,
		DaysInterval:   req.DaysInterval,
		Priority:       req.Priority,
		Category:       req.Category,
		RequirePhoto:   req.RequirePhoto,
		RequireNote:    req.RequireNote,
		IsRecurring:    req.IsRecurring,
		Status:         "active",
		CompanyID:      companyID,
		UnitID:         req.UnitID,
		AssignedToID:   req.AssignedToID,
		CreatedByID:    managerID,
	}

	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}

	response := s.taskToResponse(task)
	response.UnitName = unit.Name

	if req.AssignedToID != nil {
		if user, _ := s.repo.GetUserByID(ctx, *req.AssignedToID); user != nil {
			response.AssignedToName = user.Name

			// Criar notificação para o usuário atribuído
			notification := &domain.Notification{
				Title:         "Nova Tarefa Atribuída",
				Message:       fmt.Sprintf("Você foi atribuído à tarefa: %s", task.Title),
				Type:          "task",
				IsRead:        false,
				UserID:        *req.AssignedToID,
				ReferenceType: "task",
				ReferenceID:   &task.ID,
			}
			s.repo.CreateNotification(ctx, notification)
		}
	}

	return &response, nil
}

// UpdateTask atualiza tarefa
func (s *Service) UpdateTask(ctx context.Context, companyID, taskID primitive.ObjectID, req UpdateTaskRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return errors.New("access denied")
	}

	// Construir update
	update := bson.M{}

	if req.Title != "" {
		update["title"] = req.Title
	}
	if req.Description != "" {
		update["description"] = req.Description
	}
	if req.OccurrenceType != "" {
		update["occurrence_type"] = req.OccurrenceType
	}
	if req.GetDueDate() != nil {
		update["due_date"] = req.GetDueDate()
	}
	if req.DueTime != "" {
		update["due_time"] = req.DueTime
	}
	if req.DaysInterval > 0 {
		update["days_interval"] = req.DaysInterval
	}
	if req.Priority != "" {
		update["priority"] = req.Priority
	}
	if req.Category != "" {
		update["category"] = req.Category
	}
	update["require_photo"] = req.RequirePhoto
	update["require_note"] = req.RequireNote
	update["is_recurring"] = req.IsRecurring

	if !req.UnitID.IsZero() {
		// Verificar se unidade pertence à empresa
		unit, err := s.repo.GetUnitByID(ctx, req.UnitID)
		if err != nil {
			return err
		}
		if unit == nil {
			return errors.New("unit not found")
		}
		if unit.CompanyID != companyID {
			return errors.New("unit does not belong to your company")
		}
		update["unit_id"] = req.UnitID
	}

	if req.AssignedToID != nil {
		// Verificar se usuário pertence à empresa
		user, err := s.repo.GetUserByID(ctx, *req.AssignedToID)
		if err != nil {
			return err
		}
		if user == nil {
			return errors.New("assigned user not found")
		}
		if user.CompanyID != companyID {
			return errors.New("assigned user does not belong to your company")
		}
		update["assigned_to_id"] = req.AssignedToID
	}

	if req.Status != "" {
		update["status"] = req.Status
	}

	return s.repo.UpdateTask(ctx, taskID, update)
}

// DeleteTask deleta tarefa (soft delete)
func (s *Service) DeleteTask(ctx context.Context, companyID, taskID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return errors.New("access denied")
	}

	return s.repo.DeleteTask(ctx, taskID)
}

// GetTaskTimeline retorna timeline de execuções
func (s *Service) GetTaskTimeline(ctx context.Context, companyID, taskID primitive.ObjectID) ([]TimelineResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return nil, errors.New("access denied")
	}

	// Buscar execuções
	executions, err := s.repo.GetTaskExecutions(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var timeline []TimelineResponse
	for _, exec := range executions {
		item := TimelineResponse{
			ID:          exec.ID,
			Status:      exec.Status,
			CompletedAt: exec.CompletedAt,
			Note:        exec.Note,
			CreatedAt:   exec.CreatedAt,
		}

		// Buscar nome do responsável
		if exec.CompletedByID != nil {
			if user, _ := s.repo.GetUserByID(ctx, *exec.CompletedByID); user != nil {
				item.CompletedByName = user.Name
			}
		}

		// Contar fotos
		photos, _ := s.repo.GetTaskPhotos(ctx, exec.ID)
		item.PhotoCount = len(photos)

		timeline = append(timeline, item)
	}

	return timeline, nil
}

// GetTaskPhotos retorna galeria de fotos
func (s *Service) GetTaskPhotos(ctx context.Context, companyID, taskID primitive.ObjectID) ([]TaskPhotoResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return nil, errors.New("access denied")
	}

	// Buscar fotos
	photos, err := s.repo.GetAllTaskPhotos(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var responses []TaskPhotoResponse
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

// SendReminder envia lembrete
func (s *Service) SendReminder(ctx context.Context, companyID, taskID primitive.ObjectID, req SendReminderRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("task not found")
	}

	// Verificar company_id
	if task.CompanyID != companyID {
		return errors.New("access denied")
	}

	// Se não tem assigned_to_id, não pode enviar lembrete
	if task.AssignedToID == nil {
		return errors.New("task has no assigned user")
	}

	// Criar notificação
	notification := &domain.Notification{
		Title:         "Lembrete de Tarefa",
		Message:       req.Message,
		Type:          "reminder",
		IsRead:        false,
		UserID:        *task.AssignedToID,
		ReferenceType: "task",
		ReferenceID:   &task.ID,
	}

	return s.repo.CreateNotification(ctx, notification)
}

// ReviewExtension aprova/rejeita prorrogação
func (s *Service) ReviewExtension(ctx context.Context, companyID, managerID, executionID primitive.ObjectID, req ReviewExtensionRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar execução
	execution, err := s.repo.GetExecutionByID(ctx, executionID)
	if err != nil {
		return err
	}
	if execution == nil {
		return errors.New("execution not found")
	}

	// Buscar tarefa para verificar company_id
	task, err := s.repo.GetTaskByID(ctx, execution.TaskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("task not found")
	}
	if task.CompanyID != companyID {
		return errors.New("access denied")
	}

	// Verificar se tem solicitação pendente
	if !execution.ExtensionRequested || execution.ExtensionStatus != "pending" {
		return errors.New("no pending extension request")
	}

	now := time.Now()
	update := bson.M{
		"extension_status":      req.Action + "d", // approved ou rejected
		"extension_reviewed_by": managerID,
		"extension_reviewed_at": now,
	}

	// Se aprovado, atualizar due_date da tarefa
	if req.Action == "approve" && execution.ExtensionNewDate != nil {
		if err := s.repo.UpdateTask(ctx, task.ID, bson.M{"due_date": execution.ExtensionNewDate}); err != nil {
			return err
		}
	}

	// Atualizar execução
	if err := s.repo.UpdateExecution(ctx, executionID, update); err != nil {
		return err
	}

	// Criar notificação para o solicitante
	if execution.CompletedByID != nil {
		statusText := "aprovada"
		if req.Action == "reject" {
			statusText = "rejeitada"
		}

		notification := &domain.Notification{
			Title:         "Solicitação de Prorrogação",
			Message:       fmt.Sprintf("Sua solicitação de prorrogação foi %s. %s", statusText, req.Note),
			Type:          "info",
			IsRead:        false,
			UserID:        *execution.CompletedByID,
			ReferenceType: "task",
			ReferenceID:   &task.ID,
		}
		s.repo.CreateNotification(ctx, notification)
	}

	return nil
}

// GetExtensions retorna solicitações de prorrogação
func (s *Service) GetExtensions(ctx context.Context, companyID, taskID primitive.ObjectID) ([]ExtensionRequestResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar tarefa
	task, err := s.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}
	if task.CompanyID != companyID {
		return nil, errors.New("access denied")
	}

	// Buscar prorrogações pendentes
	extensions, err := s.repo.GetPendingExtensions(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var responses []ExtensionRequestResponse
	for _, ext := range extensions {
		response := ExtensionRequestResponse{
			ID:             ext.ID,
			TaskID:         task.ID,
			TaskTitle:      task.Title,
			Reason:         ext.ExtensionReason,
			CurrentDueDate: task.DueDate,
			NewDueDate:     ext.ExtensionNewDate,
			Status:         ext.ExtensionStatus,
			RequestedAt:    ext.CreatedAt,
		}

		if ext.CompletedByID != nil {
			response.RequestedByID = *ext.CompletedByID
			if user, _ := s.repo.GetUserByID(ctx, *ext.CompletedByID); user != nil {
				response.RequestedByName = user.Name
			}
		}

		responses = append(responses, response)
	}

	return responses, nil
}

// taskToResponse converte Task para TaskResponse
func (s *Service) taskToResponse(task *domain.Task) TaskResponse {
	return TaskResponse{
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
		UnitID:         task.UnitID,
		AssignedToID:   task.AssignedToID,
		CreatedAt:      task.CreatedAt,
		UpdatedAt:      task.UpdatedAt,
		IsOverdue:      task.IsOverdue(),
	}
}
