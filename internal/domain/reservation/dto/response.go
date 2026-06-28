package dto

import (
	domainZoneDto "spotsync/internal/domain/zone/dto"
	"time"
)

type UserRef struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type ReservationResponse struct {
	ID           uint                   `json:"id"`
	UserID       uint                   `json:"user_id"`
	ZoneID       uint                   `json:"zone_id"`
	LicensePlate string                 `json:"license_plate"`
	Status       string                 `json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Zone         *domainZoneDto.ZoneResponse `json:"zone,omitempty"`
	User         *UserRef               `json:"user,omitempty"`
}
