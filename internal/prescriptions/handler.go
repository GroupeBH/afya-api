package prescriptions

import (
	"errors"
	"net/http"

	"github.com/afya/afya-api/middleware"
	"github.com/afya/afya-api/pkg/pagination"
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

func (h *Handler) AddPrescription(c *gin.Context) {
	var req AddPrescriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	doctorUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	prescription, err := h.service.AddPrescription(c.Request.Context(), doctorUserID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPrescriptionAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, prescription)
}

func (h *Handler) ScheduleReminders(c *gin.Context) {
	var req ScheduleRemindersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	doctorUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	prescriptionID, err := primitive.ObjectIDFromHex(c.Param("prescriptionId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid prescription id")
		return
	}

	prescription, err := h.service.ScheduleReminders(c.Request.Context(), doctorUserID, prescriptionID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPrescriptionAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrPrescriptionNotFound):
			response.Error(c, http.StatusNotFound, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusOK, prescription)
}

func (h *Handler) ListByPatient(c *gin.Context) {
	requesterUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	patientID, err := primitive.ObjectIDFromHex(c.Param("patientId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid patient id")
		return
	}

	opts := pagination.FromQuery(c)
	items, total, err := h.service.ListByPatient(c.Request.Context(), requesterUserID, middleware.CurrentUserRole(c), patientID, opts)
	if err != nil {
		switch {
		case errors.Is(err, ErrPrescriptionAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, items, opts.BuildMeta(total))
}
