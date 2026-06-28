package reservation

import (
	"spotsync/internal/middlewares"

	"github.com/labstack/echo/v4"
)

func RegisterReservationRoutes(g *echo.Group, handler *ReservationHandler, jwtSecret string) {
	reservations := g.Group("/reservations", middlewares.JWTAuth(jwtSecret))
	reservations.POST("", handler.Create)
	reservations.GET("/my-reservations", handler.GetMyReservations)
	reservations.DELETE("/:id", handler.Cancel)
	reservations.GET("", handler.GetAll, middlewares.AdminOnly())
}
