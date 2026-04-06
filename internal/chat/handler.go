package chat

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

func (h *Handler) SendMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	senderUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	message, err := h.service.SendMessage(c.Request.Context(), senderUserID, middleware.CurrentUserRole(c), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrConversationNotAllowed):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, message)
}

func (h *Handler) GetConversation(c *gin.Context) {
	requesterUserID, err := middleware.CurrentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid authenticated user")
		return
	}

	otherUserID, err := primitive.ObjectIDFromHex(c.Param("otherUserId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id")
		return
	}

	opts := pagination.FromQuery(c)
	items, total, err := h.service.GetConversation(c.Request.Context(), requesterUserID, middleware.CurrentUserRole(c), otherUserID, opts)
	if err != nil {
		switch {
		case errors.Is(err, ErrConversationNotAllowed):
			response.Error(c, http.StatusForbidden, err.Error())
		default:
			response.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, items, opts.BuildMeta(total))
}
