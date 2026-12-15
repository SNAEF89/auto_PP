package conclusion

import "time"

type InspectionResult struct {
	InspectionID int64  `json:"inspection_id"`
	Status       string `json:"status"`
	BrakesOK     *bool  `json:"brakes_ok"`
	SteeringOK   *bool  `json:"steering_ok"`
	LightsOK     *bool  `json:"lights_ok"`
	TiresOK      *bool  `json:"tires_ok"`
	WipersOK     *bool  `json:"wipers_ok"`
}

type Conclusion struct {
	ID           int64     `json:"id"`
	InspectionID int64     `json:"inspection_id"`
	Passed       bool      `json:"passed"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}
