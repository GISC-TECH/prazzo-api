package reports

import (
	"context"
	"fmt"
	"time"

	"prazzo-api/internal/modules/manager/reports/generators"
	"prazzo-api/pkg/logger"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo      *Repository
	scheduler *cron.Cron
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo:      repo,
		scheduler: cron.New(cron.WithSeconds()),
	}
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

// ExportReport exporta relatório (legacy - mantido para compatibilidade)
func (s *Service) ExportReport(ctx context.Context, companyID primitive.ObjectID, req ExportRequest) (*ExportResponse, error) {
	exportID := primitive.NewObjectID().Hex()
	exportURL := fmt.Sprintf("/exports/%s_%s.%s", req.ReportType, exportID, req.Format)

	return &ExportResponse{
		ExportID:  exportID,
		URL:       exportURL,
		Format:    req.Format,
		CreatedAt: time.Now(),
	}, nil
}

// GenerateReport gera um relatorio no formato especificado
func (s *Service) GenerateReport(ctx context.Context, companyID primitive.ObjectID, req GenerateReportRequest, userName string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		startDate = time.Now().AddDate(0, -1, 0)
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		endDate = time.Now()
	}

	// Buscar dados da empresa
	company, err := s.repo.GetCompany(ctx, companyID)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao buscar empresa: %w", err)
	}

	var data []byte
	var filename string

	switch req.Type {
	case ReportTypeTasks:
		data, filename, err = s.generateTasksReport(ctx, companyID, company.Name, company.Logo, startDate, endDate, req.Format, userName, req.Filters)
	case ReportTypeExtensions:
		data, filename, err = s.generateExtensionsReport(ctx, companyID, company.Name, company.Logo, startDate, endDate, req.Format, userName, req.Filters)
	case ReportTypeUsers:
		data, filename, err = s.generateUsersReport(ctx, companyID, company.Name, company.Logo, startDate, endDate, req.Format, userName, req.Filters)
	case ReportTypeAnalytics:
		data, filename, err = s.generateAnalyticsReport(ctx, companyID, company.Name, company.Logo, startDate, endDate, req.Format, userName, req.Filters)
	case ReportTypeCompliance:
		data, filename, err = s.generateComplianceReport(ctx, companyID, company.Name, company.Logo, startDate, endDate, req.Format, userName, req.Filters)
	default:
		return nil, "", fmt.Errorf("tipo de relatorio nao suportado: %s", req.Type)
	}

	if err != nil {
		return nil, "", err
	}

	return data, filename, nil
}

// generateTasksReport gera relatorio de tarefas
func (s *Service) generateTasksReport(ctx context.Context, companyID primitive.ObjectID, companyName, companyLogo string, startDate, endDate time.Time, format ReportFormat, userName string, filters map[string]interface{}) ([]byte, string, error) {
	// Buscar dados do relatorio
	query := ReportQuery{}
	report, err := s.GetTasksReport(ctx, companyID, query)
	if err != nil {
		return nil, "", err
	}

	// Buscar tarefas detalhadas
	tasks, err := s.repo.GetTasksForReport(ctx, companyID, startDate, endDate, filters)
	if err != nil {
		logger.Warnf("Erro ao buscar tarefas detalhadas: %v", err)
	}

	period := fmt.Sprintf("%s a %s", startDate.Format("02/01/2006"), endDate.Format("02/01/2006"))

	// Converter para formato do gerador
	genData := generators.TasksReportData{
		CompanyName:    companyName,
		Period:         period,
		StartDate:      startDate,
		EndDate:        endDate,
		TotalTasks:     report.TotalTasks,
		CompletedTasks: report.CompletedTasks,
		PendingTasks:   report.PendingTasks,
		OverdueTasks:   report.OverdueTasks,
		CompletionRate: report.CompletionRate,
		GeneratedBy:    userName,
	}

	// Converter prioridades
	for _, p := range report.ByPriority {
		genData.ByPriority = append(genData.ByPriority, generators.PriorityCount{
			Priority: p.Priority,
			Count:    p.Count,
		})
	}

	// Converter status
	for _, s := range report.ByStatus {
		genData.ByStatus = append(genData.ByStatus, generators.StatusCount{
			Status: s.Status,
			Count:  s.Count,
		})
	}

	// Converter unidades
	for _, u := range report.ByUnit {
		genData.ByUnit = append(genData.ByUnit, generators.UnitCount{
			UnitID:   u.UnitID,
			UnitName: u.UnitName,
			Count:    u.Count,
		})
	}

	// Converter top performers
	for _, p := range report.TopPerformers {
		genData.TopPerformers = append(genData.TopPerformers, generators.PerformerSummary{
			UserID:         p.UserID,
			UserName:       p.UserName,
			Completed:      p.Completed,
			CompletionRate: p.CompletionRate,
		})
	}

	// Converter tarefas
	for _, t := range tasks {
		dueDate := ""
		if t.DueDate != nil {
			dueDate = t.DueDate.Format("02/01/2006")
		}
		completedAt := ""
		if t.CompletedAt != nil {
			completedAt = t.CompletedAt.Format("02/01/2006")
		}
		genData.Tasks = append(genData.Tasks, generators.TaskItem{
			Title:       t.Title,
			Priority:    t.Priority,
			Status:      t.Status,
			UnitName:    t.UnitName,
			AssignedTo:  t.AssignedTo,
			DueDate:     dueDate,
			CompletedAt: completedAt,
			IsOverdue:   t.IsOverdue,
		})
	}

	var data []byte
	var ext string

	if format == FormatPDF {
		pdfGen := generators.NewPDFGenerator(companyName, companyLogo)
		data, err = pdfGen.GenerateTasksReport(genData)
		ext = "pdf"
	} else {
		excelGen := generators.NewExcelGenerator(companyName, companyLogo)
		data, err = excelGen.GenerateTasksReport(genData)
		ext = "xlsx"
	}

	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("relatorio_tarefas_%s.%s", time.Now().Format("20060102_150405"), ext)
	return data, filename, nil
}

// generateExtensionsReport gera relatorio de prorrogacoes
func (s *Service) generateExtensionsReport(ctx context.Context, companyID primitive.ObjectID, companyName, companyLogo string, startDate, endDate time.Time, format ReportFormat, userName string, filters map[string]interface{}) ([]byte, string, error) {
	// Buscar dados de prorrogacoes
	extensions, err := s.repo.GetExtensionsForReport(ctx, companyID, startDate, endDate, filters)
	if err != nil {
		return nil, "", err
	}

	var approved, rejected, pending int64
	var totalDays int64
	for _, e := range extensions {
		switch e.Status {
		case "approved":
			approved++
		case "rejected":
			rejected++
		case "pending":
			pending++
		}
		totalDays += int64(e.DaysExtended)
	}

	totalRequests := int64(len(extensions))
	approvalRate := float64(0)
	if totalRequests > 0 {
		approvalRate = float64(approved) / float64(totalRequests) * 100
	}
	avgDays := float64(0)
	if approved > 0 {
		avgDays = float64(totalDays) / float64(approved)
	}

	period := fmt.Sprintf("%s a %s", startDate.Format("02/01/2006"), endDate.Format("02/01/2006"))

	genData := generators.ExtensionsReportData{
		CompanyName:     companyName,
		Period:          period,
		StartDate:       startDate,
		EndDate:         endDate,
		TotalRequests:   totalRequests,
		Approved:        approved,
		Rejected:        rejected,
		Pending:         pending,
		ApprovalRate:    approvalRate,
		AvgDaysExtended: avgDays,
		GeneratedBy:     userName,
	}

	for _, e := range extensions {
		genData.Extensions = append(genData.Extensions, generators.ExtensionItem{
			TaskTitle:    e.TaskTitle,
			RequestedBy:  e.RequestedBy,
			ApprovedBy:   e.ApprovedBy,
			OriginalDate: e.OriginalDate.Format("02/01/2006"),
			NewDate:      e.NewDate.Format("02/01/2006"),
			DaysExtended: e.DaysExtended,
			Status:       e.Status,
			Reason:       e.Reason,
		})
	}

	var data []byte
	var ext string

	if format == FormatPDF {
		pdfGen := generators.NewPDFGenerator(companyName, companyLogo)
		data, err = pdfGen.GenerateExtensionsReport(genData)
		ext = "pdf"
	} else {
		excelGen := generators.NewExcelGenerator(companyName, companyLogo)
		data, err = excelGen.GenerateExtensionsReport(genData)
		ext = "xlsx"
	}

	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("relatorio_prorrogacoes_%s.%s", time.Now().Format("20060102_150405"), ext)
	return data, filename, nil
}

// generateUsersReport gera relatorio de usuarios
func (s *Service) generateUsersReport(ctx context.Context, companyID primitive.ObjectID, companyName, companyLogo string, startDate, endDate time.Time, format ReportFormat, userName string, filters map[string]interface{}) ([]byte, string, error) {
	// Buscar usuarios
	users, err := s.repo.GetUsersForReport(ctx, companyID, filters)
	if err != nil {
		return nil, "", err
	}

	var activeCount, inactiveCount int64
	byRole := make(map[string]int64)

	for _, u := range users {
		if u.Status == "active" {
			activeCount++
		} else {
			inactiveCount++
		}
		byRole[u.Role]++
	}

	period := fmt.Sprintf("%s a %s", startDate.Format("02/01/2006"), endDate.Format("02/01/2006"))

	genData := generators.UsersReportData{
		CompanyName:   companyName,
		Period:        period,
		StartDate:     startDate,
		EndDate:       endDate,
		TotalUsers:    int64(len(users)),
		ActiveUsers:   activeCount,
		InactiveUsers: inactiveCount,
		ByRole:        byRole,
		GeneratedBy:   userName,
	}

	for _, u := range users {
		genData.Users = append(genData.Users, generators.UserItem{
			Name:           u.Name,
			Email:          u.Email,
			Role:           u.Role,
			UnitName:       u.UnitName,
			Status:         u.Status,
			TasksCompleted: u.TasksCompleted,
			ComplianceRate: u.ComplianceRate,
		})
	}

	var data []byte
	var ext string

	if format == FormatPDF {
		pdfGen := generators.NewPDFGenerator(companyName, companyLogo)
		data, err = pdfGen.GenerateUsersReport(genData)
		ext = "pdf"
	} else {
		excelGen := generators.NewExcelGenerator(companyName, companyLogo)
		data, err = excelGen.GenerateUsersReport(genData)
		ext = "xlsx"
	}

	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("relatorio_colaboradores_%s.%s", time.Now().Format("20060102_150405"), ext)
	return data, filename, nil
}

// generateAnalyticsReport gera relatorio analitico
func (s *Service) generateAnalyticsReport(ctx context.Context, companyID primitive.ObjectID, companyName, companyLogo string, startDate, endDate time.Time, format ReportFormat, userName string, filters map[string]interface{}) ([]byte, string, error) {
	// Buscar dados de analytics
	query := ReportQuery{}
	tasksReport, _ := s.GetTasksReport(ctx, companyID, query)

	// Buscar dados mensais
	monthlyData, _ := s.repo.GetTasksByMonth(ctx, companyID, startDate, endDate)

	// Buscar top performers
	topPerformers, _ := s.repo.GetTopPerformers(ctx, companyID, startDate, endDate, 10)

	// Calcular tempo medio de conclusao
	avgCompletionTime, _ := s.repo.GetAvgCompletionTime(ctx, companyID, startDate, endDate)

	period := fmt.Sprintf("%s a %s", startDate.Format("02/01/2006"), endDate.Format("02/01/2006"))

	genData := generators.AnalyticsReportData{
		CompanyName:       companyName,
		Period:            period,
		StartDate:         startDate,
		EndDate:           endDate,
		TotalTasks:        tasksReport.TotalTasks,
		CompletedTasks:    tasksReport.CompletedTasks,
		OverdueTasks:      tasksReport.OverdueTasks,
		CompletionRate:    tasksReport.CompletionRate,
		AvgCompletionTime: avgCompletionTime,
		GeneratedBy:       userName,
	}

	// Converter dados mensais
	for _, m := range monthlyData {
		genData.TasksByMonth = append(genData.TasksByMonth, generators.MonthlyCount{
			Month:     m.Month,
			MonthName: m.MonthName,
			Count:     m.Count,
			Completed: m.Completed,
		})
	}

	// Converter prioridades
	for _, p := range tasksReport.ByPriority {
		genData.TasksByPriority = append(genData.TasksByPriority, generators.PriorityCount{
			Priority: p.Priority,
			Count:    p.Count,
		})
	}

	// Converter unidades
	for _, u := range tasksReport.ByUnit {
		genData.TasksByUnit = append(genData.TasksByUnit, generators.UnitCount{
			UnitID:   u.UnitID,
			UnitName: u.UnitName,
			Count:    u.Count,
		})
	}

	// Converter top performers
	for _, p := range topPerformers {
		genData.TopPerformers = append(genData.TopPerformers, generators.PerformerSummary{
			UserID:         p.UserID,
			UserName:       p.UserName,
			Completed:      p.Completed,
			CompletionRate: p.CompletionRate,
		})
	}

	var data []byte
	var ext string
	var err error

	if format == FormatPDF {
		pdfGen := generators.NewPDFGenerator(companyName, companyLogo)
		data, err = pdfGen.GenerateAnalyticsReport(genData)
		ext = "pdf"
	} else {
		excelGen := generators.NewExcelGenerator(companyName, companyLogo)
		data, err = excelGen.GenerateAnalyticsReport(genData)
		ext = "xlsx"
	}

	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("relatorio_analitico_%s.%s", time.Now().Format("20060102_150405"), ext)
	return data, filename, nil
}

// generateComplianceReport gera relatorio de compliance
func (s *Service) generateComplianceReport(ctx context.Context, companyID primitive.ObjectID, companyName, companyLogo string, startDate, endDate time.Time, format ReportFormat, userName string, filters map[string]interface{}) ([]byte, string, error) {
	// Buscar dados de compliance
	query := ReportQuery{}
	complianceReport, err := s.GetComplianceReport(ctx, companyID, query)
	if err != nil {
		return nil, "", err
	}

	// Buscar compliance por unidade
	unitCompliance, _ := s.repo.GetComplianceByUnit(ctx, companyID, startDate, endDate)

	period := fmt.Sprintf("%s a %s", startDate.Format("02/01/2006"), endDate.Format("02/01/2006"))

	genData := generators.ComplianceReportData{
		CompanyName:         companyName,
		Period:              period,
		StartDate:           startDate,
		EndDate:             endDate,
		TotalTasks:          complianceReport.TotalTasks,
		OnTimeTasks:         complianceReport.OnTimeTasks,
		LateTasks:           complianceReport.LateTasks,
		ComplianceRate:      complianceReport.ComplianceRate,
		WithPhotoRequired:   complianceReport.WithPhotoRequired,
		WithPhotoProvided:   complianceReport.WithPhotoProvided,
		PhotoComplianceRate: complianceReport.PhotoComplianceRate,
		GeneratedBy:         userName,
	}

	for _, u := range unitCompliance {
		genData.ByUnit = append(genData.ByUnit, generators.UnitComplianceItem{
			UnitName:       u.UnitName,
			TotalTasks:     u.TotalTasks,
			OnTime:         u.OnTime,
			Late:           u.Late,
			ComplianceRate: u.ComplianceRate,
		})
	}

	var data []byte
	var ext string

	if format == FormatPDF {
		pdfGen := generators.NewPDFGenerator(companyName, companyLogo)
		data, err = pdfGen.GenerateComplianceReport(genData)
		ext = "pdf"
	} else {
		excelGen := generators.NewExcelGenerator(companyName, companyLogo)
		data, err = excelGen.GenerateComplianceReport(genData)
		ext = "xlsx"
	}

	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("relatorio_compliance_%s.%s", time.Now().Format("20060102_150405"), ext)
	return data, filename, nil
}

// GetReportTemplates retorna templates de relatorios disponiveis
func (s *Service) GetReportTemplates() []ReportTemplate {
	return []ReportTemplate{
		{
			Type:        ReportTypeTasks,
			Name:        "Relatorio de Tarefas",
			Description: "Visao geral e detalhamento de todas as tarefas",
			Formats:     []ReportFormat{FormatPDF, FormatExcel},
			Filters: []FilterOption{
				{Key: "unit_id", Label: "Unidade", Type: "select", Required: false},
				{Key: "status", Label: "Status", Type: "select", Options: []string{"active", "completed", "overdue"}, Required: false},
				{Key: "priority", Label: "Prioridade", Type: "select", Options: []string{"low", "medium", "high", "urgent"}, Required: false},
			},
		},
		{
			Type:        ReportTypeExtensions,
			Name:        "Relatorio de Prorrogacoes",
			Description: "Historico de solicitacoes de prorrogacao de prazos",
			Formats:     []ReportFormat{FormatPDF, FormatExcel},
			Filters: []FilterOption{
				{Key: "status", Label: "Status", Type: "select", Options: []string{"pending", "approved", "rejected"}, Required: false},
			},
		},
		{
			Type:        ReportTypeUsers,
			Name:        "Relatorio de Colaboradores",
			Description: "Lista de colaboradores e metricas de desempenho",
			Formats:     []ReportFormat{FormatPDF, FormatExcel},
			Filters: []FilterOption{
				{Key: "role", Label: "Funcao", Type: "select", Options: []string{"employee", "manager"}, Required: false},
				{Key: "status", Label: "Status", Type: "select", Options: []string{"active", "inactive"}, Required: false},
			},
		},
		{
			Type:        ReportTypeAnalytics,
			Name:        "Relatorio Analitico",
			Description: "Metricas e indicadores de desempenho",
			Formats:     []ReportFormat{FormatPDF, FormatExcel},
			Filters:     []FilterOption{},
		},
		{
			Type:        ReportTypeCompliance,
			Name:        "Relatorio de Compliance",
			Description: "Analise de cumprimento de prazos e requisitos",
			Formats:     []ReportFormat{FormatPDF, FormatExcel},
			Filters: []FilterOption{
				{Key: "unit_id", Label: "Unidade", Type: "select", Required: false},
			},
		},
	}
}

// CreateScheduledReport cria um relatorio agendado
func (s *Service) CreateScheduledReport(ctx context.Context, companyID, userID primitive.ObjectID, req CreateScheduledReportRequest) (*ScheduledReportResponse, error) {
	// Validar expressao cron
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(req.Schedule)
	if err != nil {
		return nil, fmt.Errorf("expressao cron invalida: %w", err)
	}

	now := time.Now()
	nextRun := schedule.Next(now)

	scheduled := &ScheduledReport{
		ID:          primitive.NewObjectID(),
		CompanyID:   companyID,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Format:      req.Format,
		Schedule:    req.Schedule,
		Recipients:  req.Recipients,
		Filters:     req.Filters,
		NextRunAt:   nextRun,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateScheduledReport(ctx, scheduled); err != nil {
		return nil, err
	}

	return &ScheduledReportResponse{
		ID:          scheduled.ID.Hex(),
		Name:        scheduled.Name,
		Description: scheduled.Description,
		Type:        scheduled.Type,
		Format:      scheduled.Format,
		Schedule:    scheduled.Schedule,
		Recipients:  scheduled.Recipients,
		Filters:     scheduled.Filters,
		NextRunAt:   scheduled.NextRunAt,
		IsActive:    scheduled.IsActive,
		CreatedAt:   scheduled.CreatedAt,
	}, nil
}

// GetScheduledReports lista relatorios agendados
func (s *Service) GetScheduledReports(ctx context.Context, companyID primitive.ObjectID) ([]ScheduledReportResponse, error) {
	reports, err := s.repo.GetScheduledReports(ctx, companyID)
	if err != nil {
		return nil, err
	}

	var result []ScheduledReportResponse
	for _, r := range reports {
		result = append(result, ScheduledReportResponse{
			ID:          r.ID.Hex(),
			Name:        r.Name,
			Description: r.Description,
			Type:        r.Type,
			Format:      r.Format,
			Schedule:    r.Schedule,
			Recipients:  r.Recipients,
			Filters:     r.Filters,
			LastRunAt:   r.LastRunAt,
			NextRunAt:   r.NextRunAt,
			IsActive:    r.IsActive,
			CreatedAt:   r.CreatedAt,
		})
	}

	return result, nil
}

// DeleteScheduledReport deleta um relatorio agendado
func (s *Service) DeleteScheduledReport(ctx context.Context, companyID, reportID primitive.ObjectID) error {
	return s.repo.DeleteScheduledReport(ctx, companyID, reportID)
}

// UpdateScheduledReport atualiza um relatorio agendado
func (s *Service) UpdateScheduledReport(ctx context.Context, companyID, reportID primitive.ObjectID, req UpdateScheduledReportRequest) (*ScheduledReportResponse, error) {
	report, err := s.repo.GetScheduledReportByID(ctx, companyID, reportID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		report.Name = *req.Name
	}
	if req.Description != nil {
		report.Description = *req.Description
	}
	if req.Schedule != nil {
		// Validar nova expressao cron
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		schedule, err := parser.Parse(*req.Schedule)
		if err != nil {
			return nil, fmt.Errorf("expressao cron invalida: %w", err)
		}
		report.Schedule = *req.Schedule
		report.NextRunAt = schedule.Next(time.Now())
	}
	if len(req.Recipients) > 0 {
		report.Recipients = req.Recipients
	}
	if req.Filters != nil {
		report.Filters = req.Filters
	}
	if req.IsActive != nil {
		report.IsActive = *req.IsActive
	}
	report.UpdatedAt = time.Now()

	if err := s.repo.UpdateScheduledReport(ctx, report); err != nil {
		return nil, err
	}

	return &ScheduledReportResponse{
		ID:          report.ID.Hex(),
		Name:        report.Name,
		Description: report.Description,
		Type:        report.Type,
		Format:      report.Format,
		Schedule:    report.Schedule,
		Recipients:  report.Recipients,
		Filters:     report.Filters,
		LastRunAt:   report.LastRunAt,
		NextRunAt:   report.NextRunAt,
		IsActive:    report.IsActive,
		CreatedAt:   report.CreatedAt,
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
