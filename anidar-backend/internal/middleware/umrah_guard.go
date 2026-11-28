package middleware

import (
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// RequireUmrahCompleted verifies that the agent has completed Umrah pilgrimage
// Requirement for monetary withdrawal / fee disbursement (Anti-Gharar & Sharia compliance)
func RequireUmrahCompleted() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, _ := c.Get(CtxRole)
		userRole, _ := roleVal.(string)

		// Super Admin bypasses Umrah restriction for system administration
		if userRole == "super_admin" {
			c.Next()
			return
		}

		hasUmrahVal, exists := c.Get(CtxHasCompletedUmrah)
		if !exists {
			utils.JSONForbidden(c, "Akses ditolak: data kepatuhan umroh mitra tidak ditemukan")
			return
		}

		hasUmrah, ok := hasUmrahVal.(bool)
		if !ok || !hasUmrah {
			utils.JSONForbidden(c, "Syarat penarikan dana: Mitra wajib telah menyelesaikan ibadah Umroh (has_completed_umrah = true) demi kepatuhan syariah dan regulasi internal Anidar Travel.")
			return
		}

		c.Next()
	}
}
