package support

import "time"

// TicketListQuery represents query parameters for listing tickets
type TicketListQuery struct {
	CompanyID string `form:"company_id"`
	Status    string `form:"status"`
	Priority  string `form:"priority"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// TicketResponse represents a support ticket in list view
type TicketResponse struct {
	ID           string    `json:"id"`
	CompanyID    string    `json:"company_id"`
	CompanyName  string    `json:"company_name"`
	Subject      string    `json:"subject"`
	Status       string    `json:"status"`
	Priority     string    `json:"priority"`
	RepliesCount int       `json:"replies_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TicketDetailResponse represents detailed ticket information
type TicketDetailResponse struct {
	ID          string        `json:"id"`
	CompanyID   string        `json:"company_id"`
	CompanyName string        `json:"company_name"`
	Subject     string        `json:"subject"`
	Description string        `json:"description"`
	Status      string        `json:"status"`
	Priority    string        `json:"priority"`
	Replies     []TicketReply `json:"replies"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// TicketReply represents a reply in a ticket
type TicketReply struct {
	ID        string    `json:"id" bson:"_id"`
	UserID    string    `json:"user_id" bson:"user_id"`
	UserName  string    `json:"user_name" bson:"user_name"`
	Message   string    `json:"message" bson:"message"`
	IsAdmin   bool      `json:"is_admin" bson:"is_admin"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

// UpdateTicketRequest represents request to update a ticket
type UpdateTicketRequest struct {
	Status   *string `json:"status"`
	Priority *string `json:"priority"`
}

// ReplyTicketRequest represents request to reply to a ticket
type ReplyTicketRequest struct {
	Message string `json:"message" binding:"required"`
}

// TicketStatsResponse represents support ticket statistics
type TicketStatsResponse struct {
	TotalTickets     int64            `json:"total_tickets"`
	OpenTickets      int64            `json:"open_tickets"`
	InProgressTickets int64           `json:"in_progress_tickets"`
	ResolvedTickets  int64            `json:"resolved_tickets"`
	ClosedTickets    int64            `json:"closed_tickets"`
	ByPriority       []PriorityStat   `json:"by_priority"`
	ByCompany        []CompanyTickets `json:"by_company"`
	AvgResponseTime  string           `json:"avg_response_time"`
}

// PriorityStat represents ticket count by priority
type PriorityStat struct {
	Priority string `json:"priority"`
	Count    int64  `json:"count"`
}

// CompanyTickets represents ticket count by company
type CompanyTickets struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	OpenCount   int64  `json:"open_count"`
	TotalCount  int64  `json:"total_count"`
}
