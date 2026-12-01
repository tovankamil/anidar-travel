package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MidtransHandler handles Midtrans Snap token generation, sandbox confirmation, and webhook notifications.
type MidtransHandler struct {
	cfg               *config.Config
	db                *gorm.DB
	commissionService service.CommissionService
	httpClient        *http.Client
}

// NewMidtransHandler instantiates a new MidtransHandler.
func NewMidtransHandler(cfg *config.Config, db *gorm.DB, commissionService service.CommissionService) *MidtransHandler {
	return &MidtransHandler{
		cfg:               cfg,
		db:                db,
		commissionService: commissionService,
		httpClient:        &http.Client{Timeout: 15 * time.Second},
	}
}

type createMidtransSnapRequest struct {
	OrderType   string `json:"order_type" binding:"required"`
	ReferenceID string `json:"reference_id"`
}

type midtransConfirmRequest struct {
	OrderType         string `json:"order_type"`
	OrderID           string `json:"order_id" binding:"required"`
	TransactionStatus string `json:"transaction_status"`
}

type midtransSnapAPIResponse struct {
	Token         string   `json:"token"`
	RedirectURL   string   `json:"redirect_url"`
	ErrorMessages []string `json:"error_messages,omitempty"`
}

// CreateSnapToken generates a Midtrans Snap token for dp, umroh_booking, or shop_order.
// POST /api/v1/payments/midtrans/snap (Protected)
func (h *MidtransHandler) CreateSnapToken(c *gin.Context) {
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

	var req createMidtransSnapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter permintaan Midtrans Snap tidak valid", err.Error())
		return
	}

	orderID, grossAmount, statusCode, err := h.resolveOrderDetails(c, userID, req)
	if err != nil {
		utils.JSONError(c, statusCode, err.Error(), nil)
		return
	}
	if grossAmount <= 0 {
		utils.JSONError(c, http.StatusBadRequest, "Nominal pembayaran harus lebih dari 0", nil)
		return
	}

	var user domain.User
	_ = h.db.WithContext(c.Request.Context()).First(&user, "id = ?", userID).Error

	snapOrderID := fmt.Sprintf("%s-S%d", orderID, time.Now().Unix()%100000)
	snapResp, err := h.requestSnapToken(c, snapOrderID, grossAmount, &user)
	if err != nil {
		utils.JSONError(c, http.StatusBadGateway, "Gagal membuat token Midtrans Snap", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Token Midtrans Snap berhasil dibuat", gin.H{
		"snap_token":   snapResp.Token,
		"redirect_url": snapResp.RedirectURL,
		"client_key":   h.cfg.Midtrans.ClientKey,
		"order_id":     orderID,
		"gross_amount": grossAmount,
	})
}

func (h *MidtransHandler) resolveOrderDetails(c *gin.Context, userID uuid.UUID, req createMidtransSnapRequest) (string, int64, int, error) {
	ctx := c.Request.Context()
	refID := strings.TrimSpace(req.ReferenceID)

	switch strings.ToLower(strings.TrimSpace(req.OrderType)) {
	case "dp":
		if refID == "" {
			dpRes, err := h.commissionService.CreateDPTransaction(ctx, userID, &domain.CreateTransactionRequest{
				PackageCode:    "DP-UMROH-1JT",
				PaymentMethod:  "MIDTRANS_SNAP",
				PaymentChannel: "MIDTRANS_SANDBOX",
			})
			if err != nil {
				return "", 0, http.StatusInternalServerError, fmt.Errorf("gagal membuat transaksi DP: %w", err)
			}
			return dpRes.InvoiceNo, int64(dpRes.Amount), http.StatusOK, nil
		}

		var tx domain.Transaction
		query := h.db.WithContext(ctx).Where("user_id = ?", userID)
		if parsedID, parseErr := uuid.Parse(refID); parseErr == nil {
			query = query.Where("id = ? OR invoice_no = ?", parsedID, refID)
		} else {
			query = query.Where("invoice_no = ?", refID)
		}
		if err := query.First(&tx).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return "", 0, http.StatusNotFound, errors.New("transaksi DP tidak ditemukan")
			}
			return "", 0, http.StatusInternalServerError, err
		}
		return tx.InvoiceNo, int64(tx.Amount), http.StatusOK, nil

	case "umroh_booking":
		if refID == "" {
			return "", 0, http.StatusBadRequest, errors.New("reference_id wajib diisi untuk umroh_booking")
		}
		var booking domain.UmrohBooking
		query := h.db.WithContext(ctx).Where("user_id = ?", userID)
		if parsedID, parseErr := uuid.Parse(refID); parseErr == nil {
			query = query.Where("id = ? OR booking_no = ?", parsedID, refID)
		} else {
			query = query.Where("booking_no = ?", refID)
		}
		if err := query.First(&booking).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return "", 0, http.StatusNotFound, errors.New("booking umroh tidak ditemukan")
			}
			return "", 0, http.StatusInternalServerError, err
		}
		amount := int64(booking.RemainingAmount)
		if amount <= 0 && booking.TotalPrice > 0 {
			amount = int64(booking.TotalPrice)
		}
		return booking.BookingNo, amount, http.StatusOK, nil

	case "shop_order":
		if refID == "" {
			return "", 0, http.StatusBadRequest, errors.New("reference_id wajib diisi untuk shop_order")
		}
		var order domain.ShopOrder
		query := h.db.WithContext(ctx).Where("user_id = ?", userID)
		if parsedID, parseErr := uuid.Parse(refID); parseErr == nil {
			query = query.Where("id = ? OR order_no = ?", parsedID, refID)
		} else {
			query = query.Where("order_no = ?", refID)
		}
		if err := query.First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return "", 0, http.StatusNotFound, errors.New("pesanan toko tidak ditemukan")
			}
			return "", 0, http.StatusInternalServerError, err
		}
		return order.OrderNo, int64(order.TotalAmount), http.StatusOK, nil

	default:
		return "", 0, http.StatusBadRequest, errors.New("order_type harus berupa dp, umroh_booking, atau shop_order")
	}
}

func (h *MidtransHandler) requestSnapToken(c *gin.Context, orderID string, grossAmount int64, user *domain.User) (*midtransSnapAPIResponse, error) {
	snapURL := "https://app.sandbox.midtrans.com/snap/v1/transactions"
	if h.cfg.Midtrans.IsProduction {
		snapURL = "https://app.midtrans.com/snap/v1/transactions"
	}

	payload := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     orderID,
			"gross_amount": grossAmount,
		},
		"customer_details": map[string]interface{}{
			"first_name": user.Name,
			"email":      user.Email,
			"phone":      user.Phone,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal snap payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, snapURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create snap request: %w", err)
	}

	authToken := base64.StdEncoding.EncodeToString([]byte(h.cfg.Midtrans.ServerKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+authToken)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("call midtrans snap api: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read midtrans snap response: %w", err)
	}

	var snapResp midtransSnapAPIResponse
	if err := json.Unmarshal(respBody, &snapResp); err != nil {
		return nil, fmt.Errorf("decode midtrans snap response (status %d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("midtrans snap returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return &snapResp, nil
}

// ConfirmSandboxPayment confirms a Midtrans sandbox payment from the authenticated client.
// POST /api/v1/payments/midtrans/confirm (Protected)
func (h *MidtransHandler) ConfirmSandboxPayment(c *gin.Context) {
	h.processMidtransPayment(c, true)
}

// WebhookNotification handles public Midtrans server-to-server webhook notifications.
// POST /api/v1/payments/midtrans/notification (Public)
func (h *MidtransHandler) WebhookNotification(c *gin.Context) {
	h.processMidtransPayment(c, false)
}

func normalizeMidtransOrderID(raw string) string {
	orderID := strings.TrimSpace(raw)
	if idx := strings.LastIndex(orderID, "-S"); idx > 0 {
		suffix := orderID[idx+2:]
		allDigits := len(suffix) > 0
		for _, ch := range suffix {
			if ch < '0' || ch > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return orderID[:idx]
		}
	}
	return orderID
}

func (h *MidtransHandler) processMidtransPayment(c *gin.Context, defaultSettlement bool) {
	var req midtransConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Payload konfirmasi Midtrans tidak valid", err.Error())
		return
	}
	req.OrderID = normalizeMidtransOrderID(req.OrderID)

	status := strings.ToLower(strings.TrimSpace(req.TransactionStatus))
	if status == "" && defaultSettlement {
		status = "settlement"
	}

	isPaid := status == "settlement" || status == "capture" || status == "paid" || status == "success"
	if !isPaid {
		utils.JSONSuccess(c, http.StatusOK, "Status notifikasi Midtrans diterima", gin.H{
			"order_id":           req.OrderID,
			"transaction_status": status,
			"processed":          false,
		})
		return
	}

	orderType := strings.ToLower(strings.TrimSpace(req.OrderType))
	if orderType == "" {
		switch {
		case strings.HasPrefix(req.OrderID, "INV-DP-"):
			orderType = "dp"
		case strings.HasPrefix(req.OrderID, "UMR-"):
			orderType = "umroh_booking"
		case strings.HasPrefix(req.OrderID, "SHP-"):
			orderType = "shop_order"
		}
	}

	ctx := c.Request.Context()
	switch orderType {
	case "dp":
		res, err := h.commissionService.ProcessPaymentAndSplit(ctx, &domain.PaymentSimulationRequest{
			InvoiceNo:        req.OrderID,
			GatewayReference: "MIDTRANS_SNAP",
		})
		if err != nil {
			utils.JSONError(c, http.StatusBadRequest, "Gagal memproses pembayaran DP Midtrans", err.Error())
			return
		}
		utils.JSONSuccess(c, http.StatusOK, "Pembayaran DP Midtrans berhasil dikonfirmasi", res)

	case "umroh_booking":
		var booking domain.UmrohBooking
		if err := h.db.WithContext(ctx).Where("booking_no = ?", req.OrderID).First(&booking).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.JSONError(c, http.StatusNotFound, "Booking umroh tidak ditemukan", nil)
				return
			}
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat booking umroh", err.Error())
			return
		}

		alreadyPaid := booking.Status == domain.BookingStatusPaidInFull || booking.Status == domain.BookingStatusDPPaid
		if !alreadyPaid {
			if err := h.db.WithContext(ctx).Model(&domain.UmrohBooking{}).
				Where("id = ?", booking.ID).
				Update("status", domain.BookingStatusPaidInFull).Error; err != nil {
				utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status booking umroh", err.Error())
				return
			}

			// Otomatis jalankan pembagian bonus 5 Pos & G1-G5 sebanyak jumlah Pax (1x per jamaah)
			paxCount := booking.PaxCount
			if paxCount < 1 {
				paxCount = 1
			}
			for i := 0; i < paxCount; i++ {
				dpTx, dpErr := h.commissionService.CreateDPTransaction(ctx, booking.UserID, &domain.CreateTransactionRequest{
					PackageCode:    "DP-UMROH-1JT",
					PaymentMethod:  "MIDTRANS_SNAP",
					PaymentChannel: "MIDTRANS_SANDBOX",
				})
				if dpErr == nil && dpTx != nil {
					_, _ = h.commissionService.ProcessPaymentAndSplit(ctx, &domain.PaymentSimulationRequest{
						InvoiceNo:        dpTx.InvoiceNo,
						GatewayReference: fmt.Sprintf("MIDTRANS_UMR:%s:%d", booking.BookingNo, i+1),
					})
				}
			}
		}

		utils.JSONSuccess(c, http.StatusOK, "Pembayaran lunas & distribusi bonus Midtrans berhasil dikonfirmasi", gin.H{
			"order_id": req.OrderID,
			"status":   domain.BookingStatusPaidInFull,
			"pax":      booking.PaxCount,
		})

	case "shop_order":
		tx := h.db.WithContext(ctx).Model(&domain.ShopOrder{}).
			Where("order_no = ?", req.OrderID).
			Update("payment_status", domain.ShopPaymentStatusPaid)
		if tx.Error != nil {
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status pembayaran toko", tx.Error.Error())
			return
		}
		if tx.RowsAffected == 0 {
			utils.JSONError(c, http.StatusNotFound, "Pesanan toko tidak ditemukan", nil)
			return
		}
		utils.JSONSuccess(c, http.StatusOK, "Pembayaran pesanan toko Midtrans berhasil dikonfirmasi", gin.H{
			"order_id":       req.OrderID,
			"payment_status": domain.ShopPaymentStatusPaid,
		})

	default:
		utils.JSONError(c, http.StatusBadRequest, "order_type tidak dikenali", nil)
	}
}
