package user

import (
	"spotsync/internal/middlewares"

	"github.com/labstack/echo/v4"
)

func RegisterUserRoutes(g *echo.Group, handler *UserHandler, jwtSecret string) {
	users := g.Group("/users", middlewares.JWTAuth(jwtSecret))
	users.GET("/profile", handler.GetProfile)
}
