package reservation

import (
	domainZone "spotsync/internal/domain/zone"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReservationRepository struct {
	db *gorm.DB
}

func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

func (r *ReservationRepository) Create(reservation *Reservation) error {
	return r.db.Create(reservation).Error
}

func (r *ReservationRepository) FindByUserID(userID uint) ([]Reservation, error) {
	var reservations []Reservation
	err := r.db.Preload("Zone").Where("user_id = ?", userID).Order("created_at DESC").Find(&reservations).Error
	return reservations, err
}

func (r *ReservationRepository) FindByID(id uint) (*Reservation, error) {
	var reservation Reservation
	err := r.db.First(&reservation, id).Error
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

func (r *ReservationRepository) FindAll() ([]Reservation, error) {
	var reservations []Reservation
	err := r.db.Preload("User").Preload("Zone").Order("created_at DESC").Find(&reservations).Error
	return reservations, err
}

func (r *ReservationRepository) Update(reservation *Reservation) error {
	return r.db.Save(reservation).Error
}

func (r *ReservationRepository) CountActiveByZoneID(zoneID uint) (int64, error) {
	var count int64
	err := r.db.Model(&Reservation{}).Where("zone_id = ? AND status = ?", zoneID, "active").Count(&count).Error
	return count, err
}

func (r *ReservationRepository) DB() *gorm.DB {
	return r.db
}

func (r *ReservationRepository) LockZoneRow(tx *gorm.DB, zoneID uint) (*domainZone.ParkingZone, error) {
	var z domainZone.ParkingZone
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&z, zoneID).Error
	if err != nil {
		return nil, err
	}
	return &z, nil
}
