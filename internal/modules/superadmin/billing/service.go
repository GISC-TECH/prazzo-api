package billing

import (
	"context"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetBillingOverview retrieves global billing overview
func (s *Service) GetBillingOverview(ctx context.Context) (*BillingOverviewResponse, error) {
	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	activeSubscriptions, err := s.repo.CountActiveSubscriptions(ctx)
	if err != nil {
		return nil, err
	}

	revenueByPlan, err := s.repo.GetRevenueByPlan(ctx)
	if err != nil {
		return nil, err
	}

	revenueByMonth, err := s.repo.GetRevenueByMonth(ctx)
	if err != nil {
		return nil, err
	}

	topPayingCompanies, err := s.repo.GetTopPayingCompanies(ctx)
	if err != nil {
		return nil, err
	}

	return &BillingOverviewResponse{
		TotalMRR:           mrr,
		TotalARR:           mrr * 12,
		ActiveSubscriptions: activeSubscriptions,
		PendingPayments:    0,
		OverduePayments:    0,
		RevenueByMonth:     revenueByMonth,
		RevenueByPlan:      revenueByPlan,
		TopPayingCompanies: topPayingCompanies,
	}, nil
}
