package inspection

import (
	"context"
	"errors"
	"testing"
)

type mockInspectionRepository struct {
	item          Inspection
	items         []Inspection
	err           error
	createCalls   int
	getCalls      int
	updateCalls   int
	completeCalls int

	lastID     int64
	lastChecks InspectionChecks
}

func (m *mockInspectionRepository) Create(
	ctx context.Context,
	vehicleID int64,
) (Inspection, error) {
	m.createCalls++
	m.lastID = vehicleID
	return m.item, m.err
}

func (m *mockInspectionRepository) GetAll(
	ctx context.Context,
) ([]Inspection, error) {
	return m.items, m.err
}

func (m *mockInspectionRepository) GetByID(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	m.getCalls++
	m.lastID = id
	return m.item, m.err
}

func (m *mockInspectionRepository) UpdateChecks(
	ctx context.Context,
	id int64,
	checks InspectionChecks,
) (Inspection, error) {
	m.updateCalls++
	m.lastID = id
	m.lastChecks = checks

	m.item.InspectionChecks = checks

	return m.item, m.err
}

func (m *mockInspectionRepository) Complete(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	m.completeCalls++
	m.lastID = id
	m.item.Status = "completed"

	return m.item, m.err
}

func inspectionBool(value bool) *bool {
	return &value
}

func validInspectionChecks() InspectionChecks {
	return InspectionChecks{
		BrakesOK:   inspectionBool(true),
		SteeringOK: inspectionBool(true),
		LightsOK:   inspectionBool(true),
		TiresOK:    inspectionBool(false),
		WipersOK:   inspectionBool(true),
	}
}

func validDraftInspection() Inspection {
	return Inspection{
		ID:               1,
		VehicleID:        1,
		Status:           "draft",
		InspectionChecks: validInspectionChecks(),
	}
}

func TestInspectionCreateSuccess(t *testing.T) {
	repo := &mockInspectionRepository{
		item: Inspection{
			ID:        1,
			VehicleID: 1,
			Status:    "draft",
		},
	}

	service := NewInspectionService(repo)

	result, err := service.Create(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID != 1 || result.VehicleID != 1 {
		t.Errorf("unexpected inspection: %+v", result)
	}

	if result.Status != "draft" {
		t.Error("new inspection must have draft status")
	}

	if repo.createCalls != 1 || repo.lastID != 1 {
		t.Error("incorrect repository call")
	}
}

func TestInspectionCreateInvalidVehicleID(t *testing.T) {
	repo := &mockInspectionRepository{}
	service := NewInspectionService(repo)

	for _, id := range []int64{0, -1} {
		_, err := service.Create(context.Background(), id)

		if !errors.Is(err, ErrInvalidID) {
			t.Errorf("expected ErrInvalidID, got %v", err)
		}
	}

	if repo.createCalls != 0 {
		t.Error("invalid inspection must not be created")
	}
}

func TestInspectionCreateVehicleNotFound(t *testing.T) {
	repo := &mockInspectionRepository{
		err: ErrVehicleNotFound,
	}

	service := NewInspectionService(repo)

	_, err := service.Create(context.Background(), 999999)

	if !errors.Is(err, ErrVehicleNotFound) {
		t.Errorf("expected ErrVehicleNotFound, got %v", err)
	}
}

func TestInspectionGetAll(t *testing.T) {
	repo := &mockInspectionRepository{
		items: []Inspection{
			validDraftInspection(),
		},
	}

	service := NewInspectionService(repo)

	result, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected one inspection, got %d", len(result))
	}

	if result[0].ID != 1 {
		t.Error("incorrect inspection returned")
	}
}

func TestInspectionGetAllError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockInspectionRepository{
		err: expectedErr,
	}

	service := NewInspectionService(repo)

	_, err := service.GetAll(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected database error, got %v", err)
	}
}

func TestInspectionGetByID(t *testing.T) {
	repo := &mockInspectionRepository{
		item: validDraftInspection(),
	}

	service := NewInspectionService(repo)

	result, err := service.GetByID(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID != 1 {
		t.Errorf("expected ID 1, got %d", result.ID)
	}

	if repo.getCalls != 1 || repo.lastID != 1 {
		t.Error("incorrect repository call")
	}
}

func TestInspectionGetByIDInvalid(t *testing.T) {
	repo := &mockInspectionRepository{}
	service := NewInspectionService(repo)

	for _, id := range []int64{0, -1} {
		_, err := service.GetByID(context.Background(), id)

		if !errors.Is(err, ErrInvalidInspectionID) {
			t.Errorf("expected ErrInvalidInspectionID, got %v", err)
		}
	}

	if repo.getCalls != 0 {
		t.Error("repository must not be called for invalid ID")
	}
}

func TestInspectionGetByIDNotFound(t *testing.T) {
	repo := &mockInspectionRepository{
		err: ErrInspectionNotFound,
	}

	service := NewInspectionService(repo)

	_, err := service.GetByID(context.Background(), 999999)

	if !errors.Is(err, ErrInspectionNotFound) {
		t.Errorf("expected ErrInspectionNotFound, got %v", err)
	}
}

func TestInspectionUpdateChecksSuccess(t *testing.T) {
	repo := &mockInspectionRepository{
		item: validDraftInspection(),
	}

	service := NewInspectionService(repo)
	checks := validInspectionChecks()

	result, err := service.UpdateChecks(
		context.Background(),
		1,
		checks,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TiresOK == nil || *result.TiresOK {
		t.Error("tires check must be false")
	}

	if result.Status != "draft" {
		t.Error("inspection must remain draft")
	}

	if repo.updateCalls != 1 || repo.lastID != 1 {
		t.Error("incorrect repository call")
	}

	if repo.lastChecks != checks {
		t.Error("incorrect checks passed to repository")
	}
}

func TestInspectionUpdateChecksNotFound(t *testing.T) {
	repo := &mockInspectionRepository{
		err: ErrInspectionNotFound,
	}

	service := NewInspectionService(repo)

	_, err := service.UpdateChecks(
		context.Background(),
		999999,
		validInspectionChecks(),
	)

	if !errors.Is(err, ErrInspectionNotFound) {
		t.Errorf("expected ErrInspectionNotFound, got %v", err)
	}

	if repo.updateCalls != 0 {
		t.Error("missing inspection must not be updated")
	}
}

func TestInspectionUpdateCompleted(t *testing.T) {
	item := validDraftInspection()
	item.Status = "completed"

	repo := &mockInspectionRepository{
		item: item,
	}

	service := NewInspectionService(repo)

	_, err := service.UpdateChecks(
		context.Background(),
		1,
		validInspectionChecks(),
	)

	if !errors.Is(err, ErrInspectionCompleted) {
		t.Errorf("expected ErrInspectionCompleted, got %v", err)
	}

	if repo.updateCalls != 0 {
		t.Error("completed inspection must not be updated")
	}
}

func TestInspectionUpdateIncompleteChecks(t *testing.T) {
	repo := &mockInspectionRepository{
		item: validDraftInspection(),
	}

	service := NewInspectionService(repo)

	checks := validInspectionChecks()
	checks.BrakesOK = nil

	_, err := service.UpdateChecks(
		context.Background(),
		1,
		checks,
	)

	if !errors.Is(err, ErrInspectionIncomplete) {
		t.Errorf("expected ErrInspectionIncomplete, got %v", err)
	}

	if repo.updateCalls != 0 {
		t.Error("incomplete checks must not be saved")
	}
}

func TestInspectionCompleteSuccess(t *testing.T) {
	repo := &mockInspectionRepository{
		item: validDraftInspection(),
	}

	service := NewInspectionService(repo)

	result, err := service.Complete(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != "completed" {
		t.Error("inspection must be completed")
	}

	if repo.completeCalls != 1 || repo.lastID != 1 {
		t.Error("incorrect repository call")
	}
}

func TestInspectionCompleteNotFound(t *testing.T) {
	repo := &mockInspectionRepository{
		err: ErrInspectionNotFound,
	}

	service := NewInspectionService(repo)

	_, err := service.Complete(context.Background(), 999999)

	if !errors.Is(err, ErrInspectionNotFound) {
		t.Errorf("expected ErrInspectionNotFound, got %v", err)
	}

	if repo.completeCalls != 0 {
		t.Error("missing inspection cannot be completed")
	}
}

func TestInspectionCompleteAlreadyCompleted(t *testing.T) {
	item := validDraftInspection()
	item.Status = "completed"

	repo := &mockInspectionRepository{
		item: item,
	}

	service := NewInspectionService(repo)

	_, err := service.Complete(context.Background(), 1)

	if !errors.Is(err, ErrInspectionCompleted) {
		t.Errorf("expected ErrInspectionCompleted, got %v", err)
	}

	if repo.completeCalls != 0 {
		t.Error("inspection must not be completed twice")
	}
}

func TestInspectionCompleteIncomplete(t *testing.T) {
	item := validDraftInspection()
	item.WipersOK = nil

	repo := &mockInspectionRepository{
		item: item,
	}

	service := NewInspectionService(repo)

	_, err := service.Complete(context.Background(), 1)

	if !errors.Is(err, ErrInspectionIncomplete) {
		t.Errorf("expected ErrInspectionIncomplete, got %v", err)
	}

	if repo.completeCalls != 0 {
		t.Error("incomplete inspection must not be completed")
	}
}

func TestAllChecksFilled(t *testing.T) {
	tests := []struct {
		name   string
		change func(*InspectionChecks)
		want   bool
	}{
		{
			name:   "all checks filled",
			change: func(c *InspectionChecks) {},
			want:   true,
		},
		{
			name: "missing brakes",
			change: func(c *InspectionChecks) {
				c.BrakesOK = nil
			},
			want: false,
		},
		{
			name: "missing steering",
			change: func(c *InspectionChecks) {
				c.SteeringOK = nil
			},
			want: false,
		},
		{
			name: "missing lights",
			change: func(c *InspectionChecks) {
				c.LightsOK = nil
			},
			want: false,
		},
		{
			name: "missing tires",
			change: func(c *InspectionChecks) {
				c.TiresOK = nil
			},
			want: false,
		},
		{
			name: "missing wipers",
			change: func(c *InspectionChecks) {
				c.WipersOK = nil
			},
			want: false,
		},
		{
			name: "all checks failed but filled",
			change: func(c *InspectionChecks) {
				c.BrakesOK = inspectionBool(false)
				c.SteeringOK = inspectionBool(false)
				c.LightsOK = inspectionBool(false)
				c.TiresOK = inspectionBool(false)
				c.WipersOK = inspectionBool(false)
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checks := validInspectionChecks()
			tt.change(&checks)

			result := allChecksFilled(checks)

			if result != tt.want {
				t.Errorf("expected %v, got %v", tt.want, result)
			}
		})
	}
}
