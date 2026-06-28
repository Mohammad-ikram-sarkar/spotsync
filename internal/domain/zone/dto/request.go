package dto

type CreateZoneRequest struct {
	Name          string  `json:"name" validate:"required"`
	Type          string  `json:"type" validate:"required,oneof=general ev_charging covered"`
	TotalCapacity int     `json:"total_capacity" validate:"required,min=1"`
	PricePerHour  float64 `json:"price_per_hour" validate:"required,min=0"`
}
