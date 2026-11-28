package middleware

import (
	"fmt"
	"strings"

	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// RequireRoles restricts access to users possessing at least one of the specified roles
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return requireRoles(true, allowedRoles...)
}

// RequireStrictRoles restricts access strictly to the specified roles without super_admin bypass
func RequireStrictRoles(allowedRoles ...string) gin.HandlerFunc {
	return requireRoles(false, allowedRoles...)
}

func requireRoles(allowSuperAdminBypass bool, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get(CtxRole)
		if !exists {
			utils.JSONForbidden(c, "Akses ditolak: identitas peran tidak ditemukan pada sesi")
			return
		}

		userRole, ok := roleVal.(string)
		if !ok {
			utils.JSONForbidden(c, "Akses ditolak: tipe data peran tidak valid")
			return
		}

		// Super admin always has bypass privilege unless strict role check is enforced
		if allowSuperAdminBypass && userRole == "super_admin" {
			c.Next()
			return
		}

		roleAllowed := false
		for _, allowed := range allowedRoles {
			if strings.EqualFold(userRole, allowed) {
				roleAllowed = true
				break
			}
		}

		if !roleAllowed {
			msg := fmt.Sprintf("Akses ditolak: peran '%s' tidak memiliki wewenang untuk endpoint ini", userRole)
			RecordSecurityEvent(c, "PRIVILEGE_ESCALATION", "high", msg, true)
			utils.JSONForbidden(c, msg)
			return
		}

		c.Next()
	}
}
