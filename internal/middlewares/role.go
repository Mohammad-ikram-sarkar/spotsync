package middlewares

import (
	"net/http"
	"spotsync/internal/httpresponse"

	"github.com/labstack/echo/v4"
)

func AdminOnly() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, ok := c.Get(ContextRole).(string)
			if !ok || role != "admin" {
				return httpresponse.Error(c, http.StatusForbidden, "admin access required", nil)
			}
			return next(c)
		}
	}
}
