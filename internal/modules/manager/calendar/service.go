package calendar

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetTasksCalendar retorna tarefas para o calendário
func (s *Service) GetTasksCalendar(ctx context.Context, companyID primitive.ObjectID, query CalendarQuery) ([]CalendarTaskResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var startDate, endDate time.Time

	// Se month e year foram fornecidos, usar eles
	if query.Month > 0 && query.Year > 0 {
		// Primeiro dia do mês
		startDate = time.Date(query.Year, time.Month(query.Month), 1, 0, 0, 0, 0, time.UTC)
		// Último dia do mês
		endDate = startDate.AddDate(0, 1, -1).Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	} else if query.StartDate != "" || query.EndDate != "" {
		// Parse dates tradicionais
		startDate = time.Now().AddDate(0, 0, -7) // Padrão: últimos 7 dias
		endDate = time.Now().AddDate(0, 0, 30)   // Padrão: próximos 30 dias

		if query.StartDate != "" {
			if parsed, err := time.Parse("2006-01-02", query.StartDate); err == nil {
				startDate = parsed
			}
		}

		if query.EndDate != "" {
			if parsed, err := time.Parse("2006-01-02", query.EndDate); err == nil {
				endDate = parsed
			}
		}
	} else {
		// Padrão: mês atual
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		endDate = startDate.AddDate(0, 1, -1).Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	}

	// Parse unitID se fornecido
	var unitID *primitive.ObjectID
	if query.UnitID != "" {
		if parsed, err := primitive.ObjectIDFromHex(query.UnitID); err == nil {
			unitID = &parsed
		}
	}

	// Buscar tarefas
	tasks, err := s.repo.GetTasksByDateRange(ctx, companyID, startDate, endDate, unitID)
	if err != nil {
		return nil, err
	}

	// Converter para o formato que o frontend espera
	result := make([]CalendarTaskResponse, 0)
	for _, task := range tasks {
		if task.DueDate == nil {
			continue
		}

		item := CalendarTaskResponse{
			ID:       task.ID.Hex(),
			Title:    task.Title,
			DueDate:  task.DueDate.Format("2006-01-02"),
			DueTime:  task.DueTime,
			Status:   task.Status,
			Priority: task.Priority,
			UnitID:   task.UnitID.Hex(),
		}

		// Buscar nome da unidade
		if unit, _ := s.repo.GetUnitByID(ctx, task.UnitID); unit != nil {
			item.UnitName = unit.Name
		}

		// Buscar nome do responsável
		if task.AssignedToID != nil {
			item.AssignedToID = task.AssignedToID.Hex()
			if user, _ := s.repo.GetUserByID(ctx, *task.AssignedToID); user != nil {
				item.AssignedToName = user.Name
			}
		}

		result = append(result, item)
	}

	return result, nil
}
