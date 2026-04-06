package notifications

import (
	"errors"
	"net/http"

	"github.com/afya/afya-api/middleware"
	"github.com/afya/afya-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterDevice(c *gin.Context) {
	var req RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	device, err := h.service.RegisterDevice(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrDeviceTokenRequired), errors.Is(err, ErrInvalidPlatform):
			response.Error(c, http.StatusBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to register device")
		}
		return
	}

	response.Success(c, http.StatusCreated, device)
}

func (h *Handler) UnregisterDevice(c *gin.Context) {
	var req UnregisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	if err := h.service.UnregisterDevice(c.Request.Context(), userID, req.DeviceToken); err != nil {
		switch {
		case errors.Is(err, ErrDeviceTokenRequired):
			response.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrDeviceTokenNotFound):
			response.Error(c, http.StatusNotFound, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to unregister device")
		}
		return
	}

	response.Success(c, http.StatusOK, gin.H{"unregistered": true})
}
