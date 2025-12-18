package dashboard

import (
	"context"
	"fmt"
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

// GetStats retorna estatísticas do dashboard
func (s *Service) GetStats(ctx context.Context, companyID primitive.ObjectID) (*StatsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	stats := &StatsResponse{}

	// Contagens básicas
	totalTasks, err := s.repo.CountTasks(ctx, companyID, bson.M{})
	if err != nil {
		return nil, err
	}
	stats.TotalTasks = totalTasks

	activeTasks, err := s.repo.CountTasks(ctx, companyID, bson.M{"status": "active"})
	if err != nil {
		return nil, err
	}
	stats.ActiveTasks = activeTasks

	completedTasks, err := s.repo.CountTasks(ctx, companyID, bson.M{"status": "completed"})
	if err != nil {
		return nil, err
	}
	stats.CompletedTasks = completedTasks

	overdueTasks, err := s.repo.CountOverdueTasks(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.OverdueTasks = overdueTasks

	stats.PendingTasks = activeTasks - overdueTasks

	// Contagem de unidades e funcionários
	totalUnits, err := s.repo.CountUnits(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.TotalUnits = totalUnits

	totalEmployees, err := s.repo.CountEmployees(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.TotalEmployees = totalEmployees

	// Taxa de conclusão
	if totalTasks > 0 {
		stats.CompletionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	// Prorrogações pendentes
	pendingExtensions, err := s.repo.CountPendingExtensions(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.PendingExtensions = pendingExtensions

	// Tarefas por status
	tasksByStatus, err := s.repo.GetTaskCountByStatus(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.TasksByStatus = tasksByStatus

	// Tarefas por prioridade
	tasksByPriority, err := s.repo.GetTaskCountByPriority(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.TasksByPriority = tasksByPriority

	// Atividades recentes
	recentActivity, err := s.buildRecentActivity(ctx, companyID)
	if err != nil {
		return nil, err
	}
	stats.RecentActivity = recentActivity

	return stats, nil
}

// buildRecentActivity constrói lista de atividades recentes
func (s *Service) buildRecentActivity(ctx context.Context, companyID primitive.ObjectID) ([]RecentActivity, error) {
	var activities []RecentActivity

	// Buscar execuções recentes
	executions, err := s.repo.GetRecentExecutions(ctx, companyID, 5)
	if err != nil {
		return nil, err
	}

	for _, exec := range executions {
		activity := RecentActivity{
			Type: "task_completed",
		}

		if id, ok := exec["_id"].(primitive.ObjectID); ok {
			activity.ID = id
		}

		if task, ok := exec["task"].(bson.M); ok {
			if title, ok := task["title"].(string); ok {
				activity.TaskTitle = title
			}
		}

		if user, ok := exec["user"].(bson.M); ok {
			if name, ok := user["name"].(string); ok {
				activity.UserName = name
			}
		}

		if status, ok := exec["status"].(string); ok {
			if status == "late" {
				activity.Description = fmt.Sprintf("%s completou a tarefa '%s' (atrasada)", activity.UserName, activity.TaskTitle)
			} else {
				activity.Description = fmt.Sprintf("%s completou a tarefa '%s'", activity.UserName, activity.TaskTitle)
			}
		}

		if createdAt, ok := exec["created_at"].(primitive.DateTime); ok {
			activity.CreatedAt = time.Unix(int64(createdAt)/1000, 0).Format("02/01/2006 15:04")
		}

		activities = append(activities, activity)
	}

	// Buscar tarefas recém criadas
	tasks, err := s.repo.GetRecentTasks(ctx, companyID, 3)
	if err != nil {
		return activities, nil // Retorna o que já temos
	}

	for _, task := range tasks {
		activity := RecentActivity{
			Type: "task_created",
		}

		if id, ok := task["_id"].(primitive.ObjectID); ok {
			activity.ID = id
		}

		if title, ok := task["title"].(string); ok {
			activity.TaskTitle = title
			activity.Description = fmt.Sprintf("Nova tarefa criada: '%s'", title)
		}

		if createdAt, ok := task["created_at"].(primitive.DateTime); ok {
			activity.CreatedAt = time.Unix(int64(createdAt)/1000, 0).Format("02/01/2006 15:04")
		}

		activities = append(activities, activity)
	}

	// Ordenar por data (mais recente primeiro)
	// Limitar a 10 itens
	if len(activities) > 10 {
		activities = activities[:10]
	}

	return activities, nil
}

// GetRecentTasks retorna tarefas recentes para o dashboard
func (s *Service) GetRecentTasks(ctx context.Context, companyID primitive.ObjectID, limit int) ([]RecentTaskResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tasks, err := s.repo.GetRecentTasksForDashboard(ctx, companyID, limit)
	if err != nil {
		return nil, err
	}

	var result []RecentTaskResponse
	for _, task := range tasks {
		item := RecentTaskResponse{
			ID:       task["_id"].(primitive.ObjectID).Hex(),
			Title:    task["title"].(string),
			Status:   task["status"].(string),
			Priority: task["priority"].(string),
		}

		if dueDate, ok := task["due_date"].(primitive.DateTime); ok {
			item.DueDate = time.Unix(int64(dueDate)/1000, 0).Format("2006-01-02")
		}
		if dueTime, ok := task["due_time"].(string); ok {
			item.DueTime = dueTime
		}
		if unit, ok := task["unit"].(bson.M); ok {
			if name, ok := unit["name"].(string); ok {
				item.UnitName = name
			}
		}
		if assignee, ok := task["assignee"].(bson.M); ok {
			if name, ok := assignee["name"].(string); ok {
				item.AssignedTo = name
			}
		}
		if completedAt, ok := task["completed_at"].(primitive.DateTime); ok {
			item.CompletedAt = time.Unix(int64(completedAt)/1000, 0).Format("2006-01-02 15:04")
		}

		result = append(result, item)
	}

	return result, nil
}

// GetTeamPerformance retorna performance da equipe
func (s *Service) GetTeamPerformance(ctx context.Context, companyID primitive.ObjectID) ([]TeamPerformanceResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return s.repo.GetTeamPerformance(ctx, companyID)
}
