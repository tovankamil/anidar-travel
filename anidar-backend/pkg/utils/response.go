package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response standardizes JSON response format across all endpoints
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// JSONSuccess returns a standard 2xx JSON response
func JSONSuccess(c *gin.Context, httpCode int, message string, data interface{}) {
	c.JSON(httpCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// JSONError returns a standard 4xx/5xx JSON error response
func JSONError(c *gin.Context, httpCode int, message string, errDetail interface{}) {
	var errOut interface{}
	if err, ok := errDetail.(error); ok {
		errOut = err.Error()
	} else {
		errOut = errDetail
	}

	c.JSON(httpCode, Response{
		Success: false,
		Message: message,
		Error:   errOut,
	})
}

// JSONForbidden is a quick helper for RBAC violations
func JSONForbidden(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusForbidden, Response{
		Success: false,
		Message: message,
	})
}

// JSONUnauthorized is a quick helper for authentication failures
func JSONUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, Response{
		Success: false,
		Message: message,
	})
}
