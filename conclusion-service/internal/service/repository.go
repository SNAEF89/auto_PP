package service

import (
	"context"

	"auto_PP/conclusion-service/internal/models"
)

type ConclusionRepository interface {
	Create(ctx context.Context, item models.Conclusion) (models.Conclusion, error)
	GetAll(ctx context.Context) ([]models.Conclusion, error)
	GetByInspectionID(ctx context.Context, id int64) (models.Conclusion, error)
}
