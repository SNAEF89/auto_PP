package models

import "errors"

var (
	ErrInvalidVehicle       = errors.New("invalid vehicle data")
	ErrDuplicateVIN         = errors.New("vehicle with this VIN already exists")
	ErrVehicleNotFound      = errors.New("vehicle not found")
	ErrInvalidID            = errors.New("invalid vehicle id")
	ErrInspectionNotFound   = errors.New("inspection not found")
	ErrInvalidInspectionID  = errors.New("invalid inspection id")
	ErrInspectionIncomplete = errors.New("all checks must be completed")
	ErrInspectionCompleted  = errors.New("inspection is already completed")
	ErrInspectionConflict   = errors.New("inspection cannot be updated")
)
