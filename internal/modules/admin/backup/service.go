package backup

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

func (s *Service) GetBackups(ctx context.Context) ([]BackupResponse, error) {
	backups, err := s.repo.GetBackups(ctx)
	if err != nil {
		return nil, err
	}

	// Always return empty array instead of nil
	response := make([]BackupResponse, 0)
	for _, backup := range backups {
		response = append(response, BackupResponse{
			ID:        backup.ID.Hex(),
			FileName:  backup.FileName,
			Size:      backup.Size,
			Status:    backup.Status,
			Type:      backup.Type,
			CreatedAt: backup.CreatedAt,
		})
	}

	return response, nil
}

func (s *Service) GetBackupDetail(ctx context.Context, id primitive.ObjectID) (*BackupDetailResponse, error) {
	backup, err := s.repo.GetBackupByID(ctx, id)
	if err != nil {
		return nil, err
	}

	downloadURL := "/api/v1/admin/backup/download/" + backup.ID.Hex()

	return &BackupDetailResponse{
		ID:          backup.ID.Hex(),
		FileName:    backup.FileName,
		Size:        backup.Size,
		Status:      backup.Status,
		Type:        backup.Type,
		Collections: backup.Collections,
		CreatedAt:   backup.CreatedAt,
		DownloadURL: downloadURL,
	}, nil
}

func (s *Service) CreateBackup(ctx context.Context, req CreateBackupRequest) (*CreateBackupResponse, error) {
	backup, err := s.repo.CreateBackup(ctx, req)
	if err != nil {
		return nil, err
	}

	return &CreateBackupResponse{
		ID:      backup.ID.Hex(),
		Status:  "completed",
		Message: "Backup created successfully",
	}, nil
}

func (s *Service) RestoreBackup(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.RestoreBackup(ctx, id)
}

func (s *Service) DownloadBackup(ctx context.Context, id primitive.ObjectID) (*BackupDetailResponse, error) {
	return s.GetBackupDetail(ctx, id)
}
