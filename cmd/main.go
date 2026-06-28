package main

import (
	"log"
	"spotsync/internal/auth"
	"spotsync/internal/config"
	domainReservation "spotsync/internal/domain/reservation"
	domainUser "spotsync/internal/domain/user"
	domainZone "spotsync/internal/domain/zone"
	"spotsync/internal/server"
)

type reservationCounter struct {
	repo *domainReservation.ReservationRepository
}

func (c *reservationCounter) CountActiveByZoneID(zoneID uint) (int64, error) {
	return c.repo.CountActiveByZoneID(zoneID)
}

type zoneQuerier struct {
	repo *domainZone.ZoneRepository
}

func (q *zoneQuerier) FindByID(id uint) (*domainZone.ParkingZone, error) {
	return q.repo.FindByID(id)
}

func main() {
	env := config.LoadEnv()

	db, err := config.NewDatabase(env)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(
		&domainUser.User{},
		&domainZone.ParkingZone{},
		&domainReservation.Reservation{},
	); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	e := server.New()
	api := e.Group("/api/v1")

	userRepo := domainUser.NewUserRepository(db)
	zoneRepo := domainZone.NewZoneRepository(db)
	reservationRepo := domainReservation.NewReservationRepository(db)

	userService := domainUser.NewUserService(userRepo)
	userHandler := domainUser.NewUserHandler(userService)
	domainUser.RegisterUserRoutes(api, userHandler, env.JWTSecret)

	authService := auth.NewAuthService(userRepo, env.JWTSecret)
	authHandler := auth.NewAuthHandler(authService)
	auth.RegisterAuthRoutes(api, authHandler)

	zoneService := domainZone.NewZoneService(zoneRepo, &reservationCounter{repo: reservationRepo})
	zoneHandler := domainZone.NewZoneHandler(zoneService)
	domainZone.RegisterZoneRoutes(api, zoneHandler, env.JWTSecret)

	reservationService := domainReservation.NewReservationService(reservationRepo, &zoneQuerier{repo: zoneRepo})
	reservationHandler := domainReservation.NewReservationHandler(reservationService)
	domainReservation.RegisterReservationRoutes(api, reservationHandler, env.JWTSecret)

	log.Printf("server starting on port %s", env.Port)
	if err := e.Start(":" + env.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
