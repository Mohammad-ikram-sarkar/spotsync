package httpresponse

import "github.com/labstack/echo/v4"

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func Success(c echo.Context, status int, message string, data interface{}) error {
	return c.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c echo.Context, status int, message string, err interface{}) error {
	resp := Response{
		Success: false,
		Message: message,
	}
	if err != nil {
		resp.Errors = err
	}
	return c.JSON(status, resp)
}
