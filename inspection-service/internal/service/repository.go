package service

import (
	"context"

	"auto_PP/inspection-service/internal/models"
)

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *models.Vehicle) error
	GetAll(ctx context.Context) ([]models.Vehicle, error)
	GetByID(ctx context.Context, id int64) (models.Vehicle, error)
}

type InspectionRepository interface {
	Create(ctx context.Context, vehicleID int64) (models.Inspection, error)
	GetAll(ctx context.Context) ([]models.Inspection, error)
	GetByID(ctx context.Context, id int64) (models.Inspection, error)
	UpdateChecks(ctx context.Context, id int64, checks models.InspectionChecks) (models.Inspection, error)
	Complete(ctx context.Context, id int64) (models.Inspection, error)
}
