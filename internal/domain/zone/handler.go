package zone

import (
	"errors"
	"net/http"
	"strconv"
	zoneDto "spotsync/internal/domain/zone/dto"
	"spotsync/internal/httpresponse"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ZoneHandler struct {
	zoneService *ZoneService
	validate    *validator.Validate
}

func NewZoneHandler(zoneService *ZoneService) *ZoneHandler {
	return &ZoneHandler{
		zoneService: zoneService,
		validate:    validator.New(),
	}
}

func (h *ZoneHandler) Create(c echo.Context) error {
	var req zoneDto.CreateZoneRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := h.validate.Struct(req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	result, err := h.zoneService.Create(req)
	if err != nil {
		return httpresponse.Error(c, http.StatusInternalServerError, "failed to create zone", err.Error())
	}

	return httpresponse.Success(c, http.StatusCreated, "zone created successfully", result)
}

func (h *ZoneHandler) GetAll(c echo.Context) error {
	zones, err := h.zoneService.GetAll()
	if err != nil {
		return httpresponse.Error(c, http.StatusInternalServerError, "failed to fetch zones", err.Error())
	}

	return httpresponse.Success(c, http.StatusOK, "zones retrieved successfully", zones)
}

func (h *ZoneHandler) GetByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "invalid zone id", nil)
	}

	zone, err := h.zoneService.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, ErrZoneNotFound) {
			return httpresponse.Error(c, http.StatusNotFound, err.Error(), nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "failed to fetch zone", err.Error())
	}

	return httpresponse.Success(c, http.StatusOK, "zone retrieved successfully", zone)
}
