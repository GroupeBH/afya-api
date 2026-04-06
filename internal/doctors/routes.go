package doctors

import (
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/doctors")
	group.Use(auth, middleware.RequireRoles(users.RoleDoctor.String()))
	group.POST("/profile", handler.CreateProfile)
	group.GET("/me", handler.GetMine)
	group.GET("/patients", handler.ListPatients)
}
