package patients

import (
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/patients")
	group.Use(auth)
	group.POST("/profile", middleware.RequireRoles(users.RolePatient.String()), handler.CreateProfile)
	group.GET("/me", middleware.RequireRoles(users.RolePatient.String()), handler.GetMine)
	group.GET("/:patientId", middleware.RequireRoles(users.RolePatient.String(), users.RoleDoctor.String()), handler.GetByID)
	group.POST("/:patientId/link-doctor", middleware.RequireRoles(users.RoleDoctor.String()), handler.LinkDoctor)
}
