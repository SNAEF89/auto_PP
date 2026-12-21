package service

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"auto_PP/inspection-service/internal/models"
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
	vehicle *models.Vehicle,
) error {
	vehicle.VIN = strings.ToUpper(strings.TrimSpace(vehicle.VIN))
	vehicle.PlateNumber = strings.TrimSpace(vehicle.PlateNumber)
	vehicle.Brand = strings.TrimSpace(vehicle.Brand)
	vehicle.Model = strings.TrimSpace(vehicle.Model)

	if !vinPattern.MatchString(vehicle.VIN) {
		return models.ErrInvalidVehicle
	}

	if vehicle.PlateNumber == "" ||
		vehicle.Brand == "" ||
		vehicle.Model == "" {
		return models.ErrInvalidVehicle
	}

	if utf8.RuneCountInString(vehicle.PlateNumber) > 15 ||
		utf8.RuneCountInString(vehicle.Brand) > 50 ||
		utf8.RuneCountInString(vehicle.Model) > 50 {
		return models.ErrInvalidVehicle
	}

	vehicle.ID = 0

	return s.repo.Create(ctx, vehicle)
}

func (s *VehicleService) GetAll(
	ctx context.Context,
) ([]models.Vehicle, error) {
	return s.repo.GetAll(ctx)
}

func (s *VehicleService) GetByID(
	ctx context.Context,
	id int64,
) (models.Vehicle, error) {
	if id <= 0 {
		return models.Vehicle{}, models.ErrInvalidID
	}

	return s.repo.GetByID(ctx, id)
}
