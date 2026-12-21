package service

import (
	"context"
	"strings"

	"auto_PP/conclusion-service/internal/models"
)

type InspectionClient interface {
	GetInspection(ctx context.Context, id int64) (models.InspectionResult, error)
}

type ConclusionService struct {
	repo   ConclusionRepository
	client InspectionClient
}

func NewConclusionService(
	repo ConclusionRepository,
	client InspectionClient,
) *ConclusionService {
	return &ConclusionService{
		repo:   repo,
		client: client,
	}
}

func (s *ConclusionService) GenerateByID(
	ctx context.Context,
	id int64,
) (models.Conclusion, error) {
	if id <= 0 {
		return models.Conclusion{}, models.ErrInvalidInspectionID
	}

	result, err := s.client.GetInspection(ctx, id)
	if err != nil {
		return models.Conclusion{}, err
	}

	return s.Generate(ctx, result)
}

func (s *ConclusionService) Generate(
	ctx context.Context,
	result models.InspectionResult,
) (models.Conclusion, error) {
	item, err := buildConclusion(result)
	if err != nil {
		return models.Conclusion{}, err
	}

	return s.repo.Create(ctx, item)
}

func (s *ConclusionService) GetAll(
	ctx context.Context,
) ([]models.Conclusion, error) {
	return s.repo.GetAll(ctx)
}

func (s *ConclusionService) GetByInspectionID(
	ctx context.Context,
	id int64,
) (models.Conclusion, error) {
	if id <= 0 {
		return models.Conclusion{}, models.ErrInvalidInspectionID
	}

	return s.repo.GetByInspectionID(ctx, id)
}

func buildConclusion(result models.InspectionResult) (models.Conclusion, error) {
	if result.InspectionID <= 0 {
		return models.Conclusion{}, models.ErrInvalidInspectionID
	}

	if result.Status != "completed" {
		return models.Conclusion{}, models.ErrInspectionNotCompleted
	}

	checks := []struct {
		name string
		ok   *bool
	}{
		{"тормозная система", result.BrakesOK},
		{"рулевое управление", result.SteeringOK},
		{"осветительные приборы", result.LightsOK},
		{"состояние шин", result.TiresOK},
		{"стеклоочистители", result.WipersOK},
	}

	var failed []string

	for _, check := range checks {
		if check.ok == nil {
			return models.Conclusion{}, models.ErrIncompleteChecks
		}

		if !*check.ok {
			failed = append(failed, check.name)
		}
	}

	item := models.Conclusion{
		InspectionID: result.InspectionID,
		Passed:       len(failed) == 0,
	}

	if item.Passed {
		item.Comment = "Техосмотр пройден. Все проверки пройдены."
	} else {
		item.Comment = "Техосмотр не пройден. Не пройдены проверки: " +
			strings.Join(failed, ", ") + "."
	}

	return item, nil
}
