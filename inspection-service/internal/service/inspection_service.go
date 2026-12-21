package service

import (
	"context"

	"auto_PP/inspection-service/internal/models"
)

type InspectionService struct {
	repo InspectionRepository
}

func NewInspectionService(repo InspectionRepository) *InspectionService {
	return &InspectionService{repo: repo}
}

func (s *InspectionService) Create(
	ctx context.Context,
	vehicleID int64,
) (models.Inspection, error) {
	if vehicleID <= 0 {
		return models.Inspection{}, models.ErrInvalidID
	}

	return s.repo.Create(ctx, vehicleID)
}

func (s *InspectionService) GetAll(
	ctx context.Context,
) ([]models.Inspection, error) {
	return s.repo.GetAll(ctx)
}

func (s *InspectionService) GetByID(
	ctx context.Context,
	id int64,
) (models.Inspection, error) {
	if id <= 0 {
		return models.Inspection{}, models.ErrInvalidInspectionID
	}

	return s.repo.GetByID(ctx, id)
}

func (s *InspectionService) UpdateChecks(
	ctx context.Context,
	id int64,
	checks models.InspectionChecks,
) (models.Inspection, error) {
	item, err := s.GetByID(ctx, id)
	if err != nil {
		return models.Inspection{}, err
	}

	if item.Status == "completed" {
		return models.Inspection{}, models.ErrInspectionCompleted
	}

	if !allChecksFilled(checks) {
		return models.Inspection{}, models.ErrInspectionIncomplete
	}

	return s.repo.UpdateChecks(ctx, id, checks)
}

func (s *InspectionService) Complete(
	ctx context.Context,
	id int64,
) (models.Inspection, error) {
	item, err := s.GetByID(ctx, id)
	if err != nil {
		return models.Inspection{}, err
	}

	if item.Status == "completed" {
		return models.Inspection{}, models.ErrInspectionCompleted
	}

	if !allChecksFilled(item.InspectionChecks) {
		return models.Inspection{}, models.ErrInspectionIncomplete
	}

	return s.repo.Complete(ctx, id)
}

func allChecksFilled(checks models.InspectionChecks) bool {
	return checks.BrakesOK != nil &&
		checks.SteeringOK != nil &&
		checks.LightsOK != nil &&
		checks.TiresOK != nil &&
		checks.WipersOK != nil
}
