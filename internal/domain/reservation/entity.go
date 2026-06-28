package reservation

import (
	"spotsync/internal/domain/user"
	"spotsync/internal/domain/zone"
	"time"
)

type Reservation struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"index;not null" json:"user_id"`
	ZoneID       uint           `gorm:"index;not null" json:"zone_id"`
	LicensePlate string         `gorm:"size:15;not null" json:"license_plate"`
	Status       string         `gorm:"size:20;default:active" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	User         user.User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Zone         zone.ParkingZone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}
