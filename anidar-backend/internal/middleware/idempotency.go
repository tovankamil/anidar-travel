package middleware

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type idempotencyEntry struct {
	inFlight    bool
	statusCode  int
	contentType string
	body        []byte
	expiresAt   time.Time
}

type idempotencyResponseWriter struct {
	gin.ResponseWriter
	body       bytes.Buffer
	statusCode int
	written    bool
}

func (w *idempotencyResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.written = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *idempotencyResponseWriter) Write(data []byte) (int, error) {
	if !w.written {
		w.statusCode = http.StatusOK
		w.written = true
	}
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *idempotencyResponseWriter) WriteString(s string) (int, error) {
	if !w.written {
		w.statusCode = http.StatusOK
		w.written = true
	}
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func (w *idempotencyResponseWriter) Status() int {
	if w.written {
		return w.statusCode
	}
	return w.ResponseWriter.Status()
}

// IdempotencyKeyMiddleware prevents duplicate processing of mutating requests
// (POST, PUT, PATCH) that carry an Idempotency-Key header within the given TTL.
func IdempotencyKeyMiddleware(ttl time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	entries := make(map[string]*idempotencyEntry)

	return func(c *gin.Context) {
		method := c.Request.Method
		if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch {
			c.Next()
			return
		}

		idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		if idempotencyKey == "" {
			c.Next()
			return
		}

		actor := c.ClientIP()
		if uid, exists := c.Get(CtxUserID); exists && uid != nil {
			if uidStr := strings.TrimSpace(fmt.Sprint(uid)); uidStr != "" && uidStr != "<nil>" {
				actor = uidStr
			}
		}

		cacheKey := actor + ":" + method + ":" + c.Request.URL.Path + ":" + idempotencyKey
		now := time.Now()

		mu.Lock()
		if existing, ok := entries[cacheKey]; ok {
			if existing.inFlight {
				mu.Unlock()
				c.AbortWithStatusJSON(http.StatusConflict, gin.H{
					"success": false,
					"message": "Permintaan dengan Idempotency-Key ini sedang diproses",
				})
				return
			}
			if now.Before(existing.expiresAt) {
				statusCode := existing.statusCode
				contentType := existing.contentType
				bodyCopy := append([]byte(nil), existing.body...)
				mu.Unlock()

				c.Header("X-Idempotency-Replayed", "true")
				if contentType == "" {
					contentType = "application/json; charset=utf-8"
				}
				c.Data(statusCode, contentType, bodyCopy)
				c.Abort()
				return
			}
			delete(entries, cacheKey)
		}

		if len(entries) > 1000 {
			for k, v := range entries {
				if !v.inFlight && !now.Before(v.expiresAt) {
					delete(entries, k)
				}
			}
		}

		entry := &idempotencyEntry{inFlight: true}
		entries[cacheKey] = entry
		mu.Unlock()

		captureWriter := &idempotencyResponseWriter{
			ResponseWriter: c.Writer,
			statusCode:     http.StatusOK,
		}
		c.Writer = captureWriter

		completed := false
		defer func() {
			if !completed {
				mu.Lock()
				if cur, ok := entries[cacheKey]; ok && cur == entry {
					delete(entries, cacheKey)
				}
				mu.Unlock()
			}
		}()

		c.Next()
		completed = true

		statusCode := captureWriter.Status()
		mu.Lock()
		if statusCode < http.StatusInternalServerError {
			entry.inFlight = false
			entry.statusCode = statusCode
			entry.contentType = captureWriter.Header().Get("Content-Type")
			entry.body = append([]byte(nil), captureWriter.body.Bytes()...)
			entry.expiresAt = time.Now().Add(ttl)
		} else {
			if cur, ok := entries[cacheKey]; ok && cur == entry {
				delete(entries, cacheKey)
			}
		}
		mu.Unlock()
	}
}
