package prescriptions

import (
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/prescriptions")
	group.Use(auth)
	group.POST("", middleware.RequireRoles(users.RoleDoctor.String()), handler.AddPrescription)
	group.POST("/:prescriptionId/reminders", middleware.RequireRoles(users.RoleDoctor.String()), handler.ScheduleReminders)
	group.GET("/patients/:patientId", middleware.RequireRoles(users.RolePatient.String(), users.RoleDoctor.String()), handler.ListByPatient)
}
