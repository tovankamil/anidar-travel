package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// Recovery returns a panic recovery middleware that outputs clean JSON
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())
				log.Printf("[PANIC RECOVERED] %v\nStack trace:\n%s", r, stack)

				utils.JSONError(
					c,
					http.StatusInternalServerError,
					"Terjadi kendala internal pada server. Silakan hubungi dukungan teknis.",
					nil,
				)
				c.Abort()
			}
		}()
		c.Next()
	}
}
