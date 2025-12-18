package companies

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

// GetCompanies retrieves companies with filters and pagination
func (s *Service) GetCompanies(ctx context.Context, query CompanyListQuery) ([]CompanyResponse, int64, error) {
	companies, total, err := s.repo.GetCompanies(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []CompanyResponse
	for _, company := range companies {
		// Get counts
		usersCount, _ := s.repo.CountUsersByCompany(ctx, company.ID)
		unitsCount, _ := s.repo.CountUnitsByCompany(ctx, company.ID)

		response = append(response, CompanyResponse{
			ID:           company.ID.Hex(),
			Name:         company.Name,
			CNPJ:         company.CNPJ,
			Email:        company.Email,
			Phone:        company.Phone,
			Plan:         company.Plan,
			Status:       company.Status,
			MonthlyPrice: company.MonthlyPrice,
			UsersCount:   usersCount,
			UnitsCount:   unitsCount,
			CreatedAt:    company.CreatedAt,
		})
	}

	return response, total, nil
}

// GetCompanyDetail retrieves detailed company information
func (s *Service) GetCompanyDetail(ctx context.Context, id primitive.ObjectID) (*CompanyDetailResponse, error) {
	company, err := s.repo.GetCompanyByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Get counts
	usersCount, _ := s.repo.CountUsersByCompany(ctx, company.ID)
	unitsCount, _ := s.repo.CountUnitsByCompany(ctx, company.ID)
	tasksCount, _ := s.repo.CountTasksByCompany(ctx, company.ID)
	storageBytes, _ := s.repo.CalculateStorageByCompany(ctx, company.ID)

	// Convert storage from bytes to MB
	storageMB := storageBytes / (1024 * 1024)

	// Build usage
	usage := CompanyUsage{
		CurrentUsers:   int(usersCount),
		CurrentUnits:   int(unitsCount),
		CurrentTasks:   int(tasksCount),
		CurrentStorage: storageMB,
	}

	return &CompanyDetailResponse{
		ID:                company.ID.Hex(),
		Name:              company.Name,
		CNPJ:              company.CNPJ,
		Email:             company.Email,
		Phone:             company.Phone,
		Address:           company.Address,
		Plan:              company.Plan,
		Status:            company.Status,
		MonthlyPrice:      company.MonthlyPrice,
		BillingDay:        company.BillingDay,
		SubscriptionStart: company.SubscriptionStart,
		SubscriptionEnd:   company.SubscriptionEnd,
		Limits:            company.Limits,
		Usage:             usage,
		UsersCount:        usersCount,
		UnitsCount:        unitsCount,
		TasksCount:        tasksCount,
		PaymentMethod:     company.PaymentMethod,
		BillingContact:    company.BillingContact,
		Features:          company.Features,
		CreatedAt:         company.CreatedAt,
		UpdatedAt:         company.UpdatedAt,
	}, nil
}

// CreateCompany creates a new company
func (s *Service) CreateCompany(ctx context.Context, req CreateCompanyRequest) (*CompanyResponse, error) {
	company, err := s.repo.CreateCompany(ctx, req)
	if err != nil {
		return nil, err
	}

	return &CompanyResponse{
		ID:           company.ID.Hex(),
		Name:         company.Name,
		CNPJ:         company.CNPJ,
		Email:        company.Email,
		Phone:        company.Phone,
		Plan:         company.Plan,
		Status:       company.Status,
		MonthlyPrice: company.MonthlyPrice,
		UsersCount:   0,
		UnitsCount:   0,
		CreatedAt:    company.CreatedAt,
	}, nil
}

// UpdateCompany updates a company
func (s *Service) UpdateCompany(ctx context.Context, id primitive.ObjectID, req UpdateCompanyRequest) error {
	return s.repo.UpdateCompany(ctx, id, req)
}

// DeleteCompany soft deletes a company
func (s *Service) DeleteCompany(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.DeleteCompany(ctx, id)
}
