package middleware

import (
	"errors"
	"strings"
	"sync"
	"time"

	"anidar-backend/internal/cache"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

var (
	sessionStoreMu sync.RWMutex
	defaultSession *cache.SessionStore
)

// SetDefaultSessionStore registers the Redis/in-memory session store for JWT revocation checks.
func SetDefaultSessionStore(store *cache.SessionStore) {
	sessionStoreMu.Lock()
	defaultSession = store
	sessionStoreMu.Unlock()
}

func getDefaultSessionStore() *cache.SessionStore {
	sessionStoreMu.RLock()
	s := defaultSession
	sessionStoreMu.RUnlock()
	return s
}

const (
	CtxUserID            = "userID"
	CtxRole              = "role"
	CtxAgentID           = "agentID"
	CtxHasCompletedUmrah = "hasCompletedUmrah"
	CtxClaims            = "claims"
)

// JWTAuth validates the Bearer Access Token in Authorization header
func JWTAuth(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.JSONUnauthorized(c, "Header otentikasi 'Authorization: Bearer <token>' diperlukan")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			utils.JSONUnauthorized(c, "Format header otentikasi tidak valid. Gunakan format 'Bearer <token>'")
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		claims, err := utils.ValidateToken(tokenString, secretKey)
		if err != nil {
			if !errors.Is(err, utils.ErrExpiredToken) {
				RecordSecurityEvent(c, "JWT_TAMPER", "high", "Invalid or tampered JWT token: "+err.Error(), true)
			}
			utils.JSONUnauthorized(c, err.Error())
			return
		}

		if claims.TokenType != utils.TokenTypeAccess {
			RecordSecurityEvent(c, "JWT_TAMPER", "high", "Invalid JWT token type: "+claims.TokenType, true)
			utils.JSONUnauthorized(c, "Token yang diberikan bukan access token yang sah")
			return
		}

		if store := getDefaultSessionStore(); store != nil {
			var issuedAt time.Time
			if claims.IssuedAt != nil {
				issuedAt = claims.IssuedAt.Time
			}
			if store.IsTokenRevoked(c.Request.Context(), claims.UserID.String(), tokenString, issuedAt) {
				utils.JSONUnauthorized(c, "Sesi Anda telah berakhir atau dicabut. Silakan login kembali.")
				return
			}
			_ = store.TouchOnlinePresence(c.Request.Context(), cache.OnlineUserSession{
				UserID:     claims.UserID.String(),
				Role:       claims.Role,
				IPAddress:  c.ClientIP(),
				LastPath:   c.Request.URL.Path,
				LastSeenAt: time.Now().UTC(),
			}, 5*time.Minute)
		}

		// Inject verified claims into Gin Context for downstream handlers and guards
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxRole, claims.Role)
		c.Set(CtxAgentID, claims.AgentID)
		c.Set(CtxHasCompletedUmrah, claims.HasCompletedUmrah)
		c.Set(CtxClaims, claims)

		c.Next()
	}
}
