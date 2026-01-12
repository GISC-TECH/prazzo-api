package generators

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// PDFGenerator gera relatorios em formato PDF
type PDFGenerator struct {
	companyName string
	companyLogo string
}

// NewPDFGenerator cria um novo gerador de PDF
func NewPDFGenerator(companyName, companyLogo string) *PDFGenerator {
	return &PDFGenerator{
		companyName: companyName,
		companyLogo: companyLogo,
	}
}

// PDFConfig configuracao para geracao de PDF
type PDFConfig struct {
	Title       string
	Period      string
	StartDate   time.Time
	EndDate     time.Time
	GeneratedBy string
}

// createPDF cria um documento PDF base com cabecalho padrao
func (g *PDFGenerator) createPDF(config PDFConfig) *gofpdf.Fpdf {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)

	// Configurar cabecalho
	pdf.SetHeaderFunc(func() {
		pdf.SetFont("Arial", "B", 14)
		pdf.SetTextColor(41, 128, 185) // Azul Prazzo
		pdf.CellFormat(0, 10, "PRAZZO", "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 10)
		pdf.SetTextColor(128, 128, 128)
		pdf.CellFormat(0, 10, g.companyName, "", 1, "R", false, 0, "")

		pdf.SetDrawColor(41, 128, 185)
		pdf.Line(15, 25, 195, 25)
		pdf.Ln(5)
	})

	// Configurar rodape
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont("Arial", "I", 8)
		pdf.SetTextColor(128, 128, 128)
		pdf.CellFormat(0, 10, fmt.Sprintf("Pagina %d/{nb} - Gerado em %s", pdf.PageNo(), time.Now().Format("02/01/2006 15:04")), "", 0, "C", false, 0, "")
	})

	pdf.AliasNbPages("")
	pdf.AddPage()

	// Titulo do relatorio
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(0, 10, config.Title, "", 1, "C", false, 0, "")

	// Periodo
	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(100, 100, 100)
	pdf.CellFormat(0, 6, fmt.Sprintf("Periodo: %s a %s", config.StartDate.Format("02/01/2006"), config.EndDate.Format("02/01/2006")), "", 1, "C", false, 0, "")
	pdf.Ln(5)

	return pdf
}

// addSection adiciona uma secao ao PDF
func (g *PDFGenerator) addSection(pdf *gofpdf.Fpdf, title string) {
	pdf.Ln(5)
	pdf.SetFont("Arial", "B", 12)
	pdf.SetTextColor(41, 128, 185)
	pdf.CellFormat(0, 8, title, "", 1, "L", false, 0, "")
	pdf.SetDrawColor(200, 200, 200)
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(3)
}

// addTable adiciona uma tabela ao PDF
func (g *PDFGenerator) addTable(pdf *gofpdf.Fpdf, headers []string, widths []float64, rows [][]string) {
	// Cabecalho da tabela
	pdf.SetFont("Arial", "B", 9)
	pdf.SetFillColor(41, 128, 185)
	pdf.SetTextColor(255, 255, 255)

	for i, header := range headers {
		pdf.CellFormat(widths[i], 7, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Linhas da tabela
	pdf.SetFont("Arial", "", 8)
	pdf.SetTextColor(0, 0, 0)
	fill := false

	for _, row := range rows {
		if fill {
			pdf.SetFillColor(240, 240, 240)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		for i, cell := range row {
			pdf.CellFormat(widths[i], 6, cell, "1", 0, "L", fill, 0, "")
		}
		pdf.Ln(-1)
		fill = !fill
	}
}

// addSummaryBox adiciona uma caixa de resumo
func (g *PDFGenerator) addSummaryBox(pdf *gofpdf.Fpdf, items []SummaryItem) {
	startX := 15.0
	boxWidth := 42.0
	boxHeight := 25.0
	margin := 3.0

	pdf.SetFont("Arial", "", 9)

	for i, item := range items {
		if i > 0 && i%4 == 0 {
			pdf.Ln(boxHeight + margin)
			startX = 15.0
		}

		x := startX + float64(i%4)*(boxWidth+margin)
		y := pdf.GetY()

		// Fundo da caixa
		pdf.SetFillColor(245, 247, 250)
		pdf.Rect(x, y, boxWidth, boxHeight, "F")

		// Borda
		pdf.SetDrawColor(200, 200, 200)
		pdf.Rect(x, y, boxWidth, boxHeight, "D")

		// Label
		pdf.SetXY(x+2, y+3)
		pdf.SetTextColor(100, 100, 100)
		pdf.SetFont("Arial", "", 8)
		pdf.CellFormat(boxWidth-4, 5, item.Label, "", 0, "L", false, 0, "")

		// Valor
		pdf.SetXY(x+2, y+10)
		pdf.SetTextColor(41, 128, 185)
		pdf.SetFont("Arial", "B", 14)
		pdf.CellFormat(boxWidth-4, 10, item.Value, "", 0, "L", false, 0, "")
	}

	pdf.Ln(boxHeight + 5)
}

// SummaryItem representa um item de resumo
type SummaryItem struct {
	Label string
	Value string
}

// TasksReportData dados para relatorio de tarefas
type TasksReportData struct {
	CompanyName    string
	Period         string
	StartDate      time.Time
	EndDate        time.Time
	TotalTasks     int64
	CompletedTasks int64
	PendingTasks   int64
	OverdueTasks   int64
	CompletionRate float64
	ByPriority     []PriorityCount
	ByStatus       []StatusCount
	ByUnit         []UnitCount
	TopPerformers  []PerformerSummary
	Tasks          []TaskItem
	GeneratedBy    string
}

// PriorityCount contagem por prioridade
type PriorityCount struct {
	Priority string
	Count    int64
}

// StatusCount contagem por status
type StatusCount struct {
	Status string
	Count  int64
}

// UnitCount contagem por unidade
type UnitCount struct {
	UnitID   string
	UnitName string
	Count    int64
}

// PerformerSummary resumo de desempenho
type PerformerSummary struct {
	UserID         string
	UserName       string
	Completed      int64
	CompletionRate float64
}

// TaskItem item de tarefa
type TaskItem struct {
	Title        string
	Priority     string
	Status       string
	UnitName     string
	AssignedTo   string
	DueDate      string
	CompletedAt  string
	IsOverdue    bool
}

// GenerateTasksReport gera relatorio de tarefas em PDF
func (g *PDFGenerator) GenerateTasksReport(data TasksReportData) ([]byte, error) {
	pdf := g.createPDF(PDFConfig{
		Title:       "Relatorio de Tarefas",
		Period:      data.Period,
		StartDate:   data.StartDate,
		EndDate:     data.EndDate,
		GeneratedBy: data.GeneratedBy,
	})

	// Resumo
	g.addSection(pdf, "Resumo Geral")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Total de Tarefas", Value: fmt.Sprintf("%d", data.TotalTasks)},
		{Label: "Concluidas", Value: fmt.Sprintf("%d", data.CompletedTasks)},
		{Label: "Pendentes", Value: fmt.Sprintf("%d", data.PendingTasks)},
		{Label: "Atrasadas", Value: fmt.Sprintf("%d", data.OverdueTasks)},
	})

	// Taxa de conclusao
	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(0, 8, fmt.Sprintf("Taxa de Conclusao: %.1f%%", data.CompletionRate), "", 1, "L", false, 0, "")

	// Por Prioridade
	if len(data.ByPriority) > 0 {
		g.addSection(pdf, "Tarefas por Prioridade")
		headers := []string{"Prioridade", "Quantidade", "Percentual"}
		widths := []float64{60, 60, 60}
		var rows [][]string
		for _, p := range data.ByPriority {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(p.Count) / float64(data.TotalTasks) * 100
			}
			rows = append(rows, []string{
				translatePriority(p.Priority),
				fmt.Sprintf("%d", p.Count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Por Status
	if len(data.ByStatus) > 0 {
		g.addSection(pdf, "Tarefas por Status")
		headers := []string{"Status", "Quantidade", "Percentual"}
		widths := []float64{60, 60, 60}
		var rows [][]string
		for _, s := range data.ByStatus {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(s.Count) / float64(data.TotalTasks) * 100
			}
			rows = append(rows, []string{
				translateStatus(s.Status),
				fmt.Sprintf("%d", s.Count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Por Unidade
	if len(data.ByUnit) > 0 {
		g.addSection(pdf, "Tarefas por Unidade")
		headers := []string{"Unidade", "Quantidade", "Percentual"}
		widths := []float64{80, 50, 50}
		var rows [][]string
		for _, u := range data.ByUnit {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(u.Count) / float64(data.TotalTasks) * 100
			}
			rows = append(rows, []string{
				u.UnitName,
				fmt.Sprintf("%d", u.Count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Top Performers
	if len(data.TopPerformers) > 0 {
		g.addSection(pdf, "Melhores Desempenhos")
		headers := []string{"Colaborador", "Tarefas Concluidas", "Taxa de Conclusao"}
		widths := []float64{80, 50, 50}
		var rows [][]string
		for _, p := range data.TopPerformers {
			rows = append(rows, []string{
				p.UserName,
				fmt.Sprintf("%d", p.Completed),
				fmt.Sprintf("%.1f%%", p.CompletionRate),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Lista de Tarefas (se houver)
	if len(data.Tasks) > 0 {
		pdf.AddPage()
		g.addSection(pdf, "Detalhamento de Tarefas")
		headers := []string{"Tarefa", "Prioridade", "Status", "Unidade", "Prazo"}
		widths := []float64{60, 25, 25, 40, 30}
		var rows [][]string
		for _, t := range data.Tasks {
			status := translateStatus(t.Status)
			if t.IsOverdue {
				status = "ATRASADA"
			}
			rows = append(rows, []string{
				truncateString(t.Title, 30),
				translatePriority(t.Priority),
				status,
				truncateString(t.UnitName, 20),
				t.DueDate,
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// ExtensionsReportData dados para relatorio de prorrogacoes
type ExtensionsReportData struct {
	CompanyName     string
	Period          string
	StartDate       time.Time
	EndDate         time.Time
	TotalRequests   int64
	Approved        int64
	Rejected        int64
	Pending         int64
	ApprovalRate    float64
	AvgDaysExtended float64
	Extensions      []ExtensionItem
	GeneratedBy     string
}

// ExtensionItem item de prorrogacao
type ExtensionItem struct {
	TaskTitle    string
	RequestedBy  string
	ApprovedBy   string
	OriginalDate string
	NewDate      string
	DaysExtended int
	Status       string
	Reason       string
}

// GenerateExtensionsReport gera relatorio de prorrogacoes em PDF
func (g *PDFGenerator) GenerateExtensionsReport(data ExtensionsReportData) ([]byte, error) {
	pdf := g.createPDF(PDFConfig{
		Title:       "Relatorio de Prorrogacoes",
		Period:      data.Period,
		StartDate:   data.StartDate,
		EndDate:     data.EndDate,
		GeneratedBy: data.GeneratedBy,
	})

	// Resumo
	g.addSection(pdf, "Resumo Geral")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Total de Solicitacoes", Value: fmt.Sprintf("%d", data.TotalRequests)},
		{Label: "Aprovadas", Value: fmt.Sprintf("%d", data.Approved)},
		{Label: "Rejeitadas", Value: fmt.Sprintf("%d", data.Rejected)},
		{Label: "Pendentes", Value: fmt.Sprintf("%d", data.Pending)},
	})

	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(0, 8, fmt.Sprintf("Taxa de Aprovacao: %.1f%%", data.ApprovalRate), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Media de Dias Prorrogados: %.1f dias", data.AvgDaysExtended), "", 1, "L", false, 0, "")

	// Lista de Prorrogacoes
	if len(data.Extensions) > 0 {
		g.addSection(pdf, "Detalhamento de Prorrogacoes")
		headers := []string{"Tarefa", "Solicitante", "Status", "Data Original", "Nova Data", "Dias"}
		widths := []float64{45, 35, 25, 30, 30, 15}
		var rows [][]string
		for _, e := range data.Extensions {
			rows = append(rows, []string{
				truncateString(e.TaskTitle, 25),
				truncateString(e.RequestedBy, 18),
				translateExtensionStatus(e.Status),
				e.OriginalDate,
				e.NewDate,
				fmt.Sprintf("%d", e.DaysExtended),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// UsersReportData dados para relatorio de usuarios
type UsersReportData struct {
	CompanyName   string
	Period        string
	StartDate     time.Time
	EndDate       time.Time
	TotalUsers    int64
	ActiveUsers   int64
	InactiveUsers int64
	ByRole        map[string]int64
	Users         []UserItem
	GeneratedBy   string
}

// UserItem item de usuario
type UserItem struct {
	Name           string
	Email          string
	Role           string
	UnitName       string
	Status         string
	TasksCompleted int64
	ComplianceRate float64
}

// GenerateUsersReport gera relatorio de usuarios em PDF
func (g *PDFGenerator) GenerateUsersReport(data UsersReportData) ([]byte, error) {
	pdf := g.createPDF(PDFConfig{
		Title:       "Relatorio de Colaboradores",
		Period:      data.Period,
		StartDate:   data.StartDate,
		EndDate:     data.EndDate,
		GeneratedBy: data.GeneratedBy,
	})

	// Resumo
	g.addSection(pdf, "Resumo Geral")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Total de Colaboradores", Value: fmt.Sprintf("%d", data.TotalUsers)},
		{Label: "Ativos", Value: fmt.Sprintf("%d", data.ActiveUsers)},
		{Label: "Inativos", Value: fmt.Sprintf("%d", data.InactiveUsers)},
	})

	// Por Role
	if len(data.ByRole) > 0 {
		g.addSection(pdf, "Colaboradores por Funcao")
		headers := []string{"Funcao", "Quantidade", "Percentual"}
		widths := []float64{60, 60, 60}
		var rows [][]string
		for role, count := range data.ByRole {
			pct := float64(0)
			if data.TotalUsers > 0 {
				pct = float64(count) / float64(data.TotalUsers) * 100
			}
			rows = append(rows, []string{
				translateRole(role),
				fmt.Sprintf("%d", count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Lista de Usuarios
	if len(data.Users) > 0 {
		g.addSection(pdf, "Detalhamento de Colaboradores")
		headers := []string{"Nome", "Email", "Funcao", "Unidade", "Status", "Tarefas", "Compliance"}
		widths := []float64{35, 40, 25, 30, 18, 18, 20}
		var rows [][]string
		for _, u := range data.Users {
			rows = append(rows, []string{
				truncateString(u.Name, 18),
				truncateString(u.Email, 22),
				translateRole(u.Role),
				truncateString(u.UnitName, 15),
				translateUserStatus(u.Status),
				fmt.Sprintf("%d", u.TasksCompleted),
				fmt.Sprintf("%.0f%%", u.ComplianceRate),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// AnalyticsReportData dados para relatorio de analytics
type AnalyticsReportData struct {
	CompanyName       string
	Period            string
	StartDate         time.Time
	EndDate           time.Time
	TotalTasks        int64
	CompletedTasks    int64
	OverdueTasks      int64
	CompletionRate    float64
	AvgCompletionTime float64
	TasksByMonth      []MonthlyCount
	TasksByPriority   []PriorityCount
	TasksByUnit       []UnitCount
	TopPerformers     []PerformerSummary
	GeneratedBy       string
}

// MonthlyCount contagem mensal
type MonthlyCount struct {
	Month     string
	MonthName string
	Count     int64
	Completed int64
}

// GenerateAnalyticsReport gera relatorio de analytics em PDF
func (g *PDFGenerator) GenerateAnalyticsReport(data AnalyticsReportData) ([]byte, error) {
	pdf := g.createPDF(PDFConfig{
		Title:       "Relatorio Analitico",
		Period:      data.Period,
		StartDate:   data.StartDate,
		EndDate:     data.EndDate,
		GeneratedBy: data.GeneratedBy,
	})

	// Resumo
	g.addSection(pdf, "Indicadores Principais")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Total de Tarefas", Value: fmt.Sprintf("%d", data.TotalTasks)},
		{Label: "Concluidas", Value: fmt.Sprintf("%d", data.CompletedTasks)},
		{Label: "Atrasadas", Value: fmt.Sprintf("%d", data.OverdueTasks)},
		{Label: "Taxa de Conclusao", Value: fmt.Sprintf("%.1f%%", data.CompletionRate)},
	})

	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(0, 8, fmt.Sprintf("Tempo Medio de Conclusao: %.1f horas", data.AvgCompletionTime), "", 1, "L", false, 0, "")

	// Por Mes
	if len(data.TasksByMonth) > 0 {
		g.addSection(pdf, "Evolucao Mensal")
		headers := []string{"Mes", "Total", "Concluidas", "Taxa"}
		widths := []float64{50, 40, 40, 50}
		var rows [][]string
		for _, m := range data.TasksByMonth {
			rate := float64(0)
			if m.Count > 0 {
				rate = float64(m.Completed) / float64(m.Count) * 100
			}
			rows = append(rows, []string{
				m.MonthName,
				fmt.Sprintf("%d", m.Count),
				fmt.Sprintf("%d", m.Completed),
				fmt.Sprintf("%.1f%%", rate),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Por Prioridade
	if len(data.TasksByPriority) > 0 {
		g.addSection(pdf, "Distribuicao por Prioridade")
		headers := []string{"Prioridade", "Quantidade", "Percentual"}
		widths := []float64{60, 60, 60}
		var rows [][]string
		for _, p := range data.TasksByPriority {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(p.Count) / float64(data.TotalTasks) * 100
			}
			rows = append(rows, []string{
				translatePriority(p.Priority),
				fmt.Sprintf("%d", p.Count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Por Unidade
	if len(data.TasksByUnit) > 0 {
		g.addSection(pdf, "Distribuicao por Unidade")
		headers := []string{"Unidade", "Quantidade", "Percentual"}
		widths := []float64{80, 50, 50}
		var rows [][]string
		for _, u := range data.TasksByUnit {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(u.Count) / float64(data.TotalTasks) * 100
			}
			rows = append(rows, []string{
				u.UnitName,
				fmt.Sprintf("%d", u.Count),
				fmt.Sprintf("%.1f%%", pct),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	// Top Performers
	if len(data.TopPerformers) > 0 {
		pdf.AddPage()
		g.addSection(pdf, "Ranking de Desempenho")
		headers := []string{"Posicao", "Colaborador", "Tarefas Concluidas", "Taxa de Conclusao"}
		widths := []float64{20, 70, 45, 45}
		var rows [][]string
		for i, p := range data.TopPerformers {
			rows = append(rows, []string{
				fmt.Sprintf("%d", i+1),
				p.UserName,
				fmt.Sprintf("%d", p.Completed),
				fmt.Sprintf("%.1f%%", p.CompletionRate),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// ComplianceReportData dados para relatorio de compliance
type ComplianceReportData struct {
	CompanyName         string
	Period              string
	StartDate           time.Time
	EndDate             time.Time
	TotalTasks          int64
	OnTimeTasks         int64
	LateTasks           int64
	ComplianceRate      float64
	WithPhotoRequired   int64
	WithPhotoProvided   int64
	PhotoComplianceRate float64
	ByUnit              []UnitComplianceItem
	GeneratedBy         string
}

// UnitComplianceItem compliance por unidade
type UnitComplianceItem struct {
	UnitName       string
	TotalTasks     int64
	OnTime         int64
	Late           int64
	ComplianceRate float64
}

// GenerateComplianceReport gera relatorio de compliance em PDF
func (g *PDFGenerator) GenerateComplianceReport(data ComplianceReportData) ([]byte, error) {
	pdf := g.createPDF(PDFConfig{
		Title:       "Relatorio de Compliance",
		Period:      data.Period,
		StartDate:   data.StartDate,
		EndDate:     data.EndDate,
		GeneratedBy: data.GeneratedBy,
	})

	// Resumo
	g.addSection(pdf, "Indicadores de Compliance")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Total de Tarefas", Value: fmt.Sprintf("%d", data.TotalTasks)},
		{Label: "No Prazo", Value: fmt.Sprintf("%d", data.OnTimeTasks)},
		{Label: "Atrasadas", Value: fmt.Sprintf("%d", data.LateTasks)},
		{Label: "Taxa de Compliance", Value: fmt.Sprintf("%.1f%%", data.ComplianceRate)},
	})

	// Compliance de Fotos
	g.addSection(pdf, "Compliance de Evidencias Fotograficas")
	g.addSummaryBox(pdf, []SummaryItem{
		{Label: "Tarefas c/ Foto Obrigatoria", Value: fmt.Sprintf("%d", data.WithPhotoRequired)},
		{Label: "Fotos Fornecidas", Value: fmt.Sprintf("%d", data.WithPhotoProvided)},
		{Label: "Taxa de Compliance Fotos", Value: fmt.Sprintf("%.1f%%", data.PhotoComplianceRate)},
	})

	// Por Unidade
	if len(data.ByUnit) > 0 {
		g.addSection(pdf, "Compliance por Unidade")
		headers := []string{"Unidade", "Total", "No Prazo", "Atrasadas", "Compliance"}
		widths := []float64{60, 30, 30, 30, 30}
		var rows [][]string
		for _, u := range data.ByUnit {
			rows = append(rows, []string{
				truncateString(u.UnitName, 30),
				fmt.Sprintf("%d", u.TotalTasks),
				fmt.Sprintf("%d", u.OnTime),
				fmt.Sprintf("%d", u.Late),
				fmt.Sprintf("%.1f%%", u.ComplianceRate),
			})
		}
		g.addTable(pdf, headers, widths, rows)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// Funcoes auxiliares de traducao

func translatePriority(priority string) string {
	switch priority {
	case "low":
		return "Baixa"
	case "medium":
		return "Media"
	case "high":
		return "Alta"
	case "urgent":
		return "Urgente"
	default:
		return priority
	}
}

func translateStatus(status string) string {
	switch status {
	case "active":
		return "Ativa"
	case "completed":
		return "Concluida"
	case "cancelled":
		return "Cancelada"
	case "overdue":
		return "Atrasada"
	case "pending":
		return "Pendente"
	default:
		return status
	}
}

func translateExtensionStatus(status string) string {
	switch status {
	case "pending":
		return "Pendente"
	case "approved":
		return "Aprovada"
	case "rejected":
		return "Rejeitada"
	default:
		return status
	}
}

func translateRole(role string) string {
	switch role {
	case "employee":
		return "Colaborador"
	case "manager":
		return "Gestor"
	case "gestor":
		return "Administrador"
	case "admin":
		return "Administrador"
	default:
		return role
	}
}

func translateUserStatus(status string) string {
	switch status {
	case "active":
		return "Ativo"
	case "inactive":
		return "Inativo"
	case "suspended":
		return "Suspenso"
	default:
		return status
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
