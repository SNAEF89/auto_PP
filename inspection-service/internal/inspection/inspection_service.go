package inspection

import (
	"context"
	"errors"
)

var (
	ErrInspectionNotFound   = errors.New("inspection not found")
	ErrInvalidInspectionID  = errors.New("invalid inspection id")
	ErrInspectionIncomplete = errors.New("all checks must be completed")
	ErrInspectionCompleted  = errors.New("inspection is already completed")
	ErrInspectionConflict   = errors.New("inspection cannot be updated")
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
) (Inspection, error) {
	if vehicleID <= 0 {
		return Inspection{}, ErrInvalidID
	}

	return s.repo.Create(ctx, vehicleID)
}

func (s *InspectionService) GetAll(
	ctx context.Context,
) ([]Inspection, error) {
	return s.repo.GetAll(ctx)
}

func (s *InspectionService) GetByID(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	if id <= 0 {
		return Inspection{}, ErrInvalidInspectionID
	}

	return s.repo.GetByID(ctx, id)
}

func (s *InspectionService) UpdateChecks(
	ctx context.Context,
	id int64,
	checks InspectionChecks,
) (Inspection, error) {
	item, err := s.GetByID(ctx, id)
	if err != nil {
		return Inspection{}, err
	}

	if item.Status == "completed" {
		return Inspection{}, ErrInspectionCompleted
	}

	if !allChecksFilled(checks) {
		return Inspection{}, ErrInspectionIncomplete
	}

	return s.repo.UpdateChecks(ctx, id, checks)
}

func (s *InspectionService) Complete(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	item, err := s.GetByID(ctx, id)
	if err != nil {
		return Inspection{}, err
	}

	if item.Status == "completed" {
		return Inspection{}, ErrInspectionCompleted
	}

	if !allChecksFilled(item.InspectionChecks) {
		return Inspection{}, ErrInspectionIncomplete
	}

	return s.repo.Complete(ctx, id)
}

func allChecksFilled(checks InspectionChecks) bool {
	return checks.BrakesOK != nil &&
		checks.SteeringOK != nil &&
		checks.LightsOK != nil &&
		checks.TiresOK != nil &&
		checks.WipersOK != nil
}
