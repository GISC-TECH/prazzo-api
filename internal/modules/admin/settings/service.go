package settings

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetGlobalSettings(ctx context.Context) (*GlobalSettingsResponse, error) {
	settings, err := s.repo.GetGlobalSettings(ctx)
	if err != nil {
		return nil, err
	}

	// Mask sensitive data
	settings.SMTP.Password = ""
	settings.APIKeys.AWSSecretKey = ""
	settings.APIKeys.StripeSecretKey = ""

	return &GlobalSettingsResponse{
		SMTP:        settings.SMTP,
		APIKeys:     settings.APIKeys,
		Limits:      settings.Limits,
		Maintenance: settings.Maintenance,
	}, nil
}

func (s *Service) UpdateSMTP(ctx context.Context, req UpdateSMTPRequest) error {
	return s.repo.UpdateSMTP(ctx, req)
}

func (s *Service) UpdateAPIKeys(ctx context.Context, req UpdateAPIKeysRequest) error {
	return s.repo.UpdateAPIKeys(ctx, req)
}

func (s *Service) UpdateLimits(ctx context.Context, req UpdateLimitsRequest) error {
	return s.repo.UpdateLimits(ctx, req)
}

func (s *Service) UpdateMaintenance(ctx context.Context, req UpdateMaintenanceRequest) error {
	return s.repo.UpdateMaintenance(ctx, req)
}
