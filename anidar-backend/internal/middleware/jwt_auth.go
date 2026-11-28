package middleware

import (
	"errors"
	"strings"

	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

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

		// Inject verified claims into Gin Context for downstream handlers and guards
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxRole, claims.Role)
		c.Set(CtxAgentID, claims.AgentID)
		c.Set(CtxHasCompletedUmrah, claims.HasCompletedUmrah)
		c.Set(CtxClaims, claims)

		c.Next()
	}
}
