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

// GetUnits retorna lista de unidades da company do manager
func (s *Service) GetUnits(ctx context.Context, companyID primitive.ObjectID, query UnitListQuery) ([]UnitResponse, int64, error) {
	units, total, err := s.repo.GetUnits(ctx, companyID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []UnitResponse
	for _, unit := range units {
		tasksCount, _ := s.repo.CountTasksByUnit(ctx, unit.ID)

		response = append(response, UnitResponse{
			ID:         unit.ID.Hex(),
			Name:       unit.Name,
			Code:       unit.Code,
			Type:       unit.Type,
			Status:     unit.Status,
			Address:    unit.Address,
			TasksCount: tasksCount,
			CreatedAt:  unit.CreatedAt,
		})
	}

	return response, total, nil
}

// GetUnitDetail retorna detalhes de uma unidade
func (s *Service) GetUnitDetail(ctx context.Context, id, companyID primitive.ObjectID) (*UnitDetailResponse, error) {
	unit, err := s.repo.GetUnitByID(ctx, id, companyID)
	if err != nil {
		return nil, err
	}

	tasksCount, _ := s.repo.CountTasksByUnit(ctx, unit.ID)

	return &UnitDetailResponse{
		ID:         unit.ID.Hex(),
		Name:       unit.Name,
		Code:       unit.Code,
		Type:       unit.Type,
		Status:     unit.Status,
		Address:    unit.Address,
		Contact:    unit.Contact,
		TasksCount: tasksCount,
		CreatedAt:  unit.CreatedAt,
		UpdatedAt:  unit.UpdatedAt,
	}, nil
}
