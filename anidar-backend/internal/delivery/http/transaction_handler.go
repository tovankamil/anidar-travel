package http

import (
	"errors"
	"net/http"
	"strconv"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TransactionHandler struct {
	commissionService service.CommissionService
}

// NewTransactionHandler instantiates a new TransactionHandler
func NewTransactionHandler(commissionService service.CommissionService) *TransactionHandler {
	return &TransactionHandler{
		commissionService: commissionService,
	}
}

// CreateDP handles creation of Rp 1.000.000 DP transaction invoice
// POST /api/v1/transactions/dp (Protected - Roles: jamaah, agent, super_admin)
func (h *TransactionHandler) CreateDP(c *gin.Context) {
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

	var req domain.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter permintaan pembuatan DP tidak valid", err.Error())
		return
	}

	res, err := h.commissionService.CreateDPTransaction(c.Request.Context(), userID, &req)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal membuat invoice DP keagenan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Invoice pembayaran DP Rp 1.000.000 berhasil diterbitkan", res)
}

// SimulatePayment triggers webhook simulation and executes atomic 5-pos distribution
// POST /api/v1/transactions/simulate-payment (Can be called by authorized users or webhook test)
func (h *TransactionHandler) SimulatePayment(c *gin.Context) {
	var req domain.PaymentSimulationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format payload simulasi pembayaran tidak valid", err.Error())
		return
	}

	breakdown, err := h.commissionService.ProcessPaymentAndSplit(c.Request.Context(), &req)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Gagal memproses simulasi pembayaran & split 5 pos", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Pembayaran DP berhasil diverifikasi & 5 pos ujroh telah terdistribusi Zero-Deficit", breakdown)
}

// GetBreakdown retrieves the full 5-pos audit breakdown for a specific transaction
// GET /api/v1/transactions/:id/breakdown
func (h *TransactionHandler) GetBreakdown(c *gin.Context) {
	idParam := c.Param("id")
	txID, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format transaction ID (UUID) tidak valid", err.Error())
		return
	}

	userIDVal, _ := c.Get(middleware.CtxUserID)
	callerUserID, _ := userIDVal.(uuid.UUID)

	roleVal, _ := c.Get(middleware.CtxRole)
	callerRole, _ := roleVal.(string)

	var callerAgentID *uuid.UUID
	if agentIDVal, exists := c.Get(middleware.CtxAgentID); exists && agentIDVal != nil {
		if agentIDPtr, ok := agentIDVal.(*uuid.UUID); ok {
			callerAgentID = agentIDPtr
		}
	}

	breakdown, err := h.commissionService.GetBreakdownAuthorized(c.Request.Context(), txID, callerUserID, callerRole, callerAgentID)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorizedBreakdownAccess) {
			utils.JSONForbidden(c, err.Error())
			return
		}
		utils.JSONError(c, http.StatusNotFound, "Rincian alokasi transaksi tidak ditemukan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat rincian pembagian 5 pos ujroh", breakdown)
}

// PreviewSplit computes a dry-run preview of 5-pos distribution without writing to database
// GET /api/v1/transactions/preview-split?sponsor_id=UUID
func (h *TransactionHandler) PreviewSplit(c *gin.Context) {
	sponsorIDStr := c.Query("sponsor_id")
	if sponsorIDStr == "" {
		utils.JSONError(c, http.StatusBadRequest, "Parameter sponsor_id wajib disertakan", nil)
		return
	}

	sponsorID, err := uuid.Parse(sponsorIDStr)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format sponsor_id UUID tidak valid", err.Error())
		return
	}

	// Blind Tree Policy: regular agents can ONLY preview for their own sponsor ID
	roleVal, _ := c.Get(middleware.CtxRole)
	callerRole, _ := roleVal.(string)
	if callerRole != domain.RoleSuperAdmin {
		var callerAgentID *uuid.UUID
		if agentIDVal, exists := c.Get(middleware.CtxAgentID); exists && agentIDVal != nil {
			if agentIDPtr, ok := agentIDVal.(*uuid.UUID); ok {
				callerAgentID = agentIDPtr
			}
		}

		if callerAgentID == nil || *callerAgentID != sponsorID {
			utils.JSONForbidden(c, "Akses ditolak (Blind Tree Policy): Mitra hanya dapat melihat simulasi jaringan sponsor miliknya sendiri")
			return
		}
	}

	preview, err := h.commissionService.CalculateBreakdownPreview(c.Request.Context(), sponsorID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menghitung simulasi alokasi 5 pos", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Simulasi alokasi 5 pos berhasil dihitung", preview)
}

// GetAdminCommissionHistory returns paginated DP payment & 5-Pos bonus distribution history
// GET /api/v1/admin/commissions/history (Protected - Roles: super_admin, finance)
func (h *TransactionHandler) GetAdminCommissionHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")

	res, err := h.commissionService.GetAdminDPBonusHistory(c.Request.Context(), page, limit, search)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat riwayat distribusi 5 pos DP", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat riwayat distribusi 5 pos DP", res)
}

// GetAgentCommissionHistory returns paginated personal bonus history for the authenticated agent
// GET /api/v1/agents/commissions/history (Protected - Roles: agent, super_admin)
func (h *TransactionHandler) GetAgentCommissionHistory(c *gin.Context) {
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

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	res, err := h.commissionService.GetAgentBonusHistory(c.Request.Context(), userID, page, limit)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat riwayat bonus ujroh mitra", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat riwayat bonus ujroh mitra", res)
}

// GetAdminFinancialLedger retrieves bookkeeping totals & G1-G5 breakdown for Admin/Finance export
// GET /api/v1/admin/commissions/ledger?generation=1..5
func (h *TransactionHandler) GetAdminFinancialLedger(c *gin.Context) {
	genFilter, _ := strconv.Atoi(c.DefaultQuery("generation", "0"))
	res, err := h.commissionService.GetAdminFinancialLedger(c.Request.Context(), genFilter)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat pembukuan keuangan", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat data pembukuan & generasi 1-5", res)
}
