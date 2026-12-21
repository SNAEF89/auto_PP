package inspection

import "time"

type InspectionChecks struct {
	BrakesOK   *bool `json:"brakes_ok"`
	SteeringOK *bool `json:"steering_ok"`
	LightsOK   *bool `json:"lights_ok"`
	TiresOK    *bool `json:"tires_ok"`
	WipersOK   *bool `json:"wipers_ok"`
}

type Inspection struct {
	ID        int64 `json:"id"`
	VehicleID int64 `json:"vehicle_id"`

	InspectionChecks

	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
}
