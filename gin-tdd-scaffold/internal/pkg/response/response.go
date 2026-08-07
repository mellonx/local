// Package response standardizes JSON API responses.
package response

import "github.com/gin-gonic/gin"

// Body is the envelope for all API responses.
type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// OK writes a 2xx success payload.
func OK(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Body{Code: 0, Message: "ok", Data: data})
}

// Error writes an error payload with the given HTTP status.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, Body{Code: status, Message: message})
}
