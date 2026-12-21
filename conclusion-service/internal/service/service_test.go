package service

import (
	"errors"
	"strings"
	"testing"

	"auto_PP/conclusion-service/internal/models"
)

func boolPtr(value bool) *bool {
	return &value
}

func validResult() models.InspectionResult {
	return models.InspectionResult{
		InspectionID: 1,
		Status:       "completed",
		BrakesOK:     boolPtr(true),
		SteeringOK:   boolPtr(true),
		LightsOK:     boolPtr(true),
		TiresOK:      boolPtr(true),
		WipersOK:     boolPtr(true),
	}
}

func TestBuildConclusionPassed(t *testing.T) {
	result := validResult()

	item, err := buildConclusion(result)

	if err != nil {
		t.Fatal(err)
	}

	if !item.Passed {
		t.Error("inspection should be passed")
	}

	if item.InspectionID != result.InspectionID {
		t.Error("incorrect inspection id")
	}

	if item.Comment != "Техосмотр пройден. Все проверки пройдены." {
		t.Error("incorrect comment")
	}
}

func TestBuildConclusionFailed(t *testing.T) {
	result := validResult()
	result.TiresOK = boolPtr(false)

	item, err := buildConclusion(result)

	if err != nil {
		t.Fatal(err)
	}

	if item.Passed {
		t.Error("inspection should not be passed")
	}

	if !strings.Contains(item.Comment, "состояние шин") {
		t.Error("failed check is missing in comment")
	}
}

func TestBuildConclusionMultipleFailures(t *testing.T) {
	result := validResult()
	result.BrakesOK = boolPtr(false)
	result.LightsOK = boolPtr(false)

	item, err := buildConclusion(result)

	if err != nil {
		t.Fatal(err)
	}

	if item.Passed {
		t.Error("inspection should not be passed")
	}

	if !strings.Contains(item.Comment, "тормозная система") {
		t.Error("brakes check is missing in comment")
	}

	if !strings.Contains(item.Comment, "осветительные приборы") {
		t.Error("lights check is missing in comment")
	}
}

func TestBuildConclusionInvalidID(t *testing.T) {
	result := validResult()
	result.InspectionID = 0

	_, err := buildConclusion(result)

	if !errors.Is(err, models.ErrInvalidInspectionID) {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBuildConclusionDraft(t *testing.T) {
	result := validResult()
	result.Status = "draft"

	_, err := buildConclusion(result)

	if !errors.Is(err, models.ErrInspectionNotCompleted) {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBuildConclusionIncomplete(t *testing.T) {
	result := validResult()
	result.WipersOK = nil

	_, err := buildConclusion(result)

	if !errors.Is(err, models.ErrIncompleteChecks) {
		t.Errorf("unexpected error: %v", err)
	}
}
