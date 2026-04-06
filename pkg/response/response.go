package response

import "github.com/gin-gonic/gin"

type Envelope struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
	Error   any  `json:"error,omitempty"`
	Meta    any  `json:"meta,omitempty"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{
		Success: true,
		Data:    data,
	})
}

func SuccessWithMeta(c *gin.Context, status int, data, meta any) {
	c.JSON(status, Envelope{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

func Error(c *gin.Context, status int, err any) {
	c.JSON(status, Envelope{
		Success: false,
		Error:   err,
	})
}
