package http

import (
	"errors"
	"net/http"
	"strconv"

	"anidar-backend/internal/cache"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminITHandler struct {
	svc          service.AdminITService
	sessionStore *cache.SessionStore
}

// NewAdminITHandler instantiates a new AdminITHandler.
func NewAdminITHandler(svc service.AdminITService) *AdminITHandler {
	return &AdminITHandler{svc: svc}
}

// SetSessionStore attaches the Redis/in-memory session store for online user tracking.
func (h *AdminITHandler) SetSessionStore(store *cache.SessionStore) {
	h.sessionStore = store
}

// GetOnlineUsers returns currently online users/Mitra tracked via Redis/SessionStore.
// GET /api/v1/admin/online-users (RBAC: admin_it, super_admin)
func (h *AdminITHandler) GetOnlineUsers(c *gin.Context) {
	roleFilter := c.Query("role")
	var users []cache.OnlineUserSession
	if h.sessionStore != nil {
		users = h.sessionStore.ListOnlineUsers(c.Request.Context(), roleFilter)
	}
	if users == nil {
		users = []cache.OnlineUserSession{}
	}

	mitraOnline := 0
	for i := range users {
		if users[i].Role == domain.RoleAgent || users[i].Role == domain.RoleJamaah {
			mitraOnline++
		}
		if users[i].Country == "" && users[i].IPAddress != "" {
			geo := h.svc.ResolveClientGeo(users[i].IPAddress)
			users[i].Country = geo.Country
			users[i].City = geo.City
		}
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar mitra & user online berhasil dimuat", gin.H{
		"total_online": len(users),
		"mitra_online": mitraOnline,
		"users":        users,
	})
}

// GetPublicLocale detects the client's geolocation and returns the default UI locale.
// GET /api/v1/public/locale
func (h *AdminITHandler) GetPublicLocale(c *gin.Context) {
	ip := c.ClientIP()

	var geo utils.GeoLocation
	if cfGeo, ok := utils.ExtractGeoFromHeaders(c); ok {
		geo = cfGeo
	} else {
		geo = h.svc.ResolveClientGeo(ip)
	}

	defaultLocale := utils.LocaleForCountry(geo.CountryCode, geo.Region, geo.City)
	resp := domain.PublicLocaleResponse{
		IP:            ip,
		Country:       geo.Country,
		CountryCode:   geo.CountryCode,
		Region:        geo.Region,
		City:          geo.City,
		DefaultLocale: defaultLocale,
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil mendeteksi lokasi dan bahasa default", resp)
}

// GetTelemetry returns real-time server CPU, memory, traffic, DB pool, and WAF telemetry.
// GET /api/v1/admin/it/telemetry
func (h *AdminITHandler) GetTelemetry(c *gin.Context) {
	telemetry, err := h.svc.GetTelemetry(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat telemetri server", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat telemetri server", telemetry)
}

// ListActivityLogs returns paginated API activity logs.
// GET /api/v1/admin/it/activity-logs
func (h *AdminITHandler) ListActivityLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")

	logs, total, err := h.svc.ListActivityLogs(c.Request.Context(), page, limit, search)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat log aktivitas", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat log aktivitas", gin.H{
		"items": logs,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ListWafEvents returns recent WAF security events.
// GET /api/v1/admin/it/waf/events
func (h *AdminITHandler) ListWafEvents(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	threatType := c.Query("threat_type")

	events, total, err := h.svc.ListWafEvents(c.Request.Context(), limit, offset, threatType)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat log WAF", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat log WAF", gin.H{
		"items":  events,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// ListBlockedIPs returns all currently blocked IP addresses.
// GET /api/v1/admin/it/waf/blocked-ips
func (h *AdminITHandler) ListBlockedIPs(c *gin.Context) {
	ips, err := h.svc.ListBlockedIPs(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat daftar IP terblokir", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar IP terblokir", ips)
}

// BlockIP adds an IP address to the WAF blocklist.
// POST /api/v1/admin/it/waf/block-ip
func (h *AdminITHandler) BlockIP(c *gin.Context) {
	var req domain.BlockIPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload blokir IP tidak valid", err.Error())
		return
	}

	adminName := "admin_it"
	if uid, exists := c.Get(middleware.CtxUserID); exists {
		if u, ok := uid.(uuid.UUID); ok {
			adminName = u.String()
		}
	}

	blocked, err := h.svc.BlockIP(c.Request.Context(), req.IPAddress, req.Reason, adminName)
	if err != nil {
		if errors.Is(err, service.ErrInvalidIPAddress) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memblokir IP", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "IP berhasil diblokir oleh WAF", blocked)
}

// UnblockIP removes an IP address from the WAF blocklist.
// POST /api/v1/admin/it/waf/unblock-ip
func (h *AdminITHandler) UnblockIP(c *gin.Context) {
	var req domain.UnblockIPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload buka blokir IP tidak valid", err.Error())
		return
	}

	if err := h.svc.UnblockIP(c.Request.Context(), req.IPAddress); err != nil {
		if errors.Is(err, service.ErrInvalidIPAddress) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal membuka blokir IP", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Blokir IP berhasil dibuka", gin.H{"ip_address": req.IPAddress})
}

// ListTables lists all public PostgreSQL tables with row counts.
// GET /api/v1/admin/it/db/tables
func (h *AdminITHandler) ListTables(c *gin.Context) {
	tables, err := h.svc.ListTables(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat daftar tabel database", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar tabel database", tables)
}

// GetTableRows returns paginated rows for a validated public table.
// GET /api/v1/admin/it/db/tables/:table
func (h *AdminITHandler) GetTableRows(c *gin.Context) {
	table := c.Param("table")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")

	res, err := h.svc.GetTableRows(c.Request.Context(), table, page, limit, search)
	if err != nil {
		if errors.Is(err, service.ErrTableNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat isi tabel", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat isi tabel", res)
}

// InsertRow inserts a new row into a validated public table.
// POST /api/v1/admin/it/db/tables/:table
func (h *AdminITHandler) InsertRow(c *gin.Context) {
	table := c.Param("table")
	var req domain.DBRowMutationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload data tidak valid", err.Error())
		return
	}

	row, err := h.svc.InsertRow(c.Request.Context(), table, req.Data)
	if err != nil {
		if errors.Is(err, service.ErrTableNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		if errors.Is(err, service.ErrInvalidColumn) || errors.Is(err, service.ErrNoFieldsToUpdate) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal menambahkan baris", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusCreated, "Baris berhasil ditambahkan", row)
}

// UpdateRow updates a row by ID in a validated public table.
// PUT /api/v1/admin/it/db/tables/:table/:id
func (h *AdminITHandler) UpdateRow(c *gin.Context) {
	table := c.Param("table")
	id := c.Param("id")
	var req domain.DBRowMutationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload data tidak valid", err.Error())
		return
	}

	row, err := h.svc.UpdateRow(c.Request.Context(), table, id, req.Data)
	if err != nil {
		if errors.Is(err, service.ErrTableNotFound) || errors.Is(err, service.ErrRowNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		if errors.Is(err, service.ErrInvalidColumn) || errors.Is(err, service.ErrNoFieldsToUpdate) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal memperbarui baris", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Baris berhasil diperbarui", row)
}

// DeleteRow deletes a row by ID in a validated public table.
// DELETE /api/v1/admin/it/db/tables/:table/:id
func (h *AdminITHandler) DeleteRow(c *gin.Context) {
	table := c.Param("table")
	id := c.Param("id")

	if err := h.svc.DeleteRow(c.Request.Context(), table, id); err != nil {
		if errors.Is(err, service.ErrTableNotFound) || errors.Is(err, service.ErrRowNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		if errors.Is(err, service.ErrInvalidColumn) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal menghapus baris", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Baris berhasil dihapus", gin.H{"id": id})
}

// GetMyMenus returns the allowed menu keys for the authenticated user's role.
// GET /api/v1/rbac/my-menus
func (h *AdminITHandler) GetMyMenus(c *gin.Context) {
	roleVal, exists := c.Get(middleware.CtxRole)
	if !exists {
		utils.JSONForbidden(c, "Identitas peran tidak ditemukan pada sesi")
		return
	}
	role, ok := roleVal.(string)
	if !ok || role == "" {
		utils.JSONForbidden(c, "Tipe data peran tidak valid")
		return
	}

	res, err := h.svc.GetMyMenus(c.Request.Context(), role)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat daftar menu RBAC", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar menu RBAC", res)
}

// GetRBACMatrix returns the full role-to-menu permission matrix for admin_it.
// GET /api/v1/admin/it/rbac
func (h *AdminITHandler) GetRBACMatrix(c *gin.Context) {
	res, err := h.svc.GetRBACMatrix(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat matriks RBAC", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat matriks RBAC", res)
}

// UpdateRBACMatrix updates the role-to-menu permission matrix (strictly admin_it only).
// PUT /api/v1/admin/it/rbac
func (h *AdminITHandler) UpdateRBACMatrix(c *gin.Context) {
	var req domain.UpdateRBACMatrixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload matriks RBAC tidak valid", err.Error())
		return
	}

	updatedBy := domain.RoleAdminIT
	if uid, exists := c.Get(middleware.CtxUserID); exists {
		if u, ok := uid.(uuid.UUID); ok {
			updatedBy = u.String()
		}
	}

	res, err := h.svc.UpdateRBACMatrix(c.Request.Context(), req.Permissions, updatedBy)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui matriks RBAC", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Matriks RBAC berhasil diperbarui", res)
}

// SuspendUser deactivates a user/Mitra account caught in suspicious activity.
// POST /api/v1/admin/it/security/suspend-user
func (h *AdminITHandler) SuspendUser(c *gin.Context) {
	h.setUserActive(c, false, "Akun pengguna berhasil dinonaktifkan (suspended)")
}

// UnsuspendUser reactivates a previously suspended user/Mitra account.
// POST /api/v1/admin/it/security/unsuspend-user
func (h *AdminITHandler) UnsuspendUser(c *gin.Context) {
	h.setUserActive(c, true, "Akun pengguna berhasil diaktifkan kembali")
}

func (h *AdminITHandler) setUserActive(c *gin.Context, active bool, successMsg string) {
	var req domain.SuspendUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload user_id tidak valid", err.Error())
		return
	}

	user, err := h.svc.SetUserActiveStatus(c.Request.Context(), req.UserID, active)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserID) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if errors.Is(err, service.ErrUserNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status akun pengguna", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, successMsg, user)
}
