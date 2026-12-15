package conclusion

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalidInspectionID    = errors.New("invalid inspection id")
	ErrInspectionNotCompleted = errors.New("inspection is not completed")
	ErrIncompleteChecks       = errors.New("inspection checks are incomplete")
	ErrConclusionNotFound     = errors.New("conclusion not found")
)

type ConclusionService struct {
	repo ConclusionRepository
}

func NewConclusionService(repo ConclusionRepository) *ConclusionService {
	return &ConclusionService{repo: repo}
}

func (s *ConclusionService) Generate(
	ctx context.Context,
	result InspectionResult,
) (Conclusion, error) {
	item, err := buildConclusion(result)
	if err != nil {
		return Conclusion{}, err
	}

	return s.repo.Create(ctx, item)
}

func (s *ConclusionService) GetAll(
	ctx context.Context,
) ([]Conclusion, error) {
	return s.repo.GetAll(ctx)
}

func (s *ConclusionService) GetByInspectionID(
	ctx context.Context,
	id int64,
) (Conclusion, error) {
	if id <= 0 {
		return Conclusion{}, ErrInvalidInspectionID
	}

	return s.repo.GetByInspectionID(ctx, id)
}

func buildConclusion(result InspectionResult) (Conclusion, error) {
	if result.InspectionID <= 0 {
		return Conclusion{}, ErrInvalidInspectionID
	}

	if result.Status != "completed" {
		return Conclusion{}, ErrInspectionNotCompleted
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
			return Conclusion{}, ErrIncompleteChecks
		}

		if !*check.ok {
			failed = append(failed, check.name)
		}
	}

	item := Conclusion{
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
