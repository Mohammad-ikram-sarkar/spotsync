package reservation

import (
	"errors"
	"net/http"
	"strconv"
	reservationDto "spotsync/internal/domain/reservation/dto"
	"spotsync/internal/httpresponse"
	"spotsync/internal/middlewares"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ReservationHandler struct {
	reservationService *ReservationService
	validate           *validator.Validate
}

func NewReservationHandler(reservationService *ReservationService) *ReservationHandler {
	return &ReservationHandler{
		reservationService: reservationService,
		validate:           validator.New(),
	}
}

func (h *ReservationHandler) Create(c echo.Context) error {
	userID, _ := c.Get(middlewares.ContextUserID).(uint)

	var req reservationDto.CreateReservationRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := h.validate.Struct(req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	result, err := h.reservationService.Create(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrZoneNotFound):
			return httpresponse.Error(c, http.StatusNotFound, err.Error(), nil)
		case errors.Is(err, ErrZoneFull):
			return httpresponse.Error(c, http.StatusConflict, err.Error(), nil)
		default:
			return httpresponse.Error(c, http.StatusInternalServerError, "failed to create reservation", err.Error())
		}
	}

	return httpresponse.Success(c, http.StatusCreated, "reservation created successfully", result)
}

func (h *ReservationHandler) GetMyReservations(c echo.Context) error {
	userID, _ := c.Get(middlewares.ContextUserID).(uint)

	reservations, err := h.reservationService.GetMyReservations(userID)
	if err != nil {
		return httpresponse.Error(c, http.StatusInternalServerError, "failed to fetch reservations", err.Error())
	}

	return httpresponse.Success(c, http.StatusOK, "reservations retrieved successfully", reservations)
}

func (h *ReservationHandler) Cancel(c echo.Context) error {
	userID, _ := c.Get(middlewares.ContextUserID).(uint)

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid reservation id", nil)
	}

	err = h.reservationService.Cancel(userID, uint(id))
	if err != nil {
		switch {
		case errors.Is(err, ErrReservationNotFound):
			return httpresponse.Error(c, http.StatusNotFound, err.Error(), nil)
		case errors.Is(err, ErrForbidden):
			return httpresponse.Error(c, http.StatusForbidden, "you can only cancel your own reservations", nil)
		default:
			return httpresponse.Error(c, http.StatusInternalServerError, "failed to cancel reservation", err.Error())
		}
	}

	return httpresponse.Success(c, http.StatusOK, "reservation cancelled successfully", nil)
}

func (h *ReservationHandler) GetAll(c echo.Context) error {
	reservations, err := h.reservationService.GetAll()
	if err != nil {
		return httpresponse.Error(c, http.StatusInternalServerError, "failed to fetch reservations", err.Error())
	}

	return httpresponse.Success(c, http.StatusOK, "reservations retrieved successfully", reservations)
}
