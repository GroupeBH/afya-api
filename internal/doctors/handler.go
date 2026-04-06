package doctors

import (
	"errors"
	"net/http"

	"github.com/afya/afya-api/middleware"
	"github.com/afya/afya-api/pkg/pagination"
	"github.com/afya/afya-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateProfile(c *gin.Context) {
	var req CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	doctor, err := h.service.CreateProfile(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrProfileExists):
			response.Error(c, http.StatusConflict, err.Error())
		case errors.Is(err, ErrInvalidDoctorRole):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, doctor)
}

func (h *Handler) GetMine(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	doctor, err := h.service.GetMine(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrDoctorNotFound) {
			response.Error(c, http.StatusNotFound, err.Error())
			return
		}

		response.Error(c, http.StatusInternalServerError, "failed to fetch doctor profile")
		return
	}

	response.Success(c, http.StatusOK, doctor)
}

func (h *Handler) ListPatients(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	opts := pagination.FromQuery(c)
	items, total, err := h.service.ListPatients(c.Request.Context(), userID, opts)
	if err != nil {
		if errors.Is(err, ErrDoctorNotFound) {
			response.Error(c, http.StatusNotFound, err.Error())
			return
		}

		response.Error(c, http.StatusInternalServerError, "failed to list patients")
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, items, opts.BuildMeta(total))
}
