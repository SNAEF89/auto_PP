package inspection

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type mockVehicleRepository struct {
	vehicle      Vehicle
	vehicles     []Vehicle
	createErr    error
	getAllErr    error
	getByIDErr   error
	createCalls  int
	getByIDCalls int
	created      Vehicle
}

func (m *mockVehicleRepository) Create(
	ctx context.Context,
	vehicle *Vehicle,
) error {
	m.createCalls++
	m.created = *vehicle

	if m.createErr != nil {
		return m.createErr
	}

	vehicle.ID = 1
	return nil
}

func (m *mockVehicleRepository) GetAll(
	ctx context.Context,
) ([]Vehicle, error) {
	return m.vehicles, m.getAllErr
}

func (m *mockVehicleRepository) GetByID(
	ctx context.Context,
	id int64,
) (Vehicle, error) {
	m.getByIDCalls++
	return m.vehicle, m.getByIDErr
}

func validVehicle() Vehicle {
	return Vehicle{
		VIN:         "XTA219010N0123456",
		PlateNumber: "А123ВС59",
		Brand:       "Lada",
		Model:       "Granta",
	}
}

func TestVehicleCreateSuccess(t *testing.T) {
	repo := &mockVehicleRepository{}
	service := NewVehicleService(repo)

	vehicle := validVehicle()

	vehicle.VIN = " xta219010n0123456 "
	vehicle.Brand = " Lada "
	vehicle.Model = " Granta "
	vehicle.PlateNumber = " А123ВС59 "
	vehicle.ID = 99

	err := service.Create(
		context.Background(),
		&vehicle,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if vehicle.ID != 1 {
		t.Errorf("expected ID 1, got %d", vehicle.ID)
	}

	expected := validVehicle()
	expected.ID = 1

	if vehicle != expected {
		t.Errorf("expected %+v, got %+v", expected, vehicle)
	}

	if repo.created.ID != 0 {
		t.Error("vehicle ID must be reset before saving")
	}

	if repo.createCalls != 1 {
		t.Errorf("expected one repository call, got %d",
			repo.createCalls)
	}
}

func TestVehicleCreateInvalidData(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Vehicle)
	}{
		{
			name: "short VIN",
			change: func(v *Vehicle) {
				v.VIN = "123"
			},
		},
		{
			name: "long VIN",
			change: func(v *Vehicle) {
				v.VIN = strings.Repeat("A", 18)
			},
		},
		{
			name: "invalid VIN characters",
			change: func(v *Vehicle) {
				v.VIN = strings.Repeat("I", 17)
			},
		},
		{
			name: "empty VIN",
			change: func(v *Vehicle) {
				v.VIN = ""
			},
		},
		{
			name: "empty plate number",
			change: func(v *Vehicle) {
				v.PlateNumber = " "
			},
		},
		{
			name: "empty brand",
			change: func(v *Vehicle) {
				v.Brand = ""
			},
		},
		{
			name: "empty model",
			change: func(v *Vehicle) {
				v.Model = ""
			},
		},
		{
			name: "long plate number",
			change: func(v *Vehicle) {
				v.PlateNumber = strings.Repeat("А", 16)
			},
		},
		{
			name: "long brand",
			change: func(v *Vehicle) {
				v.Brand = strings.Repeat("А", 51)
			},
		},
		{
			name: "long model",
			change: func(v *Vehicle) {
				v.Model = strings.Repeat("А", 51)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockVehicleRepository{}
			service := NewVehicleService(repo)

			vehicle := validVehicle()
			tt.change(&vehicle)

			err := service.Create(
				context.Background(),
				&vehicle,
			)

			if !errors.Is(err, ErrInvalidVehicle) {
				t.Errorf("expected ErrInvalidVehicle, got %v", err)
			}

			if repo.createCalls != 0 {
				t.Error("invalid vehicle must not be saved")
			}
		})
	}
}

func TestVehicleCreateDuplicateVIN(t *testing.T) {
	repo := &mockVehicleRepository{
		createErr: ErrDuplicateVIN,
	}

	service := NewVehicleService(repo)
	vehicle := validVehicle()

	err := service.Create(
		context.Background(),
		&vehicle,
	)

	if !errors.Is(err, ErrDuplicateVIN) {
		t.Errorf("expected ErrDuplicateVIN, got %v", err)
	}
}

func TestVehicleCreateRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockVehicleRepository{
		createErr: expectedErr,
	}

	service := NewVehicleService(repo)
	vehicle := validVehicle()

	err := service.Create(
		context.Background(),
		&vehicle,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected repository error, got %v", err)
	}
}

func TestVehicleGetAll(t *testing.T) {
	vehicle := validVehicle()
	vehicle.ID = 1

	repo := &mockVehicleRepository{
		vehicles: []Vehicle{vehicle},
	}

	service := NewVehicleService(repo)

	result, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected one vehicle, got %d", len(result))
	}

	if result[0] != vehicle {
		t.Errorf("expected %+v, got %+v", vehicle, result[0])
	}
}

func TestVehicleGetAllRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockVehicleRepository{
		getAllErr: expectedErr,
	}

	service := NewVehicleService(repo)

	_, err := service.GetAll(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected repository error, got %v", err)
	}
}

func TestVehicleGetByID(t *testing.T) {
	vehicle := validVehicle()
	vehicle.ID = 1

	repo := &mockVehicleRepository{
		vehicle: vehicle,
	}

	service := NewVehicleService(repo)

	result, err := service.GetByID(
		context.Background(),
		1,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != vehicle {
		t.Errorf("expected %+v, got %+v", vehicle, result)
	}

	if repo.getByIDCalls != 1 {
		t.Error("repository must be called once")
	}
}

func TestVehicleGetByIDInvalid(t *testing.T) {
	repo := &mockVehicleRepository{}
	service := NewVehicleService(repo)

	for _, id := range []int64{0, -1} {
		_, err := service.GetByID(
			context.Background(),
			id,
		)

		if !errors.Is(err, ErrInvalidID) {
			t.Errorf("expected ErrInvalidID, got %v", err)
		}
	}

	if repo.getByIDCalls != 0 {
		t.Error("repository must not be called for invalid ID")
	}
}

func TestVehicleGetByIDNotFound(t *testing.T) {
	repo := &mockVehicleRepository{
		getByIDErr: ErrVehicleNotFound,
	}

	service := NewVehicleService(repo)

	_, err := service.GetByID(
		context.Background(),
		999999,
	)

	if !errors.Is(err, ErrVehicleNotFound) {
		t.Errorf("expected ErrVehicleNotFound, got %v", err)
	}
}

func TestVehicleGetByIDRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockVehicleRepository{
		getByIDErr: expectedErr,
	}

	service := NewVehicleService(repo)

	_, err := service.GetByID(
		context.Background(),
		1,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected repository error, got %v", err)
	}
}
