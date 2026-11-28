package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	startTime         = time.Now()
	totalRequests     atomic.Int64
	totalServerErrors atomic.Int64
	totalClientErrors atomic.Int64
	jsonLogger        = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
)

// RequestIDAndStructuredLog assigns an X-Request-ID correlation header,
// records Prometheus counters, and emits structured JSON logs via log/slog.
func RequestIDAndStructuredLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Set("request_id", reqID)
		c.Writer.Header().Set("X-Request-ID", reqID)

		c.Next()

		latencyMs := float64(time.Since(start).Microseconds()) / 1000.0
		status := c.Writer.Status()

		totalRequests.Add(1)
		if status >= 500 {
			totalServerErrors.Add(1)
		} else if status >= 400 {
			totalClientErrors.Add(1)
		}

		// Skip noisy static asset logs; log API, health, and error requests
		path := c.Request.URL.Path
		if len(path) >= 4 && path[:4] == "/api" || path == "/health" || path == "/metrics" || status >= 400 {
			jsonLogger.Info("http_request",
				slog.String("request_id", reqID),
				slog.String("method", c.Request.Method),
				slog.String("path", path),
				slog.Int("status", status),
				slog.Float64("latency_ms", latencyMs),
				slog.String("client_ip", c.ClientIP()),
			)
		}
	}
}

// SecurityHeaders adds baseline HTTP security headers including CSP to all responses.
func SecurityHeaders() gin.HandlerFunc {
	const cspPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline' https://unpkg.com; style-src 'self' 'unsafe-inline' https://unpkg.com https://fonts.googleapis.com; font-src 'self' data: https://fonts.gstatic.com; img-src 'self' data: blob: https:; media-src 'self' blob: data:; connect-src 'self' https:; frame-ancestors 'none'; object-src 'none'; base-uri 'self'"
	return func(c *gin.Context) {
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		c.Writer.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Writer.Header().Set("Content-Security-Policy", cspPolicy)
		c.Next()
	}
}

// MetricsAccessGuard restricts /metrics to loopback scrapers (127.0.0.1 / ::1) or admin_it/super_admin JWTs.
func MetricsAccessGuard(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "127.0.0.1" || ip == "::1" {
			c.Next()
			return
		}
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if claims, err := utils.ValidateToken(tokenStr, jwtSecret); err == nil {
				if claims.Role == "admin_it" || claims.Role == "super_admin" {
					c.Next()
					return
				}
			}
		}
		utils.JSONForbidden(c, "Akses ditolak: /metrics hanya untuk scraper lokal atau admin_it/super_admin")
	}
}

// MetricsHandler exposes runtime and database pool metrics in Prometheus text exposition format.
func MetricsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		uptime := time.Since(startTime).Seconds()
		openConns := 0
		inUseConns := 0
		idleConns := 0

		if db != nil {
			if sqlDB, err := db.DB(); err == nil {
				stats := sqlDB.Stats()
				openConns = stats.OpenConnections
				inUseConns = stats.InUse
				idleConns = stats.Idle
			}
		}

		body := fmt.Sprintf(
			"# HELP anidar_uptime_seconds Total server uptime in seconds.\n"+
				"# TYPE anidar_uptime_seconds gauge\n"+
				"anidar_uptime_seconds %.2f\n"+
				"# HELP anidar_http_requests_total Total HTTP requests handled.\n"+
				"# TYPE anidar_http_requests_total counter\n"+
				"anidar_http_requests_total %d\n"+
				"# HELP anidar_http_client_errors_total Total 4xx HTTP responses.\n"+
				"# TYPE anidar_http_client_errors_total counter\n"+
				"anidar_http_client_errors_total %d\n"+
				"# HELP anidar_http_server_errors_total Total 5xx HTTP responses.\n"+
				"# TYPE anidar_http_server_errors_total counter\n"+
				"anidar_http_server_errors_total %d\n"+
				"# HELP anidar_db_open_connections Current open PostgreSQL connections.\n"+
				"# TYPE anidar_db_open_connections gauge\n"+
				"anidar_db_open_connections %d\n"+
				"# HELP anidar_db_in_use_connections Current in-use PostgreSQL connections.\n"+
				"# TYPE anidar_db_in_use_connections gauge\n"+
				"anidar_db_in_use_connections %d\n"+
				"# HELP anidar_db_idle_connections Current idle PostgreSQL connections.\n"+
				"# TYPE anidar_db_idle_connections gauge\n"+
				"anidar_db_idle_connections %d\n",
			uptime,
			totalRequests.Load(),
			totalClientErrors.Load(),
			totalServerErrors.Load(),
			openConns,
			inUseConns,
			idleConns,
		)

		c.Data(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(body))
	}
}

// GetObservabilitySnapshot returns uptime and atomic HTTP request/error counters.
func GetObservabilitySnapshot() (uptimeSec float64, reqs, clientErrs, serverErrs int64) {
	return time.Since(startTime).Seconds(),
		totalRequests.Load(),
		totalClientErrors.Load(),
		totalServerErrors.Load()
}
