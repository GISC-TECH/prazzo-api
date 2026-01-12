package generators

import (
	"bytes"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExcelGenerator gera relatorios em formato Excel
type ExcelGenerator struct {
	companyName string
	companyLogo string
}

// NewExcelGenerator cria um novo gerador de Excel
func NewExcelGenerator(companyName, companyLogo string) *ExcelGenerator {
	return &ExcelGenerator{
		companyName: companyName,
		companyLogo: companyLogo,
	}
}

// Estilos padrao
func (g *ExcelGenerator) getHeaderStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: "FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"2980B9"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
}

func (g *ExcelGenerator) getTitleStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  16,
			Color: "2980B9",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
}

func (g *ExcelGenerator) getSubtitleStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size:  10,
			Color: "666666",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
		},
	})
}

func (g *ExcelGenerator) getSectionStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: "2980B9",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"E8F4FC"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})
}

func (g *ExcelGenerator) getDataStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Vertical: "center",
		},
	})
}

func (g *ExcelGenerator) getAlternateStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"F5F5F5"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Vertical: "center",
		},
	})
}

func (g *ExcelGenerator) getSummaryLabelStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 10,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"F0F0F0"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
	})
}

func (g *ExcelGenerator) getSummaryValueStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: "2980B9",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"F0F0F0"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
		},
	})
}

func (g *ExcelGenerator) getPercentStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		NumFmt: 10, // 0.00%
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
		},
	})
}

// setupSheet configura uma planilha com cabecalho padrao
func (g *ExcelGenerator) setupSheet(f *excelize.File, sheetName, title, period string, startDate, endDate time.Time) error {
	// Titulo
	titleStyle, _ := g.getTitleStyle(f)
	f.MergeCell(sheetName, "A1", "F1")
	f.SetCellValue(sheetName, "A1", title)
	f.SetCellStyle(sheetName, "A1", "F1", titleStyle)
	f.SetRowHeight(sheetName, 1, 30)

	// Subtitulo com empresa e periodo
	subtitleStyle, _ := g.getSubtitleStyle(f)
	f.MergeCell(sheetName, "A2", "F2")
	f.SetCellValue(sheetName, "A2", fmt.Sprintf("%s | Periodo: %s a %s", g.companyName, startDate.Format("02/01/2006"), endDate.Format("02/01/2006")))
	f.SetCellStyle(sheetName, "A2", "F2", subtitleStyle)

	// Data de geracao
	f.MergeCell(sheetName, "A3", "F3")
	f.SetCellValue(sheetName, "A3", fmt.Sprintf("Gerado em: %s", time.Now().Format("02/01/2006 15:04")))
	f.SetCellStyle(sheetName, "A3", "F3", subtitleStyle)

	return nil
}

// GenerateTasksReport gera relatorio de tarefas em Excel
func (g *ExcelGenerator) GenerateTasksReport(data TasksReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	// Planilha Resumo
	sheetName := "Resumo"
	f.SetSheetName("Sheet1", sheetName)
	g.setupSheet(f, sheetName, "Relatorio de Tarefas", data.Period, data.StartDate, data.EndDate)

	headerStyle, _ := g.getHeaderStyle(f)
	dataStyle, _ := g.getDataStyle(f)
	altStyle, _ := g.getAlternateStyle(f)
	sectionStyle, _ := g.getSectionStyle(f)
	labelStyle, _ := g.getSummaryLabelStyle(f)
	valueStyle, _ := g.getSummaryValueStyle(f)

	// Resumo Geral
	row := 5
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Resumo Geral")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	summaryData := [][]interface{}{
		{"Total de Tarefas:", data.TotalTasks},
		{"Concluidas:", data.CompletedTasks},
		{"Pendentes:", data.PendingTasks},
		{"Atrasadas:", data.OverdueTasks},
		{"Taxa de Conclusao:", fmt.Sprintf("%.1f%%", data.CompletionRate)},
	}

	for _, item := range summaryData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Por Prioridade
	if len(data.ByPriority) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Tarefas por Prioridade")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Prioridade", "Quantidade", "Percentual"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, p := range data.ByPriority {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(p.Count) / float64(data.TotalTasks) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), translatePriority(p.Priority))
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), p.Count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", pct))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
		}
	}

	// Por Status
	if len(data.ByStatus) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Tarefas por Status")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Status", "Quantidade", "Percentual"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, s := range data.ByStatus {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(s.Count) / float64(data.TotalTasks) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), translateStatus(s.Status))
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), s.Count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", pct))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
		}
	}

	// Por Unidade
	if len(data.ByUnit) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Tarefas por Unidade")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Unidade", "Quantidade", "Percentual"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, u := range data.ByUnit {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(u.Count) / float64(data.TotalTasks) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), u.UnitName)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), u.Count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", pct))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
		}
	}

	// Top Performers
	if len(data.TopPerformers) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Melhores Desempenhos")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Colaborador", "Tarefas Concluidas", "Taxa de Conclusao"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, p := range data.TopPerformers {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), p.UserName)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), p.Completed)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", p.CompletionRate))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
		}
	}

	// Ajustar largura das colunas
	f.SetColWidth(sheetName, "A", "A", 30)
	f.SetColWidth(sheetName, "B", "B", 20)
	f.SetColWidth(sheetName, "C", "C", 15)

	// Planilha de Detalhes
	if len(data.Tasks) > 0 {
		detailSheet := "Detalhes"
		f.NewSheet(detailSheet)
		g.setupSheet(f, detailSheet, "Detalhamento de Tarefas", data.Period, data.StartDate, data.EndDate)

		row = 5
		headers := []string{"Tarefa", "Prioridade", "Status", "Unidade", "Responsavel", "Prazo", "Concluida em"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(detailSheet, cell, header)
			f.SetCellStyle(detailSheet, cell, cell, headerStyle)
		}
		row++

		for i, t := range data.Tasks {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			status := translateStatus(t.Status)
			if t.IsOverdue {
				status = "ATRASADA"
			}
			f.SetCellValue(detailSheet, fmt.Sprintf("A%d", row), t.Title)
			f.SetCellValue(detailSheet, fmt.Sprintf("B%d", row), translatePriority(t.Priority))
			f.SetCellValue(detailSheet, fmt.Sprintf("C%d", row), status)
			f.SetCellValue(detailSheet, fmt.Sprintf("D%d", row), t.UnitName)
			f.SetCellValue(detailSheet, fmt.Sprintf("E%d", row), t.AssignedTo)
			f.SetCellValue(detailSheet, fmt.Sprintf("F%d", row), t.DueDate)
			f.SetCellValue(detailSheet, fmt.Sprintf("G%d", row), t.CompletedAt)
			f.SetCellStyle(detailSheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), style)
			row++
		}

		f.SetColWidth(detailSheet, "A", "A", 40)
		f.SetColWidth(detailSheet, "B", "B", 12)
		f.SetColWidth(detailSheet, "C", "C", 12)
		f.SetColWidth(detailSheet, "D", "D", 25)
		f.SetColWidth(detailSheet, "E", "E", 25)
		f.SetColWidth(detailSheet, "F", "G", 15)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar Excel: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateExtensionsReport gera relatorio de prorrogacoes em Excel
func (g *ExcelGenerator) GenerateExtensionsReport(data ExtensionsReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Prorrogacoes"
	f.SetSheetName("Sheet1", sheetName)
	g.setupSheet(f, sheetName, "Relatorio de Prorrogacoes", data.Period, data.StartDate, data.EndDate)

	headerStyle, _ := g.getHeaderStyle(f)
	dataStyle, _ := g.getDataStyle(f)
	altStyle, _ := g.getAlternateStyle(f)
	sectionStyle, _ := g.getSectionStyle(f)
	labelStyle, _ := g.getSummaryLabelStyle(f)
	valueStyle, _ := g.getSummaryValueStyle(f)

	// Resumo
	row := 5
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Resumo Geral")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	summaryData := [][]interface{}{
		{"Total de Solicitacoes:", data.TotalRequests},
		{"Aprovadas:", data.Approved},
		{"Rejeitadas:", data.Rejected},
		{"Pendentes:", data.Pending},
		{"Taxa de Aprovacao:", fmt.Sprintf("%.1f%%", data.ApprovalRate)},
		{"Media de Dias Prorrogados:", fmt.Sprintf("%.1f dias", data.AvgDaysExtended)},
	}

	for _, item := range summaryData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Detalhes
	if len(data.Extensions) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Detalhamento de Prorrogacoes")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), sectionStyle)
		row++

		headers := []string{"Tarefa", "Solicitante", "Aprovador", "Data Original", "Nova Data", "Dias", "Status", "Motivo"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, e := range data.Extensions {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), e.TaskTitle)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), e.RequestedBy)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), e.ApprovedBy)
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), e.OriginalDate)
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), e.NewDate)
			f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), e.DaysExtended)
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), translateExtensionStatus(e.Status))
			f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), e.Reason)
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), style)
			row++
		}

		f.SetColWidth(sheetName, "A", "A", 35)
		f.SetColWidth(sheetName, "B", "C", 20)
		f.SetColWidth(sheetName, "D", "E", 15)
		f.SetColWidth(sheetName, "F", "F", 8)
		f.SetColWidth(sheetName, "G", "G", 12)
		f.SetColWidth(sheetName, "H", "H", 40)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar Excel: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateUsersReport gera relatorio de usuarios em Excel
func (g *ExcelGenerator) GenerateUsersReport(data UsersReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Colaboradores"
	f.SetSheetName("Sheet1", sheetName)
	g.setupSheet(f, sheetName, "Relatorio de Colaboradores", data.Period, data.StartDate, data.EndDate)

	headerStyle, _ := g.getHeaderStyle(f)
	dataStyle, _ := g.getDataStyle(f)
	altStyle, _ := g.getAlternateStyle(f)
	sectionStyle, _ := g.getSectionStyle(f)
	labelStyle, _ := g.getSummaryLabelStyle(f)
	valueStyle, _ := g.getSummaryValueStyle(f)

	// Resumo
	row := 5
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Resumo Geral")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	summaryData := [][]interface{}{
		{"Total de Colaboradores:", data.TotalUsers},
		{"Ativos:", data.ActiveUsers},
		{"Inativos:", data.InactiveUsers},
	}

	for _, item := range summaryData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Por Role
	if len(data.ByRole) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Colaboradores por Funcao")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Funcao", "Quantidade", "Percentual"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		i := 0
		for role, count := range data.ByRole {
			pct := float64(0)
			if data.TotalUsers > 0 {
				pct = float64(count) / float64(data.TotalUsers) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), translateRole(role))
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", pct))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
			i++
		}
	}

	// Detalhes
	if len(data.Users) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Detalhamento de Colaboradores")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), sectionStyle)
		row++

		headers := []string{"Nome", "Email", "Funcao", "Unidade", "Status", "Tarefas Concluidas", "Compliance"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, u := range data.Users {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), u.Name)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), u.Email)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), translateRole(u.Role))
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), u.UnitName)
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), translateUserStatus(u.Status))
			f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), u.TasksCompleted)
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("%.0f%%", u.ComplianceRate))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), style)
			row++
		}

		f.SetColWidth(sheetName, "A", "A", 25)
		f.SetColWidth(sheetName, "B", "B", 30)
		f.SetColWidth(sheetName, "C", "C", 15)
		f.SetColWidth(sheetName, "D", "D", 20)
		f.SetColWidth(sheetName, "E", "E", 12)
		f.SetColWidth(sheetName, "F", "G", 18)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar Excel: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateAnalyticsReport gera relatorio de analytics em Excel
func (g *ExcelGenerator) GenerateAnalyticsReport(data AnalyticsReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Analytics"
	f.SetSheetName("Sheet1", sheetName)
	g.setupSheet(f, sheetName, "Relatorio Analitico", data.Period, data.StartDate, data.EndDate)

	headerStyle, _ := g.getHeaderStyle(f)
	dataStyle, _ := g.getDataStyle(f)
	altStyle, _ := g.getAlternateStyle(f)
	sectionStyle, _ := g.getSectionStyle(f)
	labelStyle, _ := g.getSummaryLabelStyle(f)
	valueStyle, _ := g.getSummaryValueStyle(f)

	// Resumo
	row := 5
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Indicadores Principais")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	summaryData := [][]interface{}{
		{"Total de Tarefas:", data.TotalTasks},
		{"Concluidas:", data.CompletedTasks},
		{"Atrasadas:", data.OverdueTasks},
		{"Taxa de Conclusao:", fmt.Sprintf("%.1f%%", data.CompletionRate)},
		{"Tempo Medio de Conclusao:", fmt.Sprintf("%.1f horas", data.AvgCompletionTime)},
	}

	for _, item := range summaryData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Evolucao Mensal
	if len(data.TasksByMonth) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Evolucao Mensal")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), sectionStyle)
		row++

		headers := []string{"Mes", "Total", "Concluidas", "Taxa"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		chartStartRow := row
		for i, m := range data.TasksByMonth {
			rate := float64(0)
			if m.Count > 0 {
				rate = float64(m.Completed) / float64(m.Count) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), m.MonthName)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), m.Count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), m.Completed)
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), fmt.Sprintf("%.1f%%", rate))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), style)
			row++
		}
		chartEndRow := row - 1

		// Adicionar grafico de barras
		if err := f.AddChart(sheetName, fmt.Sprintf("F%d", chartStartRow-1), &excelize.Chart{
			Type: excelize.Bar,
			Series: []excelize.ChartSeries{
				{
					Name:       "Total",
					Categories: fmt.Sprintf("%s!$A$%d:$A$%d", sheetName, chartStartRow, chartEndRow),
					Values:     fmt.Sprintf("%s!$B$%d:$B$%d", sheetName, chartStartRow, chartEndRow),
				},
				{
					Name:       "Concluidas",
					Categories: fmt.Sprintf("%s!$A$%d:$A$%d", sheetName, chartStartRow, chartEndRow),
					Values:     fmt.Sprintf("%s!$C$%d:$C$%d", sheetName, chartStartRow, chartEndRow),
				},
			},
			Title: []excelize.RichTextRun{
				{Text: "Evolucao Mensal de Tarefas"},
			},
			Dimension: excelize.ChartDimension{
				Width:  400,
				Height: 250,
			},
		}); err != nil {
			// Log error but continue
		}
	}

	// Por Prioridade
	if len(data.TasksByPriority) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Distribuicao por Prioridade")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), sectionStyle)
		row++

		headers := []string{"Prioridade", "Quantidade", "Percentual"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, p := range data.TasksByPriority {
			pct := float64(0)
			if data.TotalTasks > 0 {
				pct = float64(p.Count) / float64(data.TotalTasks) * 100
			}
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), translatePriority(p.Priority))
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), p.Count)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("%.1f%%", pct))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), style)
			row++
		}
	}

	// Top Performers
	if len(data.TopPerformers) > 0 {
		performerSheet := "Top Performers"
		f.NewSheet(performerSheet)
		g.setupSheet(f, performerSheet, "Ranking de Desempenho", data.Period, data.StartDate, data.EndDate)

		pRow := 5
		headers := []string{"Posicao", "Colaborador", "Tarefas Concluidas", "Taxa de Conclusao"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), pRow)
			f.SetCellValue(performerSheet, cell, header)
			f.SetCellStyle(performerSheet, cell, cell, headerStyle)
		}
		pRow++

		for i, p := range data.TopPerformers {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(performerSheet, fmt.Sprintf("A%d", pRow), i+1)
			f.SetCellValue(performerSheet, fmt.Sprintf("B%d", pRow), p.UserName)
			f.SetCellValue(performerSheet, fmt.Sprintf("C%d", pRow), p.Completed)
			f.SetCellValue(performerSheet, fmt.Sprintf("D%d", pRow), fmt.Sprintf("%.1f%%", p.CompletionRate))
			f.SetCellStyle(performerSheet, fmt.Sprintf("A%d", pRow), fmt.Sprintf("D%d", pRow), style)
			pRow++
		}

		f.SetColWidth(performerSheet, "A", "A", 10)
		f.SetColWidth(performerSheet, "B", "B", 30)
		f.SetColWidth(performerSheet, "C", "D", 20)
	}

	f.SetColWidth(sheetName, "A", "A", 30)
	f.SetColWidth(sheetName, "B", "D", 15)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar Excel: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateComplianceReport gera relatorio de compliance em Excel
func (g *ExcelGenerator) GenerateComplianceReport(data ComplianceReportData) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Compliance"
	f.SetSheetName("Sheet1", sheetName)
	g.setupSheet(f, sheetName, "Relatorio de Compliance", data.Period, data.StartDate, data.EndDate)

	headerStyle, _ := g.getHeaderStyle(f)
	dataStyle, _ := g.getDataStyle(f)
	altStyle, _ := g.getAlternateStyle(f)
	sectionStyle, _ := g.getSectionStyle(f)
	labelStyle, _ := g.getSummaryLabelStyle(f)
	valueStyle, _ := g.getSummaryValueStyle(f)

	// Resumo Compliance
	row := 5
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Indicadores de Compliance")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	summaryData := [][]interface{}{
		{"Total de Tarefas:", data.TotalTasks},
		{"No Prazo:", data.OnTimeTasks},
		{"Atrasadas:", data.LateTasks},
		{"Taxa de Compliance:", fmt.Sprintf("%.1f%%", data.ComplianceRate)},
	}

	for _, item := range summaryData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Compliance Fotos
	row += 2
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row))
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Compliance de Evidencias Fotograficas")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), sectionStyle)
	row++

	photoData := [][]interface{}{
		{"Tarefas c/ Foto Obrigatoria:", data.WithPhotoRequired},
		{"Fotos Fornecidas:", data.WithPhotoProvided},
		{"Taxa de Compliance Fotos:", fmt.Sprintf("%.1f%%", data.PhotoComplianceRate)},
	}

	for _, item := range photoData {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item[0])
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item[1])
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), valueStyle)
		row++
	}

	// Por Unidade
	if len(data.ByUnit) > 0 {
		row += 2
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row))
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Compliance por Unidade")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), sectionStyle)
		row++

		headers := []string{"Unidade", "Total", "No Prazo", "Atrasadas", "Compliance"}
		for col, header := range headers {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), row)
			f.SetCellValue(sheetName, cell, header)
			f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		row++

		for i, u := range data.ByUnit {
			style := dataStyle
			if i%2 == 1 {
				style = altStyle
			}
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), u.UnitName)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), u.TotalTasks)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), u.OnTime)
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), u.Late)
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), fmt.Sprintf("%.1f%%", u.ComplianceRate))
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), style)
			row++
		}

		f.SetColWidth(sheetName, "A", "A", 30)
		f.SetColWidth(sheetName, "B", "E", 15)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("erro ao gerar Excel: %w", err)
	}

	return buf.Bytes(), nil
}
