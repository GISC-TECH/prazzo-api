package audit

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

func (s *Service) GetAuditLogs(ctx context.Context, query AuditLogListQuery) ([]AuditLogResponse, int64, error) {
	logs, total, err := s.repo.GetAuditLogs(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []AuditLogResponse
	for _, log := range logs {
		userName := ""
		userEmail := ""
		user, err := s.repo.GetUserByID(ctx, log.UserID)
		if err == nil {
			userName = user.Name
			userEmail = user.Email
		}

		response = append(response, AuditLogResponse{
			ID:          log.ID.Hex(),
			UserID:      log.UserID.Hex(),
			UserName:    userName,
			UserEmail:   userEmail,
			Action:      log.Action,
			EntityType:  log.EntityType,
			EntityID:    log.EntityID,
			Description: log.Description,
			IPAddress:   log.IPAddress,
			UserAgent:   log.UserAgent,
			OldData:     log.OldData,
			NewData:     log.NewData,
			CreatedAt:   log.CreatedAt,
		})
	}

	return response, total, nil
}

func (s *Service) GetAuditLogDetail(ctx context.Context, id primitive.ObjectID) (*AuditLogDetailResponse, error) {
	log, err := s.repo.GetAuditLogByID(ctx, id)
	if err != nil {
		return nil, err
	}

	userName := ""
	userEmail := ""
	user, err := s.repo.GetUserByID(ctx, log.UserID)
	if err == nil {
		userName = user.Name
		userEmail = user.Email
	}

	companyName := ""
	company, err := s.repo.GetCompanyByID(ctx, log.CompanyID)
	if err == nil {
		companyName = company.Name
	}

	return &AuditLogDetailResponse{
		ID:          log.ID.Hex(),
		UserID:      log.UserID.Hex(),
		UserName:    userName,
		UserEmail:   userEmail,
		CompanyID:   log.CompanyID.Hex(),
		CompanyName: companyName,
		Action:      log.Action,
		EntityType:  log.EntityType,
		EntityID:    log.EntityID,
		Description: log.Description,
		IPAddress:   log.IPAddress,
		UserAgent:   log.UserAgent,
		OldData:     log.OldData,
		NewData:     log.NewData,
		CreatedAt:   log.CreatedAt,
	}, nil
}
