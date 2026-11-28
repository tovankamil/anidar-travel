package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type activityLogger struct {
	db        *gorm.DB
	ch        chan domain.ActivityLog
	cacheMu   sync.RWMutex
	userCache map[uuid.UUID]string
}

// ActivityLogMiddleware asynchronously records /api/v1/* requests to activity_logs,
// excluding high-frequency telemetry polling.
func ActivityLogMiddleware(db *gorm.DB) gin.HandlerFunc {
	al := &activityLogger{
		db:        db,
		ch:        make(chan domain.ActivityLog, 1024),
		userCache: make(map[uuid.UUID]string),
	}

	if db != nil {
		go al.worker()
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if !strings.HasPrefix(path, "/api/v1") || path == "/api/v1/admin/it/telemetry" {
			c.Next()
			return
		}

		// Peek identifier on login so unauthenticated login attempts still log the target account
		loginIdentifier := ""
		if path == "/api/v1/auth/login" && c.Request.Body != nil {
			if bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, 8192)); err == nil {
				_ = c.Request.Body.Close()
				c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
				var payload struct {
					Identifier string `json:"identifier"`
				}
				if json.Unmarshal(bodyBytes, &payload) == nil {
					loginIdentifier = strings.TrimSpace(payload.Identifier)
				}
			}
		}

		start := time.Now()
		c.Next()
		latencyMs := float64(time.Since(start).Microseconds()) / 1000.0

		var userIDPtr *uuid.UUID
		if uidVal, exists := c.Get(CtxUserID); exists {
			if uid, ok := uidVal.(uuid.UUID); ok {
				userIDPtr = &uid
			}
		}

		role := ""
		if roleVal, exists := c.Get(CtxRole); exists {
			if r, ok := roleVal.(string); ok {
				role = r
			}
		}

		username := al.resolveUsername(userIDPtr, loginIdentifier)
		action := truncateString(c.Request.Method+" "+path, 150)

		entry := domain.ActivityLog{
			UserID:     userIDPtr,
			Username:   truncateString(username, 150),
			Role:       truncateString(role, 30),
			IPAddress:  truncateString(c.ClientIP(), 64),
			UserAgent:  c.Request.UserAgent(),
			Method:     truncateString(c.Request.Method, 10),
			Path:       path,
			StatusCode: c.Writer.Status(),
			LatencyMs:  latencyMs,
			Action:     action,
			CreatedAt:  time.Now(),
		}
		if cfLoc, ok := utils.ExtractGeoFromHeaders(c); ok {
			entry.Country = truncateString(cfLoc.Country, 100)
			entry.CountryCode = truncateString(cfLoc.CountryCode, 16)
			entry.Region = truncateString(cfLoc.Region, 100)
			entry.City = truncateString(cfLoc.City, 100)
		}

		if al.db != nil {
			select {
			case al.ch <- entry:
			default:
				// Drop if buffer full to avoid blocking API requests
			}
		}
	}
}

func (al *activityLogger) resolveUsername(userID *uuid.UUID, fallback string) string {
	if userID == nil {
		if fallback != "" {
			return fallback
		}
		return "anonymous"
	}

	al.cacheMu.RLock()
	cached, ok := al.userCache[*userID]
	al.cacheMu.RUnlock()
	if ok {
		return cached
	}

	if al.db == nil {
		return userID.String()
	}

	var u struct {
		Name  string
		Email string
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	if err := al.db.WithContext(ctx).Table("users").Select("name, email").Where("id = ?", *userID).Take(&u).Error; err == nil {
		display := u.Email
		if u.Name != "" && u.Email != "" {
			display = u.Name + " (" + u.Email + ")"
		} else if u.Name != "" {
			display = u.Name
		}
		al.cacheMu.Lock()
		al.userCache[*userID] = display
		al.cacheMu.Unlock()
		return display
	}

	return userID.String()
}

func (al *activityLogger) worker() {
	for entry := range al.ch {
		if entry.Country == "" && entry.IPAddress != "" {
			if w := GetDefaultWAF(); w != nil && w.GeoResolver() != nil {
				loc := w.GeoResolver().Resolve(entry.IPAddress)
				entry.Country = truncateString(loc.Country, 100)
				entry.CountryCode = truncateString(loc.CountryCode, 16)
				entry.Region = truncateString(loc.Region, 100)
				entry.City = truncateString(loc.City, 100)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = al.db.WithContext(ctx).Create(&entry).Error
		cancel()
	}
}
