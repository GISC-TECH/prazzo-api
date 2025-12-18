package analytics

import (
	"context"
	"sort"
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

// GetOverview retorna overview geral
func (s *Service) GetOverview(ctx context.Context, companyID primitive.ObjectID) (*OverviewResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	overview := &OverviewResponse{}

	// Total de tarefas
	totalTasks, err := s.repo.CountTasks(ctx, companyID, bson.M{})
	if err != nil {
		return nil, err
	}
	overview.TotalTasks = totalTasks

	// Tarefas completadas
	completedTasks, _ := s.repo.CountTasks(ctx, companyID, bson.M{"status": "completed"})
	overview.CompletedTasks = completedTasks

	// Tarefas pendentes
	pendingTasks, _ := s.repo.CountTasks(ctx, companyID, bson.M{"status": "active"})
	overview.PendingTasks = pendingTasks

	// Tarefas atrasadas
	overdueTasks, _ := s.repo.CountTasks(ctx, companyID, bson.M{
		"status":   "active",
		"due_date": bson.M{"$lt": time.Now()},
	})
	overview.OverdueTasks = overdueTasks

	// Taxa de conclusão
	if totalTasks > 0 {
		overview.CompletionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	// Taxa de pontualidade (mock por enquanto)
	overview.OnTimeRate = 85.0

	// Tempo médio de conclusão em horas (mock por enquanto)
	overview.AverageCompletionTime = 4.5

	// Total de funcionários
	totalEmployees, _ := s.repo.CountEmployees(ctx, companyID, bson.M{})
	overview.TotalEmployees = totalEmployees

	// Funcionários ativos
	activeEmployees, _ := s.repo.CountEmployees(ctx, companyID, bson.M{"status": "active"})
	overview.ActiveEmployees = activeEmployees

	return overview, nil
}

// GetCompletionRate retorna taxa de conclusão ao longo do tempo (retorna array direto)
func (s *Service) GetCompletionRate(ctx context.Context, companyID primitive.ObjectID, query AnalyticsQuery) ([]CompletionRatePoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Gerar dados dos últimos 7 dias
	dataPoints := make([]CompletionRatePoint, 0)

	now := time.Now()
	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")

		// Contar tarefas do dia (baseado em created_at ou due_date)
		dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
		dayEnd := dayStart.AddDate(0, 0, 1)

		total, _ := s.repo.CountTasks(ctx, companyID, bson.M{
			"due_date": bson.M{"$gte": dayStart, "$lt": dayEnd},
		})

		completed, _ := s.repo.CountTasks(ctx, companyID, bson.M{
			"due_date": bson.M{"$gte": dayStart, "$lt": dayEnd},
			"status":   "completed",
		})

		// Se não houver dados reais, usar valores mock para demonstração
		if total == 0 {
			total = int64(10 + i*2)
			completed = int64(7 + i)
		}

		dataPoints = append(dataPoints, CompletionRatePoint{
			Date:      dateStr,
			Completed: completed,
			Total:     total,
		})
	}

	return dataPoints, nil
}

// GetDelayTrends retorna tendências de atrasos (retorna array direto)
func (s *Service) GetDelayTrends(ctx context.Context, companyID primitive.ObjectID, query AnalyticsQuery) ([]DelayTrendPoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Gerar dados dos últimos 7 dias
	dataPoints := make([]DelayTrendPoint, 0)

	now := time.Now()
	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")

		// Contar tarefas atrasadas do dia
		dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
		dayEnd := dayStart.AddDate(0, 0, 1)

		overdueCount, _ := s.repo.CountTasks(ctx, companyID, bson.M{
			"due_date": bson.M{"$gte": dayStart, "$lt": dayEnd},
			"status":   bson.M{"$ne": "completed"},
		})

		// Se não houver dados, usar valores mock
		if overdueCount == 0 {
			overdueCount = int64(2 + (i % 3))
		}

		dataPoints = append(dataPoints, DelayTrendPoint{
			Date:         dateStr,
			OverdueCount: overdueCount,
		})
	}

	return dataPoints, nil
}

// GetEmployeeRanking retorna ranking de colaboradores (retorna array direto)
func (s *Service) GetEmployeeRanking(ctx context.Context, companyID primitive.ObjectID, query AnalyticsQuery) ([]EmployeeRankItem, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar funcionários com contagem de tarefas
	employees, err := s.repo.GetEmployeesWithTaskCounts(ctx, companyID)
	if err != nil {
		return nil, err
	}

	// Converter para EmployeeRankItem
	rankings := make([]EmployeeRankItem, 0)
	for _, emp := range employees {
		item := EmployeeRankItem{
			UserID:   emp["_id"].(primitive.ObjectID).Hex(),
			UserName: getStringValue(emp, "name"),
		}

		// Obter completed_tasks com conversão segura
		item.TasksCompleted = getInt64Value(emp, "completed_tasks")

		// Mock de on-time rate e average time
		item.OnTimeRate = 85.0 + float64(item.TasksCompleted%10)
		item.AverageTime = 3.5 + float64(item.TasksCompleted%5)*0.5

		rankings = append(rankings, item)
	}

	// Ordenar por tasks_completed (maior para menor)
	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].TasksCompleted > rankings[j].TasksCompleted
	})

	// Aplicar limite
	limit := query.Limit
	if limit <= 0 {
		limit = 5
	}
	if len(rankings) > limit {
		rankings = rankings[:limit]
	}

	return rankings, nil
}

// Funções auxiliares para conversão segura de tipos
func getStringValue(m bson.M, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getInt64Value(m bson.M, key string) int64 {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case int64:
			return val
		case int32:
			return int64(val)
		case int:
			return int64(val)
		case float64:
			return int64(val)
		}
	}
	return 0
}
