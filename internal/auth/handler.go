package auth

import (
	"errors"
	"net/http"
	"spotsync/internal/auth/dto"
	"spotsync/internal/httpresponse"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *AuthService
	validate    *validator.Validate
}

func NewAuthHandler(authService *AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validate:    validator.New(),
	}
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req dto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := h.validate.Struct(req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	result, err := h.authService.Register(req)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			return httpresponse.Error(c, http.StatusConflict, "email already exists", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "registration failed", err.Error())
	}

	return httpresponse.Success(c, http.StatusCreated, "registration successful", result)
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := h.validate.Struct(req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	result, err := h.authService.Login(req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, gorm.ErrRecordNotFound) {
			return httpresponse.Error(c, http.StatusUnauthorized, "invalid credentials", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "login failed", err.Error())
	}

	return httpresponse.Success(c, http.StatusOK, "login successful", result)
}
