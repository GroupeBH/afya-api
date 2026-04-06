package chat

import (
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/chat")
	group.Use(auth, middleware.RequireRoles(users.RolePatient.String(), users.RoleDoctor.String()))
	group.POST("/messages", handler.SendMessage)
	group.GET("/conversations/:otherUserId", handler.GetConversation)
}
