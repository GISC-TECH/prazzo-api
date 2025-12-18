package team

import (
	"context"
	"errors"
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

// GetMembers lista membros da equipe
func (s *Service) GetMembers(ctx context.Context, companyID primitive.ObjectID, query MemberListQuery) ([]MemberResponse, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	filters := bson.M{}

	if query.UnitID != "" {
		unitID, err := primitive.ObjectIDFromHex(query.UnitID)
		if err == nil {
			filters["unit_id"] = unitID
		}
	}

	if query.Role != "" {
		filters["role"] = query.Role
	} else {
		// Default: apenas employees
		filters["role"] = "employee"
	}

	if query.Status != "" {
		filters["status"] = query.Status
	}

	members, total, err := s.repo.GetMembers(ctx, companyID, filters, query.Page, query.Limit)
	if err != nil {
		return nil, 0, err
	}

	var responses []MemberResponse
	for _, member := range members {
		response := MemberResponse{
			ID:          member.ID,
			Name:        member.Name,
			Email:       member.Email,
			Phone:       member.Phone,
			Avatar:      member.Avatar,
			Role:        member.Role,
			Status:      member.Status,
			UnitID:      member.UnitID,
			LastLoginAt: member.LastLoginAt,
			CreatedAt:   member.CreatedAt,
		}

		// Buscar nome da unidade
		if unit, _ := s.repo.GetUnitByID(ctx, member.UnitID); unit != nil {
			response.UnitName = unit.Name
		}

		// Contar tarefas atribuídas
		tasksAssigned, _ := s.repo.CountTasksByUser(ctx, member.ID, bson.M{})
		response.TasksAssigned = tasksAssigned

		// Contar tarefas completadas
		tasksCompleted, _ := s.repo.CountTasksByUser(ctx, member.ID, bson.M{"status": "completed"})
		response.TasksCompleted = tasksCompleted

		// Calcular taxa de conclusão
		if tasksAssigned > 0 {
			response.CompletionRate = float64(tasksCompleted) / float64(tasksAssigned) * 100
		}

		responses = append(responses, response)
	}

	return responses, total, nil
}

// GetPerformance retorna performance de um colaborador
func (s *Service) GetPerformance(ctx context.Context, companyID, userID primitive.ObjectID) (*PerformanceResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	if user.CompanyID != companyID {
		return nil, errors.New("access denied")
	}

	response := &PerformanceResponse{
		UserID:   user.ID,
		UserName: user.Name,
	}

	// Contar tarefas
	totalTasks, _ := s.repo.CountTasksByUser(ctx, userID, bson.M{})
	response.TotalTasks = totalTasks

	completedTasks, _ := s.repo.CountTasksByUser(ctx, userID, bson.M{"status": "completed"})
	response.CompletedTasks = completedTasks

	pendingTasks, _ := s.repo.CountTasksByUser(ctx, userID, bson.M{"status": "active"})
	response.PendingTasks = pendingTasks

	// Buscar execuções para calcular métricas
	executions, _ := s.repo.GetTaskExecutionsByUser(ctx, userID, 100)

	lateTasks := int64(0)
	onTimeTasks := int64(0)
	var lastCompleted *time.Time

	for _, exec := range executions {
		if exec.Status == "late" {
			lateTasks++
		} else if exec.Status == "completed" {
			onTimeTasks++
		}

		if exec.CompletedAt != nil && (lastCompleted == nil || exec.CompletedAt.After(*lastCompleted)) {
			lastCompleted = exec.CompletedAt
		}
	}

	response.LateTasks = lateTasks
	response.LastCompletedTask = lastCompleted

	// Calcular taxas
	if totalTasks > 0 {
		response.CompletionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	completedCount := onTimeTasks + lateTasks
	if completedCount > 0 {
		response.OnTimeRate = float64(onTimeTasks) / float64(completedCount) * 100
	}

	// Mock de tempo médio (simplificado)
	response.AverageCompletionTime = 24.5

	// Buscar tarefas recentes
	recentTasks, _, _ := s.repo.GetTasksByUser(ctx, userID, bson.M{}, 1, 5)
	for _, task := range recentTasks {
		response.RecentTasks = append(response.RecentTasks, RecentTaskItem{
			ID:       task.ID,
			Title:    task.Title,
			Status:   task.Status,
			Priority: task.Priority,
		})
	}

	return response, nil
}

// GetUserTasks retorna tarefas de um colaborador
func (s *Service) GetUserTasks(ctx context.Context, companyID, userID primitive.ObjectID, query UserTasksQuery) ([]interface{}, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se usuário pertence à empresa
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	if user == nil {
		return nil, 0, errors.New("user not found")
	}
	if user.CompanyID != companyID {
		return nil, 0, errors.New("access denied")
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	filters := bson.M{}
	if query.Status != "" {
		filters["status"] = query.Status
	}

	tasks, total, err := s.repo.GetTasksByUser(ctx, userID, filters, query.Page, query.Limit)
	if err != nil {
		return nil, 0, err
	}

	var responses []interface{}
	for _, task := range tasks {
		responses = append(responses, map[string]interface{}{
			"id":          task.ID,
			"title":       task.Title,
			"description": task.Description,
			"priority":    task.Priority,
			"status":      task.Status,
			"due_date":    task.DueDate,
			"created_at":  task.CreatedAt,
			"is_overdue":  task.IsOverdue(),
		})
	}

	return responses, total, nil
}
