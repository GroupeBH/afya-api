package auth

import (
	"errors"
	"io"
	"net/http"

	"github.com/afya/afya-api/internal/users"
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

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	payload, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, users.ErrPhoneTaken):
			response.Error(c, http.StatusConflict, err.Error())
		case errors.Is(err, ErrInvalidRole):
			response.Error(c, http.StatusBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to register user")
		}
		return
	}

	response.Success(c, http.StatusCreated, payload)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	payload, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(c, http.StatusUnauthorized, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to login")
		}
		return
	}

	response.Success(c, http.StatusOK, payload)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	payload, err := h.service.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenInvalid), errors.Is(err, ErrRefreshSessionClosed):
			response.Error(c, http.StatusUnauthorized, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to refresh session")
		}
		return
	}

	response.Success(c, http.StatusOK, payload)
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Logout(
		c.Request.Context(),
		middleware.CurrentTokenJTI(c),
		middleware.CurrentTokenExpiry(c),
		req.RefreshToken,
	); err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenInvalid):
			response.Error(c, http.StatusBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, "failed to logout")
		}
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "logout successful"})
}
