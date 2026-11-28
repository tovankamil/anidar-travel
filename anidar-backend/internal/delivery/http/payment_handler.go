package http

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	paymentService service.PaymentService
}

// NewPaymentHandler instantiates a new PaymentHandler
func NewPaymentHandler(paymentService service.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

// CreateVAPayment handles issuance of bank Virtual Accounts (BSI, BCA, Mandiri, BRI, BNI)
// POST /api/v1/payments/va (Protected)
func (h *PaymentHandler) CreateVAPayment(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format user ID sesi tidak valid")
		return
	}

	var req domain.GenerateVAPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter permintaan penerbitan VA tidak valid", err.Error())
		return
	}

	res, err := h.paymentService.CreateVAPayment(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrUnsupportedBank) {
			utils.JSONError(c, http.StatusBadRequest, "Bank tidak didukung. Pilihan yang tersedia: BSI, BCA, MANDIRI, BRI, BNI", err.Error())
			return
		}
		if errors.Is(err, service.ErrTransactionNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Transaksi tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menerbitkan Virtual Account", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Nomor Virtual Account resmi berhasil diterbitkan", res)
}

// CreateQRISPayment handles generation of Dynamic ASPI QRIS
// POST /api/v1/payments/qris (Protected)
func (h *PaymentHandler) CreateQRISPayment(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format user ID sesi tidak valid")
		return
	}

	var req domain.GenerateQRISPaymentRequest
	_ = c.ShouldBindJSON(&req) // Optional body

	res, err := h.paymentService.CreateQRISPayment(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrTransactionNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Transaksi tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menerbitkan dynamic QRIS", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Dynamic QRIS berhasil diterbitkan (standar ASPI)", res)
}

// HandleWebhook processes inbound payment gateway notification with HMAC-SHA512 verification
// POST /api/v1/payments/webhook (Public with HMAC-SHA512 check)
func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	// Read raw body bytes for HMAC computation
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Gagal membaca body webhook", err.Error())
		return
	}
	// Restore body for JSON binding
	c.Request.Body = io.NopCloser(bytes.NewBuffer(rawBody))

	var payload domain.PaymentWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format payload webhook tidak valid", err.Error())
		return
	}

	// Signature from header X-Signature or X-Callback-Signature or payload.Signature
	headerSig := c.GetHeader("X-Signature")
	if headerSig == "" {
		headerSig = c.GetHeader("X-Callback-Signature")
	}

	breakdown, err := h.paymentService.HandleWebhookCallback(c.Request.Context(), &payload, rawBody, headerSig)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSignature) {
			utils.JSONError(c, http.StatusUnauthorized, "Signature webhook tidak valid (HMAC-SHA512 mismatch)", nil)
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal memproses webhook pembayaran", err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook pembayaran berhasil diverifikasi & diproses",
		"data":    breakdown,
	})
}

// SubmitManualConfirm handles ATM slip submission with AI OCR text/image extraction
// POST /api/v1/payments/manual-confirm (Protected)
func (h *PaymentHandler) SubmitManualConfirm(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format user ID sesi tidak valid")
		return
	}

	var req domain.ManualPaymentConfirmRequest
	var fileBytes []byte
	var filename string

	contentType := c.ContentType()
	if contentType == "application/json" {
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.JSONError(c, http.StatusBadRequest, "Parameter konfirmasi transfer tidak valid", err.Error())
			return
		}
		if req.ReceiptText != "" {
			fileBytes = []byte(req.ReceiptText)
		}
	} else {
		// Multipart Form
		req.TransactionID = c.PostForm("transaction_id")
		req.InvoiceNo = c.PostForm("invoice_no")
		req.SenderBank = c.PostForm("sender_bank")
		req.SenderAccountName = c.PostForm("sender_account_name")
		req.ReceiptText = c.PostForm("receipt_text")

		amountStr := c.PostForm("transfer_amount")
		if amountStr != "" {
			if amt, err := strconv.ParseFloat(amountStr, 64); err == nil {
				req.TransferAmount = amt
			}
		}

		timeStr := c.PostForm("transfer_time")
		if timeStr != "" {
			if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
				req.TransferTime = t
			}
		}

		file, header, err := c.Request.FormFile("receipt_image")
		if err == nil && file != nil {
			defer file.Close()
			filename = header.Filename
			fileBytes, _ = io.ReadAll(file)
		} else if req.ReceiptText != "" {
			fileBytes = []byte(req.ReceiptText)
		}
	}

	if req.SenderBank == "" || req.SenderAccountName == "" || req.TransferAmount <= 0 {
		utils.JSONError(c, http.StatusBadRequest, "sender_bank, sender_account_name, dan transfer_amount wajib diisi", nil)
		return
	}

	res, err := h.paymentService.SubmitManualConfirmation(c.Request.Context(), userID, &req, fileBytes, filename)
	if err != nil {
		if errors.Is(err, service.ErrTransactionNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Transaksi tidak ditemukan", err.Error())
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal memproses konfirmasi transfer manual", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Bukti transfer manual berhasil dikirim dan dianalisis AI OCR", res)
}

// ListPendingManualConfirmations lists all manual payment slips awaiting approval
// GET /api/v1/admin/payments/manual (Protected - Roles: finance, super_admin)
func (h *PaymentHandler) ListPendingManualConfirmations(c *gin.Context) {
	list, err := h.paymentService.ListPendingManualConfirmations(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar transfer manual pending", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar transfer manual pending berhasil dimuat", list)
}

// ApproveManualPayment validates manual confirmation and triggers 5-Pos Auto-Split
// POST /api/v1/admin/payments/manual/:id/approve (Protected - Roles: finance, super_admin)
func (h *PaymentHandler) ApproveManualPayment(c *gin.Context) {
	idParam := c.Param("id")
	confID, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID konfirmasi manual tidak valid", err.Error())
		return
	}

	adminIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi admin tidak teridentifikasi")
		return
	}
	adminID, _ := adminIDVal.(uuid.UUID)

	var req domain.ApprovePaymentRequest
	_ = c.ShouldBindJSON(&req) // Optional body with admin_notes

	breakdown, err := h.paymentService.ApproveManualPayment(c.Request.Context(), confID, adminID, req.AdminNotes)
	if err != nil {
		if errors.Is(err, service.ErrManualConfirmationNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Data konfirmasi transfer manual tidak ditemukan", err.Error())
			return
		}
		if errors.Is(err, service.ErrManualConfirmationNotPending) {
			utils.JSONError(c, http.StatusBadRequest, "Konfirmasi manual ini sudah diproses sebelumnya", err.Error())
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal menyetujui transfer manual", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Transfer manual berhasil disetujui & 5 Pos Auto-Split sukses terdistribusi", breakdown)
}

// RejectManualPayment rejects a manual payment confirmation
// POST /api/v1/admin/payments/manual/:id/reject (Protected - Roles: finance, super_admin)
func (h *PaymentHandler) RejectManualPayment(c *gin.Context) {
	idParam := c.Param("id")
	confID, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID konfirmasi manual tidak valid", err.Error())
		return
	}

	adminIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi admin tidak teridentifikasi")
		return
	}
	adminID, _ := adminIDVal.(uuid.UUID)

	var req domain.RejectPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Alasan penolakan (reason) wajib diisi", err.Error())
		return
	}

	if err := h.paymentService.RejectManualPayment(c.Request.Context(), confID, adminID, req.Reason); err != nil {
		if errors.Is(err, service.ErrManualConfirmationNotFound) {
			utils.JSONError(c, http.StatusNotFound, "Data konfirmasi transfer manual tidak ditemukan", err.Error())
			return
		}
		if errors.Is(err, service.ErrManualConfirmationNotPending) {
			utils.JSONError(c, http.StatusBadRequest, "Konfirmasi manual ini sudah diproses sebelumnya", err.Error())
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menolak transfer manual", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Transfer manual berhasil ditolak & transaksi dibatalkan", gin.H{
		"confirmation_id": confID,
		"reason":          req.Reason,
	})
}
