package system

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

// GetSystemHealth retrieves system health status
func (s *Service) GetSystemHealth(ctx context.Context) (*SystemHealthResponse, error) {
	dbHealth, err := s.repo.CheckDatabaseHealth(ctx)
	if err != nil {
		return nil, err
	}

	storageHealth, err := s.repo.GetStorageStats(ctx)
	if err != nil {
		return nil, err
	}

	// API health is always healthy if we reach this point
	apiHealth := ComponentHealth{
		Status:  "healthy",
		Latency: 0,
	}

	// Cache health (not implemented yet)
	cacheHealth := ComponentHealth{
		Status:  "healthy",
		Latency: 0,
		Message: "Redis not configured",
	}

	// Determine overall status
	overallStatus := "healthy"
	if dbHealth.Status == "unhealthy" || storageHealth.Status == "unhealthy" {
		overallStatus = "unhealthy"
	} else if dbHealth.Status == "degraded" || storageHealth.Status == "degraded" {
		overallStatus = "degraded"
	}

	return &SystemHealthResponse{
		Status:      overallStatus,
		Database:    *dbHealth,
		API:         apiHealth,
		Cache:       cacheHealth,
		Storage:     *storageHealth,
		LastUpdated: time.Now(),
	}, nil
}

// GetSystemConfig retrieves system configuration
func (s *Service) GetSystemConfig(ctx context.Context) (*SystemConfigResponse, error) {
	maintenanceMode, err := s.repo.GetMaintenanceMode(ctx)
	if err != nil {
		return nil, err
	}

	return &SystemConfigResponse{
		MaintenanceMode: *maintenanceMode,
		Features: map[string]bool{
			"mobile_app":      true,
			"notifications":   true,
			"photo_upload":    true,
			"geolocation":     true,
			"offline_mode":    false,
		},
		Limits: SystemLimits{
			MaxCompanies:         1000,
			MaxUsersPerCompany:   500,
			MaxStoragePerCompany: 5120, // 5GB
		},
	}, nil
}

// SetMaintenanceMode sets maintenance mode
func (s *Service) SetMaintenanceMode(ctx context.Context, req MaintenanceModeRequest) error {
	return s.repo.SetMaintenanceMode(ctx, req)
}
