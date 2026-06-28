package reservation

import (
	reservationDto "spotsync/internal/domain/reservation/dto"
	domainZone "spotsync/internal/domain/zone"
	zoneDto "spotsync/internal/domain/zone/dto"

	"gorm.io/gorm"
)

var (
	ErrZoneNotFound       = &zoneNotFoundError{}
	ErrZoneFull           = &zoneFullError{}
	ErrReservationNotFound = &reservationNotFoundError{}
	ErrForbidden          = &forbiddenError{}
)

type zoneNotFoundError struct{}

func (e *zoneNotFoundError) Error() string { return "parking zone not found" }

type zoneFullError struct{}

func (e *zoneFullError) Error() string { return "parking zone is full" }

type reservationNotFoundError struct{}

func (e *reservationNotFoundError) Error() string { return "reservation not found" }

type forbiddenError struct{}

func (e *forbiddenError) Error() string { return "forbidden" }

type ZoneQuery interface {
	FindByID(id uint) (*domainZone.ParkingZone, error)
}

type ReservationService struct {
	reservationRepo *ReservationRepository
	zoneQuery       ZoneQuery
}

func NewReservationService(reservationRepo *ReservationRepository, zq ZoneQuery) *ReservationService {
	return &ReservationService{reservationRepo: reservationRepo, zoneQuery: zq}
}

func (s *ReservationService) Create(userID uint, req reservationDto.CreateReservationRequest) (*reservationDto.ReservationResponse, error) {
	if _, err := s.zoneQuery.FindByID(req.ZoneID); err != nil {
		return nil, ErrZoneNotFound
	}

	var reservation *Reservation

	err := s.reservationRepo.db.Transaction(func(tx *gorm.DB) error {
		z, err := s.reservationRepo.LockZoneRow(tx, req.ZoneID)
		if err != nil {
			return ErrZoneNotFound
		}

		var activeCount int64
		tx.Model(&Reservation{}).Where("zone_id = ? AND status = ?", z.ID, "active").Count(&activeCount)

		if int(activeCount) >= z.TotalCapacity {
			return ErrZoneFull
		}

		reservation = &Reservation{
			UserID:       userID,
			ZoneID:       req.ZoneID,
			LicensePlate: req.LicensePlate,
			Status:       "active",
		}

		return s.reservationRepo.Create(reservation)
	})

	if err != nil {
		return nil, err
	}

	activeCount, _ := s.reservationRepo.CountActiveByZoneID(req.ZoneID)

	z, _ := s.zoneQuery.FindByID(req.ZoneID)
	var zoneResp *zoneDto.ZoneResponse
	if z != nil {
		zoneResp = &zoneDto.ZoneResponse{
			ID:             z.ID,
			Name:           z.Name,
			Type:           z.Type,
			TotalCapacity:  z.TotalCapacity,
			AvailableSpots: z.TotalCapacity - int(activeCount),
			PricePerHour:   z.PricePerHour,
		}
	}

	return &reservationDto.ReservationResponse{
		ID:           reservation.ID,
		UserID:       reservation.UserID,
		ZoneID:       reservation.ZoneID,
		LicensePlate: reservation.LicensePlate,
		Status:       reservation.Status,
		CreatedAt:    reservation.CreatedAt,
		UpdatedAt:    reservation.UpdatedAt,
		Zone:         zoneResp,
	}, nil
}

func (s *ReservationService) GetMyReservations(userID uint) ([]reservationDto.ReservationResponse, error) {
	reservations, err := s.reservationRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	var responses []reservationDto.ReservationResponse
	for _, r := range reservations {
		resp := s.mapReservation(r)
		responses = append(responses, resp)
	}

	return responses, nil
}

func (s *ReservationService) Cancel(userID uint, reservationID uint) error {
	reservation, err := s.reservationRepo.FindByID(reservationID)
	if err != nil {
		return ErrReservationNotFound
	}

	if reservation.UserID != userID {
		return ErrForbidden
	}

	reservation.Status = "cancelled"
	return s.reservationRepo.Update(reservation)
}

func (s *ReservationService) GetAll() ([]reservationDto.ReservationResponse, error) {
	reservations, err := s.reservationRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var responses []reservationDto.ReservationResponse
	for _, r := range reservations {
		resp := s.mapReservationWithUser(r)
		responses = append(responses, resp)
	}

	return responses, nil
}

func (s *ReservationService) mapReservation(r Reservation) reservationDto.ReservationResponse {
	resp := reservationDto.ReservationResponse{
		ID:           r.ID,
		UserID:       r.UserID,
		ZoneID:       r.ZoneID,
		LicensePlate: r.LicensePlate,
		Status:       r.Status,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}

	activeCount, _ := s.reservationRepo.CountActiveByZoneID(r.ZoneID)

	if r.Zone.ID != 0 {
		resp.Zone = &zoneDto.ZoneResponse{
			ID:             r.Zone.ID,
			Name:           r.Zone.Name,
			Type:           r.Zone.Type,
			TotalCapacity:  r.Zone.TotalCapacity,
			AvailableSpots: r.Zone.TotalCapacity - int(activeCount),
			PricePerHour:   r.Zone.PricePerHour,
		}
	}

	return resp
}

func (s *ReservationService) mapReservationWithUser(r Reservation) reservationDto.ReservationResponse {
	resp := s.mapReservation(r)

	if r.User.ID != 0 {
		resp.User = &reservationDto.UserRef{
			ID:    r.User.ID,
			Name:  r.User.Name,
			Email: r.User.Email,
			Role:  r.User.Role,
		}
	}

	return resp
}
