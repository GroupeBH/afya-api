package patients

import (
	"errors"
	"net/http"

	"github.com/afya/afya-api/middleware"
	"github.com/afya/afya-api/pkg/response"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

	patient, err := h.service.CreateProfile(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrProfileExists):
			response.Error(c, http.StatusConflict, err.Error())
		case errors.Is(err, ErrInvalidPatientRole):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, patient)
}

func (h *Handler) GetMine(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	patient, err := h.service.GetMine(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrPatientNotFound) {
			response.Error(c, http.StatusNotFound, err.Error())
			return
		}

		response.Error(c, http.StatusInternalServerError, "failed to fetch patient profile")
		return
	}

	response.Success(c, http.StatusOK, patient)
}

func (h *Handler) GetByID(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	patientID, err := primitive.ObjectIDFromHex(c.Param("patientId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid patient id")
		return
	}

	patient, err := h.service.GetAccessiblePatient(c.Request.Context(), userID, middleware.CurrentUserRole(c), patientID)
	if err != nil {
		switch {
		case errors.Is(err, ErrPatientAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrPatientNotFound):
			response.Error(c, http.StatusNotFound, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to fetch patient")
		}
		return
	}

	response.Success(c, http.StatusOK, patient)
}

func (h *Handler) LinkDoctor(c *gin.Context) {
	patientID, err := primitive.ObjectIDFromHex(c.Param("patientId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid patient id")
		return
	}

	doctorUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	patient, err := h.service.LinkDoctor(c.Request.Context(), patientID, doctorUserID)
	if err != nil {
		switch {
		case errors.Is(err, ErrPatientNotFound):
			response.Error(c, http.StatusNotFound, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusOK, patient)
}
