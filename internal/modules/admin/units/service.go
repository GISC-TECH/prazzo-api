package units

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

func (s *Service) GetUnits(ctx context.Context, query UnitListQuery) ([]UnitResponse, int64, error) {
	units, total, err := s.repo.GetUnits(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []UnitResponse
	for _, unit := range units {
		companyName := ""
		company, err := s.repo.GetCompanyByID(ctx, unit.CompanyID)
		if err == nil {
			companyName = company.Name
		}

		tasksCount, _ := s.repo.CountTasksByUnit(ctx, unit.ID)

		response = append(response, UnitResponse{
			ID:          unit.ID.Hex(),
			Name:        unit.Name,
			Code:        unit.Code,
			CompanyID:   unit.CompanyID.Hex(),
			CompanyName: companyName,
			Type:        unit.Type,
			Status:      unit.Status,
			Address:     unit.Address,
			TasksCount:  tasksCount,
			CreatedAt:   unit.CreatedAt,
		})
	}

	return response, total, nil
}

func (s *Service) GetUnitDetail(ctx context.Context, id primitive.ObjectID) (*UnitDetailResponse, error) {
	unit, err := s.repo.GetUnitByID(ctx, id)
	if err != nil {
		return nil, err
	}

	companyName := ""
	company, err := s.repo.GetCompanyByID(ctx, unit.CompanyID)
	if err == nil {
		companyName = company.Name
	}

	tasksCount, _ := s.repo.CountTasksByUnit(ctx, unit.ID)

	return &UnitDetailResponse{
		ID:          unit.ID.Hex(),
		Name:        unit.Name,
		Code:        unit.Code,
		CompanyID:   unit.CompanyID.Hex(),
		CompanyName: companyName,
		Type:        unit.Type,
		Status:      unit.Status,
		Address:     unit.Address,
		Contact:     unit.Contact,
		TasksCount:  tasksCount,
		CreatedAt:   unit.CreatedAt,
		UpdatedAt:   unit.UpdatedAt,
	}, nil
}

func (s *Service) CreateUnit(ctx context.Context, req CreateUnitRequest) (*UnitResponse, error) {
	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, err
	}

	company, err := s.repo.GetCompanyByID(ctx, companyID)
	if err != nil {
		return nil, err
	}

	unit, err := s.repo.CreateUnit(ctx, req)
	if err != nil {
		return nil, err
	}

	return &UnitResponse{
		ID:          unit.ID.Hex(),
		Name:        unit.Name,
		Code:        unit.Code,
		CompanyID:   unit.CompanyID.Hex(),
		CompanyName: company.Name,
		Type:        unit.Type,
		Status:      unit.Status,
		Address:     unit.Address,
		TasksCount:  0,
		CreatedAt:   unit.CreatedAt,
	}, nil
}

func (s *Service) UpdateUnit(ctx context.Context, id primitive.ObjectID, req UpdateUnitRequest) error {
	return s.repo.UpdateUnit(ctx, id, req)
}

func (s *Service) DeleteUnit(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.DeleteUnit(ctx, id)
}
