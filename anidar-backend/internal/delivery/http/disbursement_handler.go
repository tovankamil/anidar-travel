package http

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DisbursementHandler struct {
	disbursementService service.DisbursementService
}

// NewDisbursementHandler instantiates a new DisbursementHandler
func NewDisbursementHandler(disbursementService service.DisbursementService) *DisbursementHandler {
	return &DisbursementHandler{
		disbursementService: disbursementService,
	}
}

func extractUserID(c *gin.Context) (uuid.UUID, bool) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return uuid.Nil, false
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format user ID sesi tidak valid")
		return uuid.Nil, false
	}
	return userID, true
}

// RequestWithdraw handles 24/7 automated bank disbursement requests
// POST /api/v1/disbursements/withdraw (Protected JWT + RequireUmrahCompleted + DB-level Gate)
func (h *DisbursementHandler) RequestWithdraw(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req domain.CreateWithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter penarikan dana tidak valid", err.Error())
		return
	}

	res, err := h.disbursementService.RequestDisbursement(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUmrahNotCompleted):
			utils.JSONError(c, http.StatusForbidden, "Penarikan tunai ditolak: mitra belum menyelesaikan ibadah Umroh", err.Error())
		case errors.Is(err, postgres.ErrAgentNotFound):
			utils.JSONError(c, http.StatusNotFound, "Profil mitra agen tidak ditemukan", err.Error())
		case errors.Is(err, service.ErrAgentInactive):
			utils.JSONError(c, http.StatusForbidden, "Akun mitra tidak aktif", err.Error())
		case errors.Is(err, service.ErrBelowMinimumWithdrawal),
			errors.Is(err, service.ErrInsufficientBalance),
			errors.Is(err, service.ErrInvalidNetAmount),
			errors.Is(err, service.ErrMissingBankDetails):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses penarikan dana otomatis", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Permintaan penarikan dana otomatis 24/7 berhasil diproses", res)
}

// ConvertToSavings transfers ujroh wallet balance to the agent's own Umrah savings account
// POST /api/v1/disbursements/convert-to-savings (Protected JWT)
func (h *DisbursementHandler) ConvertToSavings(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req domain.ConvertToUmrahSavingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter konversi tabungan umroh tidak valid", err.Error())
		return
	}

	res, err := h.disbursementService.ConvertWalletToUmrahSavings(c.Request.Context(), userID, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrAgentNotFound):
			utils.JSONError(c, http.StatusNotFound, "Profil mitra agen tidak ditemukan", err.Error())
		case errors.Is(err, service.ErrAgentInactive):
			utils.JSONError(c, http.StatusForbidden, "Akun mitra tidak aktif", err.Error())
		case errors.Is(err, service.ErrBelowMinimumSavingsConvert),
			errors.Is(err, service.ErrInsufficientBalance):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memindahkan saldo ujroh ke tabungan umroh", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Saldo ujroh berhasil dipindahkan ke rekening tabungan umroh pribadi", res)
}

// GetHistory returns withdrawal history for the authenticated agent
// GET /api/v1/disbursements/history (Protected JWT)
func (h *DisbursementHandler) GetHistory(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	list, err := h.disbursementService.GetWithdrawalHistory(c.Request.Context(), userID, limit, offset)
	if err != nil {
		if errors.Is(err, postgres.ErrAgentNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Profil mitra agen tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat riwayat penarikan dana", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat riwayat penarikan dana", list)
}

// HandleWebhook processes inbound disbursement gateway callbacks with HMAC-SHA512 verification
// POST /api/v1/disbursements/webhook (Public with HMAC-SHA512)
func (h *DisbursementHandler) HandleWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Gagal membaca body webhook", err.Error())
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(rawBody))

	var payload domain.DisbursementWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format payload webhook disbursement tidak valid", err.Error())
		return
	}

	headerSig := c.GetHeader("X-Signature")
	if headerSig == "" {
		headerSig = c.GetHeader("X-Callback-Signature")
	}

	res, err := h.disbursementService.HandleDisbursementCallback(c.Request.Context(), &payload, rawBody, headerSig)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDisbursementSignature):
			utils.JSONError(c, http.StatusUnauthorized, "Signature webhook tidak valid", err.Error())
		case errors.Is(err, service.ErrWithdrawalNotFound):
			utils.JSONError(c, http.StatusNotFound, "Data penarikan tidak ditemukan", err.Error())
		default:
			utils.JSONError(c, http.StatusBadRequest, "Gagal memproses callback disbursement", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Callback disbursement berhasil diproses", res)
}

// ListAllDisbursements returns all withdrawal records for Finance & Super Admin
// GET /api/v1/admin/disbursements (Protected JWT + RBAC: finance, super_admin)
func (h *DisbursementHandler) ListAllDisbursements(c *gin.Context) {
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	list, err := h.disbursementService.ListAllWithdrawals(c.Request.Context(), status, limit, offset)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat daftar seluruh penarikan dana", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar seluruh penarikan dana", list)
}

// AdminUpdateWithdrawalStatus updates a processing withdrawal to success or rejected
// PATCH /api/v1/admin/disbursements/:withdrawal_no/status (Protected JWT + RBAC: finance, super_admin)
func (h *DisbursementHandler) AdminUpdateWithdrawalStatus(c *gin.Context) {
	withdrawalNo := c.Param("withdrawal_no")
	var req domain.AdminUpdateWithdrawalStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload status pencairan tidak valid", err.Error())
		return
	}

	res, err := h.disbursementService.AdminUpdateWithdrawalStatus(c.Request.Context(), withdrawalNo, req.Status)
	if err != nil {
		if errors.Is(err, service.ErrWithdrawalNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Data pencairan tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal memperbarui status pencairan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Status pencairan dana berhasil diperbarui", res)
}

// VerifyUmrahStatus activates or updates an agent's Golden Ka'bah Badge (has_completed_umrah)
// PATCH /api/v1/admin/agents/:id/verify-umrah (Protected JWT + RBAC: super_admin)
func (h *DisbursementHandler) VerifyUmrahStatus(c *gin.Context) {
	adminUserID, ok := extractUserID(c)
	if !ok {
		return
	}

	agentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format agent ID tidak valid", err.Error())
		return
	}

	var req domain.VerifyUmrahStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload verifikasi umroh tidak valid", err.Error())
		return
	}

	agent, err := h.disbursementService.AdminVerifyUmrahStatus(c.Request.Context(), agentID, adminUserID, req.HasCompletedUmrah)
	if err != nil {
		if errors.Is(err, postgres.ErrAgentNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Mitra agen tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status umroh mitra", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Status verifikasi ibadah Umroh (Badge Ka'bah Emas) berhasil diperbarui", agent)
}
