package medical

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

func (h *Handler) AddConsultation(c *gin.Context) {
	var req AddConsultationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	doctorUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	record, err := h.service.AddConsultation(c.Request.Context(), doctorUserID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrMedicalAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, record)
}

func (h *Handler) ListPatientRecords(c *gin.Context) {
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
	items, total, err := h.service.ListPatientRecords(c.Request.Context(), requesterUserID, middleware.CurrentUserRole(c), patientID, opts)
	if err != nil {
		switch {
		case errors.Is(err, ErrMedicalAccessDenied):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, items, opts.BuildMeta(total))
}
