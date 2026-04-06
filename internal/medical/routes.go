package medical

import (
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/medical")
	group.Use(auth)
	group.POST("/consultations", middleware.RequireRoles(users.RoleDoctor.String()), handler.AddConsultation)
	group.GET("/patients/:patientId/records", middleware.RequireRoles(users.RolePatient.String(), users.RoleDoctor.String()), handler.ListPatientRecords)
}
