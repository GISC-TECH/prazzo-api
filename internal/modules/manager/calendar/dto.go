package calendar

// CalendarQuery representa parâmetros de query para o calendário
type CalendarQuery struct {
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
	Month     int    `form:"month"`      // 1-12
	Year      int    `form:"year"`       // YYYY
	UnitID    string `form:"unit_id"`
}

// CalendarTaskResponse representa uma tarefa no calendário (formato que o frontend espera)
type CalendarTaskResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	DueDate        string `json:"due_date"`
	DueTime        string `json:"due_time,omitempty"`
	Status         string `json:"status"`
	Priority       string `json:"priority"`
	AssignedToID   string `json:"assigned_to_id,omitempty"`
	AssignedToName string `json:"assigned_to_name,omitempty"`
	UnitID         string `json:"unit_id"`
	UnitName       string `json:"unit_name"`
}
