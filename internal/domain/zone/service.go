package zone

import (
	zoneDto "spotsync/internal/domain/zone/dto"
)

type ReservationQuerier interface {
	CountActiveByZoneID(zoneID uint) (int64, error)
}

var ErrZoneNotFound = &zoneNotFoundError{}

type zoneNotFoundError struct{}

func (e *zoneNotFoundError) Error() string {
	return "parking zone not found"
}

type ZoneService struct {
	zoneRepo         *ZoneRepository
	reservationQuery ReservationQuerier
}

func NewZoneService(zoneRepo *ZoneRepository, rq ReservationQuerier) *ZoneService {
	return &ZoneService{zoneRepo: zoneRepo, reservationQuery: rq}
}

func (s *ZoneService) Create(req zoneDto.CreateZoneRequest) (*zoneDto.ZoneResponse, error) {
	zone := &ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}

	if err := s.zoneRepo.Create(zone); err != nil {
		return nil, err
	}

	return &zoneDto.ZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.TotalCapacity,
		PricePerHour:   zone.PricePerHour,
	}, nil
}

func (s *ZoneService) GetAll() ([]zoneDto.ZoneResponse, error) {
	zones, err := s.zoneRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var responses []zoneDto.ZoneResponse
	for _, z := range zones {
		activeCount, _ := s.reservationQuery.CountActiveByZoneID(z.ID)
		responses = append(responses, zoneDto.ZoneResponse{
			ID:             z.ID,
			Name:           z.Name,
			Type:           z.Type,
			TotalCapacity:  z.TotalCapacity,
			AvailableSpots: z.TotalCapacity - int(activeCount),
			PricePerHour:   z.PricePerHour,
		})
	}

	return responses, nil
}

func (s *ZoneService) GetByID(id uint) (*zoneDto.ZoneResponse, error) {
	z, err := s.zoneRepo.FindByID(id)
	if err != nil {
		return nil, ErrZoneNotFound
	}

	activeCount, _ := s.reservationQuery.CountActiveByZoneID(z.ID)

	return &zoneDto.ZoneResponse{
		ID:             z.ID,
		Name:           z.Name,
		Type:           z.Type,
		TotalCapacity:  z.TotalCapacity,
		AvailableSpots: z.TotalCapacity - int(activeCount),
		PricePerHour:   z.PricePerHour,
	}, nil
}
