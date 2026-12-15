package inspection

type Vehicle struct {
	ID          int64  `json:"id"`
	VIN         string `json:"vin"`
	PlateNumber string `json:"plate_number"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
}
