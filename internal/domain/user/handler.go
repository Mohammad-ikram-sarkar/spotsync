package user

import (
	"net/http"
	"spotsync/internal/httpresponse"
	"spotsync/internal/middlewares"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userService *UserService
}

func NewUserHandler(userService *UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetProfile(c echo.Context) error {
	userID, _ := c.Get(middlewares.ContextUserID).(uint)

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		return httpresponse.Error(c, http.StatusNotFound, "user not found", nil)
	}

	return httpresponse.Success(c, http.StatusOK, "profile retrieved", map[string]interface{}{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}
