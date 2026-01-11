package dashboard

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	repo      *Repository
	startTime time.Time
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo:      repo,
		startTime: time.Now(),
	}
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

	// Get total tasks
	totalTasks, err := s.repo.GetTotalTasks(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate MRR
	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	// ARR = MRR * 12
	arr := mrr * 12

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

	// Calculate uptime
	uptime := time.Since(s.startTime)
	uptimeStr := formatDuration(uptime)

	// System health
	systemHealth := SystemHealth{
		DatabaseStatus: "healthy",
		APIStatus:      "operational",
		CacheStatus:    "healthy",
		StorageUsed:    0,
		LastBackup:     time.Now().Add(-24 * time.Hour),
		Uptime:         uptimeStr,
	}

	return &DashboardStatsResponse{
		TotalCompanies:    totalCompanies,
		ActiveCompanies:   activeCompanies,
		InactiveCompanies: inactiveCompanies,
		TotalUsers:        totalUsers,
		ActiveUsers:       activeUsers,
		TotalTasks:        totalTasks,
		TotalRevenue:      arr,
		MRR:               mrr,
		ARR:               arr,
		NewCompaniesMonth: newCompaniesMonth,
		NewUsersMonth:     newUsersMonth,
		CompaniesByPlan:   companiesByPlan,
		CompaniesByStatus: companiesByStatus,
		RevenueByMonth:    revenueByMonth,
		TopCompanies:      topCompanies,
		SystemHealth:      systemHealth,
	}, nil
}

// GetQuickStats retrieves quick stats for dashboard cards
func (s *Service) GetQuickStats(ctx context.Context) (*QuickStatsResponse, error) {
	totalCompanies, _, _, err := s.repo.GetTotalCompanies(ctx)
	if err != nil {
		return nil, err
	}

	totalUsers, _, err := s.repo.GetTotalUsers(ctx)
	if err != nil {
		return nil, err
	}

	totalTasks, err := s.repo.GetTotalTasks(ctx)
	if err != nil {
		return nil, err
	}

	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	activeUsers, err := s.repo.GetActiveUsersLastWeek(ctx)
	if err != nil {
		return nil, err
	}

	newSignups, err := s.repo.GetNewSignupsThisWeek(ctx)
	if err != nil {
		return nil, err
	}

	return &QuickStatsResponse{
		Companies:   totalCompanies,
		Users:       totalUsers,
		Tasks:       totalTasks,
		MRR:         mrr,
		GrowthRate:  0,
		ChurnRate:   0,
		ActiveUsers: activeUsers,
		NewSignups:  newSignups,
	}, nil
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
