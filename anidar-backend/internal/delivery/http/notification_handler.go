package http

import (
	"net/http"
	"strconv"
	"strings"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notificationService service.NotificationService
}

// NewNotificationHandler instantiates a new NotificationHandler
func NewNotificationHandler(notificationService service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
	}
}

// ListLogs returns notification audit logs filtered by channel, event_type, and status
// GET /api/v1/admin/notifications (RBAC: super_admin, finance)
func (h *NotificationHandler) ListLogs(c *gin.Context) {
	channel := c.Query("channel")
	eventType := c.Query("event_type")
	status := c.Query("status")

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	logs, err := h.notificationService.ListLogs(c.Request.Context(), channel, eventType, status, limit, offset)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat log notifikasi", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Log notifikasi berhasil dimuat", gin.H{
		"items":  logs,
		"limit":  limit,
		"offset": offset,
		"count":  len(logs),
	})
}

// SendTestNotification triggers a test transactional WhatsApp or Email notification via async worker pool
// POST /api/v1/admin/notifications/test (RBAC: super_admin)
func (h *NotificationHandler) SendTestNotification(c *gin.Context) {
	var req domain.SendTestNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter notifikasi uji coba tidak valid", err.Error())
		return
	}

	if strings.TrimSpace(req.Recipient) == "" {
		if req.Channel == domain.NotificationChannelEmail {
			req.Recipient = "artikel.jakarta@gmail.com"
		} else {
			utils.JSONError(c, http.StatusBadRequest, "Nomor WhatsApp penerima wajib diisi", nil)
			return
		}
	}
	if strings.TrimSpace(req.EventType) == "" {
		req.EventType = domain.EventRegistrationWelcome
	}

	if err := h.notificationService.SendTestNotification(c.Request.Context(), &req); err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menjadwalkan notifikasi uji coba", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusAccepted, "Notifikasi uji coba berhasil dimasukkan ke antrean worker pool", gin.H{
		"channel":    req.Channel,
		"recipient":  req.Recipient,
		"event_type": req.EventType,
		"queued":     true,
	})
}
