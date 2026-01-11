package analytics

import (
	"context"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetAnalyticsOverview retrieves global analytics overview
func (s *Service) GetAnalyticsOverview(ctx context.Context) (*AnalyticsOverviewResponse, error) {
	totalCompanies, err := s.repo.GetTotalCompanies(ctx)
	if err != nil {
		return nil, err
	}

	totalUsers, err := s.repo.GetTotalUsers(ctx)
	if err != nil {
		return nil, err
	}

	totalTasks, err := s.repo.GetTotalTasks(ctx)
	if err != nil {
		return nil, err
	}

	completedTasks, err := s.repo.GetCompletedTasks(ctx)
	if err != nil {
		return nil, err
	}

	var completionRate float64
	if totalTasks > 0 {
		completionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	activeUsersToday, err := s.repo.GetActiveUsersToday(ctx)
	if err != nil {
		return nil, err
	}

	tasksCreatedToday, err := s.repo.GetTasksCreatedToday(ctx)
	if err != nil {
		return nil, err
	}

	tasksByStatus, err := s.repo.GetTasksByStatus(ctx)
	if err != nil {
		return nil, err
	}

	usageByCompany, err := s.repo.GetTopCompaniesUsage(ctx)
	if err != nil {
		return nil, err
	}

	return &AnalyticsOverviewResponse{
		TotalCompanies:    totalCompanies,
		TotalUsers:        totalUsers,
		TotalTasks:        totalTasks,
		CompletionRate:    completionRate,
		ActiveUsersToday:  activeUsersToday,
		TasksCreatedToday: tasksCreatedToday,
		GrowthMetrics: GrowthMetrics{
			CompaniesGrowth: 0,
			UsersGrowth:     0,
			TasksGrowth:     0,
			RevenueGrowth:   0,
		},
		UsageByCompany: usageByCompany,
		TasksByStatus:  tasksByStatus,
		UserActivity:   []UserActivityDTO{},
	}, nil
}
