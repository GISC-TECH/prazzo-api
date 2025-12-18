package analytics

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetOverview(ctx context.Context) (*OverviewResponse, error) {
	return s.repo.GetOverview(ctx)
}

func (s *Service) GetUsage(ctx context.Context) ([]UsageResponse, error) {
	return s.repo.GetUsageByCompany(ctx)
}

func (s *Service) GetRevenueAnalysis(ctx context.Context) (*RevenueAnalysisResponse, error) {
	return s.repo.GetRevenueAnalysis(ctx)
}
