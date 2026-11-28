package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	count     int
	expiresAt time.Time
}

// RateLimiter enforces a thread-safe per-IP request limit within a fixed time window.
func RateLimiter(maxRequests int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		buckets = make(map[string]*rateBucket)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		b, exists := buckets[ip]
		if !exists || now.After(b.expiresAt) {
			buckets[ip] = &rateBucket{
				count:     1,
				expiresAt: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if b.count >= maxRequests {
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Terlalu banyak percobaan. Silakan tunggu beberapa saat sebelum mencoba lagi.",
				"error":   "rate_limit_exceeded",
			})
			return
		}

		b.count++
		mu.Unlock()
		c.Next()
	}
}
