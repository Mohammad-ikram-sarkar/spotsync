package zone

import (
	"spotsync/internal/middlewares"

	"github.com/labstack/echo/v4"
)

func RegisterZoneRoutes(g *echo.Group, handler *ZoneHandler, jwtSecret string) {
	zones := g.Group("/zones")
	zones.GET("", handler.GetAll)
	zones.GET("/:id", handler.GetByID)
	zones.POST("", handler.Create, middlewares.JWTAuth(jwtSecret), middlewares.AdminOnly())
}
