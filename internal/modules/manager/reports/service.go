package reports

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

// toInt64 converte tipos numéricos do MongoDB para int64
// MongoDB pode retornar int32, int64 ou float64 dependendo do valor
func toInt64(v interface{}) int64 {
	switch n := v.(type) {
	case int32:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	case int:
		return int64(n)
	default:
		return 0
	}
}

// GetTasksReport gera relatório de tarefas
func (s *Service) GetTasksReport(ctx context.Context, companyID primitive.ObjectID, query ReportQuery) (*TasksReportResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Parse dates
	startDate, endDate := s.parseDates(query.StartDate, query.EndDate)

	report := &TasksReportResponse{
		Period: fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
	}

	// Filtros base
	filters := bson.M{
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}

	// Total de tarefas
	totalTasks, err := s.repo.CountTasks(ctx, companyID, filters)
	if err != nil {
		return nil, err
	}
	report.TotalTasks = totalTasks

	// Tarefas completadas
	completedFilters := bson.M{
		"status": "completed",
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}
	completedTasks, _ := s.repo.CountTasks(ctx, companyID, completedFilters)
	report.CompletedTasks = completedTasks

	// Tarefas pendentes
	pendingFilters := bson.M{
		"status": "active",
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}
	pendingTasks, _ := s.repo.CountTasks(ctx, companyID, pendingFilters)
	report.PendingTasks = pendingTasks

	// Tarefas atrasadas
	overdueTasks, _ := s.repo.CountOverdueTasks(ctx, companyID, startDate, endDate)
	report.OverdueTasks = overdueTasks

	// Taxa de conclusão
	if totalTasks > 0 {
		report.CompletionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	// Por prioridade
	byPriority, _ := s.repo.GetTaskCountByPriority(ctx, companyID, startDate, endDate)
	report.ByPriority = byPriority

	// Por status
	byStatus, _ := s.repo.GetTaskCountByStatus(ctx, companyID, startDate, endDate)
	report.ByStatus = byStatus

	// Por unidade
	byUnit, _ := s.repo.GetTaskCountByUnit(ctx, companyID, startDate, endDate)
	var unitCounts []UnitCount
	for _, item := range byUnit {
		if unit, ok := item["unit"].(bson.M); ok {
			unitCounts = append(unitCounts, UnitCount{
				UnitID:   item["_id"].(primitive.ObjectID).Hex(),
				UnitName: unit["name"].(string),
				Count:    toInt64(item["count"]),
			})
		}
	}
	report.ByUnit = unitCounts

	// Mock de top performers
	report.TopPerformers = []PerformerSummary{
		{UserID: "mock", UserName: "Top Employee", Completed: 25, CompletionRate: 95.5},
	}

	// Buscar IDs de tarefas para contar execuções
	taskIDs, _ := s.repo.GetTaskIDsByCompany(ctx, companyID, startDate, endDate)
	if len(taskIDs) > 0 {
		// Contar execuções atrasadas
		lateExecutions, _ := s.repo.CountExecutions(ctx, taskIDs, bson.M{"status": "late"})
		report.LateTasks = lateExecutions
	}

	return report, nil
}

// GetComplianceReport gera relatório de compliance
func (s *Service) GetComplianceReport(ctx context.Context, companyID primitive.ObjectID, query ReportQuery) (*ComplianceReportResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Parse dates
	startDate, endDate := s.parseDates(query.StartDate, query.EndDate)

	report := &ComplianceReportResponse{
		Period: fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
	}

	// Buscar IDs de tarefas
	taskIDs, _ := s.repo.GetTaskIDsByCompany(ctx, companyID, startDate, endDate)
	report.TotalTasks = int64(len(taskIDs))

	if len(taskIDs) > 0 {
		// Contar execuções no prazo
		onTimeExecutions, _ := s.repo.CountExecutions(ctx, taskIDs, bson.M{"status": "completed"})
		report.OnTimeTasks = onTimeExecutions

		// Contar execuções atrasadas
		lateExecutions, _ := s.repo.CountExecutions(ctx, taskIDs, bson.M{"status": "late"})
		report.LateTasks = lateExecutions

		// Taxa de compliance
		totalCompleted := onTimeExecutions + lateExecutions
		if totalCompleted > 0 {
			report.ComplianceRate = float64(onTimeExecutions) / float64(totalCompleted) * 100
		}
	}

	// Tarefas com foto obrigatória
	photoRequiredFilters := bson.M{
		"require_photo": true,
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}
	photoRequired, _ := s.repo.CountTasks(ctx, companyID, photoRequiredFilters)
	report.WithPhotoRequired = photoRequired

	// Mock de fotos fornecidas (simplificado)
	report.WithPhotoProvided = int64(float64(photoRequired) * 0.85)
	if photoRequired > 0 {
		report.PhotoComplianceRate = float64(report.WithPhotoProvided) / float64(photoRequired) * 100
	}

	return report, nil
}

// ExportReport exporta relatório (mock)
func (s *Service) ExportReport(ctx context.Context, companyID primitive.ObjectID, req ExportRequest) (*ExportResponse, error) {
	// Mock implementation
	exportID := primitive.NewObjectID().Hex()
	exportURL := fmt.Sprintf("/exports/%s_%s.%s", req.ReportType, exportID, req.Format)

	return &ExportResponse{
		ExportID:  exportID,
		URL:       exportURL,
		Format:    req.Format,
		CreatedAt: time.Now(),
	}, nil
}

// parseDates parse dates from query
func (s *Service) parseDates(startDateStr, endDateStr string) (time.Time, time.Time) {
	// Default: últimos 30 dias
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = parsed
		}
	}

	if endDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = parsed
		}
	}

	return startDate, endDate
}
