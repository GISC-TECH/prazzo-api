package dashboard

import (
	"context"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetDashboardStats retrieves comprehensive SaaS-level statistics
func (s *Service) GetDashboardStats(ctx context.Context) (*DashboardStatsResponse, error) {
	// Get company statistics
	totalCompanies, activeCompanies, inactiveCompanies, err := s.repo.GetTotalCompanies(ctx)
	if err != nil {
		return nil, err
	}

	// Get user statistics
	totalUsers, activeUsers, err := s.repo.GetTotalUsers(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate MRR
	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	// Total revenue (MRR * 12 for ARR estimate)
	totalRevenue := mrr * 12

	// Get new companies this month
	newCompaniesMonth, err := s.repo.GetNewCompaniesThisMonth(ctx)
	if err != nil {
		return nil, err
	}

	// Get new users this month
	newUsersMonth, err := s.repo.GetNewUsersThisMonth(ctx)
	if err != nil {
		return nil, err
	}

	// Get companies by plan
	companiesByPlan, err := s.repo.GetCompaniesByPlan(ctx)
	if err != nil {
		return nil, err
	}

	// Get companies by status
	companiesByStatus, err := s.repo.GetCompaniesByStatus(ctx)
	if err != nil {
		return nil, err
	}

	// Get revenue by month
	revenueByMonth, err := s.repo.GetRevenueByMonth(ctx)
	if err != nil {
		return nil, err
	}

	// Get top companies
	topCompanies, err := s.repo.GetTopCompanies(ctx)
	if err != nil {
		return nil, err
	}

	// System health (mock for now)
	systemHealth := SystemHealth{
		DatabaseStatus: "healthy",
		APIStatus:      "operational",
		StorageUsed:    1024, // MB
		LastBackup:     time.Now().Add(-24 * time.Hour),
	}

	return &DashboardStatsResponse{
		TotalCompanies:    totalCompanies,
		ActiveCompanies:   activeCompanies,
		InactiveCompanies: inactiveCompanies,
		TotalUsers:        totalUsers,
		ActiveUsers:       activeUsers,
		TotalRevenue:      totalRevenue,
		MRR:               mrr,
		NewCompaniesMonth: newCompaniesMonth,
		NewUsersMonth:     newUsersMonth,
		CompaniesByPlan:   companiesByPlan,
		CompaniesByStatus: companiesByStatus,
		RevenueByMonth:    revenueByMonth,
		TopCompanies:      topCompanies,
		SystemHealth:      systemHealth,
	}, nil
}
