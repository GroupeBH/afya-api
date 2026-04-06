package notifications

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, auth gin.HandlerFunc) {
	group := router.Group("/notifications")
	group.Use(auth)
	group.POST("/devices", handler.RegisterDevice)
	group.POST("/devices/unregister", handler.UnregisterDevice)
}
