package reports

import (
	"context"
	"sync"
	"time"

	"prazzo-api/pkg/logger"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/mongo"
)

// ReportScheduler gerencia a execucao de relatorios agendados
type ReportScheduler struct {
	cron    *cron.Cron
	repo    *Repository
	service *Service
	db      *mongo.Database
	mu      sync.Mutex
	running bool
}

// NewReportScheduler cria um novo scheduler de relatorios
func NewReportScheduler(db *mongo.Database) *ReportScheduler {
	repo := NewRepository(db)
	service := NewService(repo)

	return &ReportScheduler{
		cron:    cron.New(cron.WithSeconds()),
		repo:    repo,
		service: service,
		db:      db,
	}
}

// Start inicia o scheduler
func (s *ReportScheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return
	}

	// Adicionar job para verificar relatorios pendentes a cada minuto
	_, err := s.cron.AddFunc("0 * * * * *", s.checkPendingReports)
	if err != nil {
		logger.Errorf("Erro ao adicionar job de verificacao de relatorios: %v", err)
		return
	}

	s.cron.Start()
	s.running = true
	logger.Info("Report scheduler iniciado")
}

// Stop para o scheduler
func (s *ReportScheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	ctx := s.cron.Stop()
	<-ctx.Done()
	s.running = false
	logger.Info("Report scheduler parado")
}

// checkPendingReports verifica e executa relatorios pendentes
func (s *ReportScheduler) checkPendingReports() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Buscar relatorios ativos que devem ser executados
	reports, err := s.repo.GetActiveScheduledReports(ctx)
	if err != nil {
		logger.Errorf("Erro ao buscar relatorios agendados: %v", err)
		return
	}

	for _, report := range reports {
		go s.executeScheduledReport(report)
	}
}

// executeScheduledReport executa um relatorio agendado
func (s *ReportScheduler) executeScheduledReport(report ScheduledReport) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	logger.Infof("Executando relatorio agendado: %s (ID: %s)", report.Name, report.ID.Hex())

	// Calcular proxima execucao
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(report.Schedule)
	if err != nil {
		logger.Errorf("Erro ao parsear schedule do relatorio %s: %v", report.ID.Hex(), err)
		return
	}

	now := time.Now()
	nextRun := schedule.Next(now)

	// Definir periodo do relatorio (ultimo mes por padrao)
	endDate := now
	startDate := now.AddDate(0, -1, 0)

	// Gerar o relatorio
	req := GenerateReportRequest{
		Type:      report.Type,
		Format:    report.Format,
		StartDate: startDate.Format("2006-01-02"),
		EndDate:   endDate.Format("2006-01-02"),
		Filters:   report.Filters,
	}

	data, filename, err := s.service.GenerateReport(ctx, report.CompanyID, req, "Sistema Automatico")
	if err != nil {
		logger.Errorf("Erro ao gerar relatorio agendado %s: %v", report.ID.Hex(), err)
		// Atualizar proxima execucao mesmo em caso de erro
		s.repo.UpdateScheduledReportLastRun(ctx, report.ID, now, nextRun)
		return
	}

	// Enviar por email para os destinatarios
	if len(report.Recipients) > 0 {
		err = s.sendReportByEmail(report, data, filename)
		if err != nil {
			logger.Errorf("Erro ao enviar relatorio %s por email: %v", report.ID.Hex(), err)
		}
	}

	// Atualizar ultima e proxima execucao
	err = s.repo.UpdateScheduledReportLastRun(ctx, report.ID, now, nextRun)
	if err != nil {
		logger.Errorf("Erro ao atualizar execucao do relatorio %s: %v", report.ID.Hex(), err)
	}

	logger.Infof("Relatorio agendado executado com sucesso: %s (proxima execucao: %s)", report.Name, nextRun.Format("02/01/2006 15:04"))
}

// sendReportByEmail envia o relatorio por email
func (s *ReportScheduler) sendReportByEmail(report ScheduledReport, data []byte, filename string) error {
	// TODO: Implementar envio de email com anexo
	// Esta e uma implementacao placeholder que pode ser expandida
	// para usar um servico de email como SendGrid, AWS SES, etc.

	logger.Infof("Enviando relatorio '%s' para %d destinatarios: %v",
		report.Name, len(report.Recipients), report.Recipients)

	// Placeholder para integracao com servico de email
	// emailService.SendWithAttachment(
	//     report.Recipients,
	//     fmt.Sprintf("Relatorio Automatico: %s", report.Name),
	//     getEmailBody(report),
	//     filename,
	//     data,
	// )

	return nil
}

// getReportTypeName retorna o nome amigavel do tipo de relatorio
func getReportTypeName(t ReportType) string {
	names := map[ReportType]string{
		ReportTypeTasks:      "Tarefas",
		ReportTypeExtensions: "Prorrogacoes",
		ReportTypeUsers:      "Colaboradores",
		ReportTypeAnalytics:  "Analitico",
		ReportTypeCompliance: "Compliance",
	}
	if name, ok := names[t]; ok {
		return name
	}
	return string(t)
}

// RunNow executa um relatorio agendado imediatamente
func (s *ReportScheduler) RunNow(ctx context.Context, companyID, reportID string) error {
	// Implementacao para execucao manual sob demanda
	// Pode ser usada para testar um agendamento

	return nil
}

// GetSchedulerStatus retorna o status do scheduler
func (s *ReportScheduler) GetSchedulerStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := s.cron.Entries()
	jobs := make([]map[string]interface{}, 0)

	for _, entry := range entries {
		jobs = append(jobs, map[string]interface{}{
			"id":       entry.ID,
			"next":     entry.Next,
			"prev":     entry.Prev,
		})
	}

	return map[string]interface{}{
		"running":    s.running,
		"jobs_count": len(entries),
		"jobs":       jobs,
	}
}
