package support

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

func (s *Service) GetTickets(ctx context.Context, companyID primitive.ObjectID, query TicketListQuery) ([]TicketResponse, int64, error) {
	tickets, total, err := s.repo.GetTickets(ctx, companyID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []TicketResponse
	for _, ticket := range tickets {
		companyName := ""
		company, err := s.repo.GetCompanyByID(ctx, ticket.CompanyID)
		if err == nil {
			companyName = company.Name
		}

		response = append(response, TicketResponse{
			ID:           ticket.ID.Hex(),
			CompanyID:    ticket.CompanyID.Hex(),
			CompanyName:  companyName,
			Subject:      ticket.Subject,
			Status:       ticket.Status,
			Priority:     ticket.Priority,
			RepliesCount: len(ticket.Replies),
			CreatedAt:    ticket.CreatedAt,
			UpdatedAt:    ticket.UpdatedAt,
		})
	}

	return response, total, nil
}

func (s *Service) GetTicketDetail(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID) (*TicketDetailResponse, error) {
	ticket, err := s.repo.GetTicketByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	companyName := ""
	company, err := s.repo.GetCompanyByID(ctx, ticket.CompanyID)
	if err == nil {
		companyName = company.Name
	}

	return &TicketDetailResponse{
		ID:          ticket.ID.Hex(),
		CompanyID:   ticket.CompanyID.Hex(),
		CompanyName: companyName,
		Subject:     ticket.Subject,
		Description: ticket.Description,
		Status:      ticket.Status,
		Priority:    ticket.Priority,
		Replies:     ticket.Replies,
		CreatedAt:   ticket.CreatedAt,
		UpdatedAt:   ticket.UpdatedAt,
	}, nil
}

func (s *Service) CreateTicket(ctx context.Context, companyID primitive.ObjectID, req CreateTicketRequest) (*CreateTicketResponse, error) {
	now := time.Now()
	ticket := &SupportTicket{
		CompanyID:   companyID,
		Subject:     req.Subject,
		Description: req.Description,
		Status:      "open",
		Priority:    req.Priority,
		Replies:     []TicketReply{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateTicket(ctx, ticket); err != nil {
		return nil, err
	}

	return &CreateTicketResponse{ID: ticket.ID.Hex()}, nil
}

func (s *Service) UpdateTicket(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID, req UpdateTicketRequest) error {
	return s.repo.UpdateTicket(ctx, id, companyID, req)
}

func (s *Service) ReplyTicket(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID, userID primitive.ObjectID, userName string, req ReplyTicketRequest) error {
	reply := TicketReply{
		ID:        primitive.NewObjectID().Hex(),
		UserID:    userID.Hex(),
		UserName:  userName,
		Message:   req.Message,
		IsAdmin:   false, // Gestor is not superadmin
		CreatedAt: time.Now(),
	}

	return s.repo.AddReply(ctx, id, companyID, reply)
}
