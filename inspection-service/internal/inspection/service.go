package inspection

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalidVehicle  = errors.New("invalid vehicle data")
	ErrDuplicateVIN    = errors.New("vehicle with this VIN already exists")
	ErrVehicleNotFound = errors.New("vehicle not found")
	ErrInvalidID       = errors.New("invalid vehicle id")
)

var vinPattern = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

type VehicleService struct {
	repo VehicleRepository
}

func NewVehicleService(repo VehicleRepository) *VehicleService {
	return &VehicleService{repo: repo}
}

func (s *VehicleService) Create(
	ctx context.Context,
	vehicle *Vehicle,
) error {
	vehicle.VIN = strings.ToUpper(strings.TrimSpace(vehicle.VIN))
	vehicle.PlateNumber = strings.TrimSpace(vehicle.PlateNumber)
	vehicle.Brand = strings.TrimSpace(vehicle.Brand)
	vehicle.Model = strings.TrimSpace(vehicle.Model)

	if !vinPattern.MatchString(vehicle.VIN) {
		return ErrInvalidVehicle
	}

	if vehicle.PlateNumber == "" ||
		vehicle.Brand == "" ||
		vehicle.Model == "" {
		return ErrInvalidVehicle
	}

	if utf8.RuneCountInString(vehicle.PlateNumber) > 15 ||
		utf8.RuneCountInString(vehicle.Brand) > 50 ||
		utf8.RuneCountInString(vehicle.Model) > 50 {
		return ErrInvalidVehicle
	}

	vehicle.ID = 0

	return s.repo.Create(ctx, vehicle)
}

func (s *VehicleService) GetAll(
	ctx context.Context,
) ([]Vehicle, error) {
	return s.repo.GetAll(ctx)
}

func (s *VehicleService) GetByID(
	ctx context.Context,
	id int64,
) (Vehicle, error) {
	if id <= 0 {
		return Vehicle{}, ErrInvalidID
	}

	return s.repo.GetByID(ctx, id)
}
