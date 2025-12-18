package billing

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetInvoices(ctx context.Context, query InvoiceListQuery) ([]InvoiceResponse, int64, error) {
	invoices, total, err := s.repo.GetInvoices(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []InvoiceResponse
	for _, invoice := range invoices {
		companyName := ""
		company, err := s.repo.GetCompanyByID(ctx, invoice.CompanyID)
		if err == nil {
			companyName = company.Name
		}

		response = append(response, InvoiceResponse{
			ID:            invoice.ID.Hex(),
			CompanyID:     invoice.CompanyID.Hex(),
			CompanyName:   companyName,
			InvoiceNumber: invoice.InvoiceNumber,
			Amount:        invoice.Total,
			Status:        invoice.Status,
			DueDate:       invoice.DueDate,
			PaidAt:        invoice.PaidAt,
			CreatedAt:     invoice.CreatedAt,
		})
	}

	return response, total, nil
}

func (s *Service) GetInvoiceDetail(ctx context.Context, id primitive.ObjectID) (*InvoiceDetailResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, id)
	if err != nil {
		return nil, err
	}

	companyName := ""
	company, err := s.repo.GetCompanyByID(ctx, invoice.CompanyID)
	if err == nil {
		companyName = company.Name
	}

	return &InvoiceDetailResponse{
		ID:            invoice.ID.Hex(),
		CompanyID:     invoice.CompanyID.Hex(),
		CompanyName:   companyName,
		InvoiceNumber: invoice.InvoiceNumber,
		Amount:        invoice.Amount,
		Tax:           invoice.Tax,
		Total:         invoice.Total,
		Status:        invoice.Status,
		Items:         invoice.Items,
		DueDate:       invoice.DueDate,
		PaidAt:        invoice.PaidAt,
		PaymentMethod: invoice.PaymentMethod,
		Notes:         invoice.Notes,
		CreatedAt:     invoice.CreatedAt,
	}, nil
}

func (s *Service) SendInvoice(ctx context.Context, id primitive.ObjectID) error {
	// Mock implementation - would send email
	_, err := s.repo.GetInvoiceByID(ctx, id)
	return err
}

func (s *Service) GetBillingStats(ctx context.Context) (*BillingStatsResponse, error) {
	return s.repo.GetBillingStats(ctx)
}
