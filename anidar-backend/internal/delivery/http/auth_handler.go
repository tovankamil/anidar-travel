package http

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"anidar-backend/internal/cache"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authService  service.AuthService
	sessionStore *cache.SessionStore
}

// NewAuthHandler instantiates a new AuthHandler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// SetSessionStore attaches a Redis/in-memory session store to AuthHandler.
func (h *AuthHandler) SetSessionStore(store *cache.SessionStore) {
	h.sessionStore = store
}

// Register handles agent self-registration
// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format formulir pendaftaran tidak valid", err.Error())
		return
	}

	deviceFP := strings.TrimSpace(c.GetHeader("X-Device-Fingerprint"))
	ipAddr := c.ClientIP()
	ctx := domain.WithDeviceMetadata(c.Request.Context(), deviceFP, ipAddr)

	res, err := h.authService.Register(ctx, &req)
	if err != nil {
		if errors.Is(err, service.ErrDeviceFraudBlocked) {
			utils.JSONError(c, http.StatusForbidden, err.Error(), nil)
			return
		}
		if errors.Is(err, postgres.ErrDuplicateNIK) ||
			errors.Is(err, postgres.ErrDuplicateEmail) ||
			errors.Is(err, postgres.ErrDuplicatePhone) ||
			errors.Is(err, postgres.ErrDuplicateReferral) ||
			errors.Is(err, postgres.ErrUplineNotFound) ||
			errors.Is(err, postgres.ErrInactiveUpline) {
			utils.JSONError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses pendaftaran", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Pendaftaran mitra berhasil. Selamat bergabung di Ekosistem Anidar Travel!", res)
}

// Login handles authentication for all roles
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format kredensial tidak valid", err.Error())
		return
	}

	res, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			if waf := middleware.GetDefaultWAF(); waf != nil {
				waf.RecordFailedLogin(c.ClientIP(), req.Identifier, c.GetHeader("CF-IPCountry"))
			}
			utils.JSONError(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}
		if errors.Is(err, service.ErrAccountInactive) {
			if waf := middleware.GetDefaultWAF(); waf != nil {
				waf.RecordFailedLogin(c.ClientIP(), req.Identifier, c.GetHeader("CF-IPCountry"))
			}
			utils.JSONForbidden(c, err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal melakukan proses masuk", err.Error())
		return
	}

	if h.sessionStore != nil && res != nil && res.AccessToken != "" {
		_ = h.sessionStore.SetUserSession(
			c.Request.Context(),
			res.User.ID.String(),
			res.User.Role,
			res.AccessToken,
			c.ClientIP(),
			c.GetHeader("User-Agent"),
			24*time.Hour,
		)
		_ = h.sessionStore.TouchOnlinePresence(
			c.Request.Context(),
			cache.OnlineUserSession{
				UserID:     res.User.ID.String(),
				Name:       res.User.Name,
				Email:      res.User.Email,
				Role:       res.User.Role,
				IPAddress:  c.ClientIP(),
				LastPath:   "/api/v1/auth/login",
				LastSeenAt: time.Now().UTC(),
			},
			5*time.Minute,
		)
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil masuk ke dalam sistem Anidar Travel", res)
}

// Logout revokes the caller's active JWT session in Redis.
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if userIDVal, exists := c.Get(middleware.CtxUserID); exists {
		if uid, ok := userIDVal.(uuid.UUID); ok && h.sessionStore != nil {
			if tokenString != "" {
				_ = h.sessionStore.RevokeToken(c.Request.Context(), uid.String(), tokenString, 24*time.Hour)
			}
			_ = h.sessionStore.RemoveOnlinePresence(c.Request.Context(), uid.String())
		}
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil keluar dan mencabut sesi Redis", nil)
}

// Refresh handles renewing access tokens using a refresh token
// POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req domain.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format refresh token tidak valid", err.Error())
		return
	}

	res, err := h.authService.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) || errors.Is(err, utils.ErrExpiredToken) || errors.Is(err, utils.ErrInvalidToken) {
			utils.JSONUnauthorized(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrAccountInactive) {
			utils.JSONForbidden(c, err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui token otentikasi", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Token otentikasi berhasil diperbarui", res)
}

// GetMe retrieves the authenticated user's detailed profile
// GET /api/v1/auth/me (Protected)
func (h *AuthHandler) GetMe(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format identitas sesi tidak valid")
		return
	}

	profile, err := h.authService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusNotFound, "Data profil pengguna tidak ditemukan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat profil pengguna", profile)
}

// UpdateProfile updates the authenticated user's profile (and agent bank/NIK info if applicable)
// PUT /api/v1/auth/profile (Protected)
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format identitas sesi tidak valid")
		return
	}

	var req domain.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format data profil tidak valid", err.Error())
		return
	}

	profile, err := h.authService.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		if errors.Is(err, postgres.ErrDuplicatePhone) || errors.Is(err, postgres.ErrDuplicateNIK) {
			utils.JSONError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui profil pengguna", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Profil berhasil diperbarui", profile)
}

// ChangePassword changes the authenticated user's password after verifying the current password
// PUT /api/v1/auth/password (Protected)
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format identitas sesi tidak valid")
		return
	}

	var req domain.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ubah kata sandi tidak valid", err.Error())
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userID, &req); err != nil {
		if errors.Is(err, service.ErrInvalidCurrentPassword) || errors.Is(err, service.ErrPasswordTooShort) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if errors.Is(err, postgres.ErrUserNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui kata sandi", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Kata sandi berhasil diperbarui", nil)
}
