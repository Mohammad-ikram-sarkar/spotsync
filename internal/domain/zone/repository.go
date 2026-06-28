package zone

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ZoneRepository struct {
	db *gorm.DB
}

func NewZoneRepository(db *gorm.DB) *ZoneRepository {
	return &ZoneRepository{db: db}
}

func (r *ZoneRepository) Create(zone *ParkingZone) error {
	return r.db.Create(zone).Error
}

func (r *ZoneRepository) FindAll() ([]ParkingZone, error) {
	var zones []ParkingZone
	err := r.db.Find(&zones).Error
	return zones, err
}

func (r *ZoneRepository) FindByID(id uint) (*ParkingZone, error) {
	var zone ParkingZone
	err := r.db.First(&zone, id).Error
	if err != nil {
		return nil, err
	}
	return &zone, nil
}

func (r *ZoneRepository) LockForUpdate(tx *gorm.DB, id uint) (*ParkingZone, error) {
	var zone ParkingZone
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zone, id).Error
	if err != nil {
		return nil, err
	}
	return &zone, nil
}
