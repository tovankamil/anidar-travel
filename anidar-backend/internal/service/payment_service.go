package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/pkg/ocr"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidSignature          = errors.New("signature webhook tidak valid (HMAC-SHA512 mismatch)")
	ErrManualConfirmationNotFound = errors.New("data konfirmasi transfer manual tidak ditemukan")
	ErrManualConfirmationNotPending= errors.New("konfirmasi transfer manual ini sudah diproses sebelumnya")
	ErrUnsupportedBank             = errors.New("bank yang dipilih tidak didukung untuk penerbitan VA")
	ErrTransactionNotFound         = errors.New("transaksi pembayaran tidak ditemukan")
)

type PaymentService interface {
	CreateVAPayment(ctx context.Context, userID uuid.UUID, req *domain.GenerateVAPaymentRequest) (*domain.VAPaymentResponse, error)
	CreateQRISPayment(ctx context.Context, userID uuid.UUID, req *domain.GenerateQRISPaymentRequest) (*domain.QRISPaymentResponse, error)
	HandleWebhookCallback(ctx context.Context, payload *domain.PaymentWebhookPayload, rawBody []byte, headerSig string) (*domain.CommissionBreakdownResponse, error)
	SubmitManualConfirmation(ctx context.Context, userID uuid.UUID, req *domain.ManualPaymentConfirmRequest, fileBytes []byte, filename string) (*domain.ManualConfirmationResponse, error)
	ListPendingManualConfirmations(ctx context.Context) ([]domain.ManualConfirmationResponse, error)
	ApproveManualPayment(ctx context.Context, confirmationID uuid.UUID, financeAdminID uuid.UUID, notes string) (*domain.CommissionBreakdownResponse, error)
	RejectManualPayment(ctx context.Context, confirmationID uuid.UUID, financeAdminID uuid.UUID, reason string) error
	VerifyWebhookSignature(payload *domain.PaymentWebhookPayload, rawBody []byte, signature string) bool
	GenerateWebhookSignature(invoiceNo string, amount float64, status string) string
	SetNotificationService(notifier NotificationService)
}

type paymentService struct {
	cfg               *config.Config
	txRepo            postgres.TransactionRepository
	commissionService CommissionService
	ocrParser         *ocr.ReceiptParser
	db                *gorm.DB
	notifier          NotificationService
}

// NewPaymentService creates a new PaymentService instance
func NewPaymentService(
	cfg *config.Config,
	txRepo postgres.TransactionRepository,
	commissionService CommissionService,
	db *gorm.DB,
) PaymentService {
	return &paymentService{
		cfg:               cfg,
		txRepo:            txRepo,
		commissionService: commissionService,
		ocrParser:         ocr.NewReceiptParser(),
		db:                db,
	}
}

func (s *paymentService) SetNotificationService(notifier NotificationService) {
	s.notifier = notifier
}

func (s *paymentService) enqueueInvoiceCreatedNotification(ctx context.Context, userID uuid.UUID, invoiceNo, channel, payCode string, amount float64) {
	if s.notifier == nil || s.db == nil {
		return
	}
	var user domain.User
	if err := s.db.WithContext(ctx).Select("name", "phone").Where("id = ?", userID).First(&user).Error; err != nil {
		return
	}
	s.notifier.Enqueue(domain.NotificationJob{
		Channel:       domain.NotificationChannelWhatsApp,
		Recipient:     user.Phone,
		RecipientName: user.Name,
		EventType:     domain.EventPaymentInvoiceCreated,
		Metadata: map[string]interface{}{
			"invoice_no":      invoiceNo,
			"payment_channel": channel,
			"payment_code":    payCode,
			"amount":          amount,
		},
	})
}

// Bank prefixes for Virtual Accounts
func getBankVAPrefix(bank string) (string, error) {
	switch strings.ToUpper(bank) {
	case domain.BankBSI:
		return "90088", nil
	case domain.BankBCA:
		return "77071", nil
	case domain.BankMandiri:
		return "89508", nil
	case domain.BankBRI:
		return "12800", nil
	case domain.BankBNI:
		return "98888", nil
	default:
		return "", ErrUnsupportedBank
	}
}

// generateOfficialVANumber generates 16-digit official bank VA
func generateOfficialVANumber(bank string) (string, error) {
	prefix, err := getBankVAPrefix(bank)
	if err != nil {
		return "", err
	}
	remainingDigits := 16 - len(prefix)
	maxVal := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(remainingDigits)), nil)
	n, _ := rand.Int(rand.Reader, maxVal)
	formatStr := fmt.Sprintf("%%0%dd", remainingDigits)
	return prefix + fmt.Sprintf(formatStr, n.Int64()), nil
}

// CreateVAPayment issues a Virtual Account for supported banks (BSI, BCA, Mandiri, BRI, BNI)
func (s *paymentService) CreateVAPayment(ctx context.Context, userID uuid.UUID, req *domain.GenerateVAPaymentRequest) (*domain.VAPaymentResponse, error) {
	bank := strings.ToUpper(req.Bank)
	vaNumber, err := generateOfficialVANumber(bank)
	if err != nil {
		return nil, err
	}

	var tx *domain.Transaction
	if req.TransactionID != "" {
		txUUID, parseErr := uuid.Parse(req.TransactionID)
		if parseErr != nil {
			return nil, fmt.Errorf("transaction_id tidak valid: %w", parseErr)
		}
		tx, err = s.txRepo.GetByID(ctx, txUUID)
	} else if req.InvoiceNo != "" {
		tx, err = s.txRepo.GetByInvoice(ctx, req.InvoiceNo)
	} else {
		// Auto-create DP transaction for user if no transaction is specified
		dpRes, dpErr := s.commissionService.CreateDPTransaction(ctx, userID, &domain.CreateTransactionRequest{
			PackageCode:    "DP-UMROH-1JT",
			PaymentMethod:  domain.PaymentMethodGatewayVA,
			PaymentChannel: bank + "_VA",
		})
		if dpErr != nil {
			return nil, fmt.Errorf("gagal membuat invoice transaksi: %w", dpErr)
		}
		s.enqueueInvoiceCreatedNotification(ctx, userID, dpRes.InvoiceNo, bank+"_VA", vaNumber, dpRes.Amount)
		return &domain.VAPaymentResponse{
			TransactionID: dpRes.TransactionID,
			InvoiceNo:     dpRes.InvoiceNo,
			Bank:          bank,
			VANumber:      vaNumber,
			Amount:        dpRes.Amount,
			ExpiredAt:     time.Now().Add(24 * time.Hour),
			Status:        domain.PaymentStatusPending,
		}, nil
	}

	if err != nil || tx == nil {
		return nil, ErrTransactionNotFound
	}

	// Update transaction payment method and channel
	channel := bank + "_VA"
	if err := s.txRepo.UpdatePaymentChannel(ctx, nil, tx.ID, domain.PaymentMethodGatewayVA, channel, vaNumber); err != nil {
		return nil, fmt.Errorf("gagal memperbarui kanal pembayaran transaksi: %w", err)
	}

	s.enqueueInvoiceCreatedNotification(ctx, tx.UserID, tx.InvoiceNo, channel, vaNumber, tx.Amount)

	return &domain.VAPaymentResponse{
		TransactionID: tx.ID,
		InvoiceNo:     tx.InvoiceNo,
		Bank:          bank,
		VANumber:      vaNumber,
		Amount:        tx.Amount,
		ExpiredAt:     time.Now().Add(24 * time.Hour),
		Status:        tx.PaymentStatus,
	}, nil
}

// CreateQRISPayment generates dynamic ASPI-compliant QRIS for Rp 1.000.000
func (s *paymentService) CreateQRISPayment(ctx context.Context, userID uuid.UUID, req *domain.GenerateQRISPaymentRequest) (*domain.QRISPaymentResponse, error) {
	var tx *domain.Transaction
	var err error

	if req.TransactionID != "" {
		txUUID, parseErr := uuid.Parse(req.TransactionID)
		if parseErr != nil {
			return nil, fmt.Errorf("transaction_id tidak valid: %w", parseErr)
		}
		tx, err = s.txRepo.GetByID(ctx, txUUID)
	} else if req.InvoiceNo != "" {
		tx, err = s.txRepo.GetByInvoice(ctx, req.InvoiceNo)
	} else {
		// Auto-create DP transaction
		dpRes, dpErr := s.commissionService.CreateDPTransaction(ctx, userID, &domain.CreateTransactionRequest{
			PackageCode:    "DP-UMROH-1JT",
			PaymentMethod:  domain.PaymentMethodGatewayQRIS,
			PaymentChannel: "QRIS",
		})
		if dpErr != nil {
			return nil, fmt.Errorf("gagal membuat invoice DP: %w", dpErr)
		}
		qrisStr := generateDynamicQRISString(dpRes.InvoiceNo, dpRes.Amount)
		s.enqueueInvoiceCreatedNotification(ctx, userID, dpRes.InvoiceNo, "QRIS", "QRIS Dynamic", dpRes.Amount)
		return &domain.QRISPaymentResponse{
			TransactionID: dpRes.TransactionID,
			InvoiceNo:     dpRes.InvoiceNo,
			QRISString:    qrisStr,
			QRCodeURL:     fmt.Sprintf("%s/api/v1/payments/qris/qr-%s.png", s.cfg.Server.AppURL, dpRes.InvoiceNo),
			Amount:        dpRes.Amount,
			ExpiredAt:     time.Now().Add(24 * time.Hour),
			Status:        domain.PaymentStatusPending,
		}, nil
	}

	if err != nil || tx == nil {
		return nil, ErrTransactionNotFound
	}

	gatewayRef := "QRIS-" + tx.InvoiceNo
	if err := s.txRepo.UpdatePaymentChannel(ctx, nil, tx.ID, domain.PaymentMethodGatewayQRIS, "QRIS", gatewayRef); err != nil {
		return nil, fmt.Errorf("gagal memperbarui kanal pembayaran QRIS: %w", err)
	}

	qrisStr := generateDynamicQRISString(tx.InvoiceNo, tx.Amount)
	s.enqueueInvoiceCreatedNotification(ctx, tx.UserID, tx.InvoiceNo, "QRIS", "QRIS Dynamic", tx.Amount)

	return &domain.QRISPaymentResponse{
		TransactionID: tx.ID,
		InvoiceNo:     tx.InvoiceNo,
		QRISString:    qrisStr,
		QRCodeURL:     fmt.Sprintf("%s/api/v1/payments/qris/qr-%s.png", s.cfg.Server.AppURL, tx.InvoiceNo),
		Amount:        tx.Amount,
		ExpiredAt:     time.Now().Add(24 * time.Hour),
		Status:        tx.PaymentStatus,
	}, nil
}

// GenerateWebhookSignature computes HMAC-SHA512 for given invoice, amount, and status
func (s *paymentService) GenerateWebhookSignature(invoiceNo string, amount float64, status string) string {
	secret := s.cfg.Payment.WebhookSecret
	data := fmt.Sprintf("%s:%.2f:%s", invoiceNo, amount, status)
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature validates signature against HMAC-SHA512
func (s *paymentService) VerifyWebhookSignature(payload *domain.PaymentWebhookPayload, rawBody []byte, signature string) bool {
	sig := signature
	if sig == "" {
		sig = payload.Signature
	}
	if sig == "" {
		return false
	}

	secret := s.cfg.Payment.WebhookSecret

	// Method 1: Normalized string HMAC: invoice_no:amount:status
	expected1 := s.GenerateWebhookSignature(payload.InvoiceNo, payload.Amount, payload.Status)
	if hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expected1))) {
		return true
	}

	// Method 2: Raw body HMAC
	if len(rawBody) > 0 {
		mac2 := hmac.New(sha512.New, []byte(secret))
		mac2.Write(rawBody)
		expected2 := hex.EncodeToString(mac2.Sum(nil))
		if hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expected2))) {
			return true
		}
	}

	return false
}

// HandleWebhookCallback processes inbound payment gateway notifications
func (s *paymentService) HandleWebhookCallback(
	ctx context.Context,
	payload *domain.PaymentWebhookPayload,
	rawBody []byte,
	headerSig string,
) (*domain.CommissionBreakdownResponse, error) {
	// 1. Signature Verification with HMAC-SHA512
	if !s.VerifyWebhookSignature(payload, rawBody, headerSig) {
		return nil, ErrInvalidSignature
	}

	// 2. Fetch Transaction
	tx, err := s.txRepo.GetByInvoice(ctx, payload.InvoiceNo)
	if err != nil {
		return nil, fmt.Errorf("transaksi dengan invoice %s tidak ditemukan: %w", payload.InvoiceNo, err)
	}

	// 3. Idempotency Check:
	// If transaction is already marked paid, return existing breakdown immediately (200 OK without re-running split)
	if tx.PaymentStatus == domain.PaymentStatusPaid {
		return s.commissionService.GetBreakdown(ctx, tx.ID)
	}

	// 4. Handle Status
	gatewayRef := payload.GatewayRef
	if gatewayRef == "" {
		gatewayRef = fmt.Sprintf("GW-%s-%d", payload.PaymentChannel, time.Now().UnixNano())
	}

	switch strings.ToLower(payload.Status) {
	case domain.WebhookStatusSettlement, domain.WebhookStatusPaid:
		// Execute ACID 5-Pos Auto-Split
		simReq := &domain.PaymentSimulationRequest{
			InvoiceNo:        tx.InvoiceNo,
			GatewayReference: gatewayRef,
			PaidAmount:       payload.Amount,
		}
		return s.commissionService.ProcessPaymentAndSplit(ctx, simReq)

	case domain.WebhookStatusExpired:
		_ = s.txRepo.UpdateStatus(ctx, nil, tx.ID, domain.PaymentStatusExpired, nil, gatewayRef)
		return nil, nil

	case domain.WebhookStatusFailed:
		_ = s.txRepo.UpdateStatus(ctx, nil, tx.ID, domain.PaymentStatusRejected, nil, gatewayRef)
		return nil, nil

	default:
		return nil, fmt.Errorf("unrecognized webhook status: %s", payload.Status)
	}
}

// SubmitManualConfirmation handles manual transfer proof submission & triggers AI OCR
func (s *paymentService) SubmitManualConfirmation(
	ctx context.Context,
	userID uuid.UUID,
	req *domain.ManualPaymentConfirmRequest,
	fileBytes []byte,
	filename string,
) (*domain.ManualConfirmationResponse, error) {
	var tx *domain.Transaction
	var err error

	if req.TransactionID != "" {
		txUUID, parseErr := uuid.Parse(req.TransactionID)
		if parseErr != nil {
			return nil, fmt.Errorf("transaction_id tidak valid: %w", parseErr)
		}
		tx, err = s.txRepo.GetByID(ctx, txUUID)
	} else if req.InvoiceNo != "" {
		tx, err = s.txRepo.GetByInvoice(ctx, req.InvoiceNo)
	} else {
		return nil, errors.New("transaction_id atau invoice_no wajib disertakan")
	}

	if err != nil || tx == nil {
		return nil, ErrTransactionNotFound
	}

	if tx.PaymentStatus != domain.PaymentStatusPending {
		return nil, fmt.Errorf("transaksi tidak berstatus pending (status saat ini: %s)", tx.PaymentStatus)
	}

	// 1. Run AI OCR Struk Parser
	ocrResult := s.ocrParser.ParseReceipt(fileBytes, req.ReceiptText, tx.Amount)

	// Transfer time fallback
	transferTime := req.TransferTime
	if transferTime.IsZero() {
		if ocrResult.TransferDate != nil {
			transferTime = *ocrResult.TransferDate
		} else {
			transferTime = time.Now()
		}
	}

	receiptURL := req.ReceiptImage
	if receiptURL == "" {
		if filename != "" {
			receiptURL = "/uploads/receipts/" + filename
		} else {
			receiptURL = fmt.Sprintf("/uploads/receipts/receipt-%s.jpg", tx.InvoiceNo)
		}
	}

	// 2. Prepare manual confirmation record
	conf := &domain.ManualPaymentConfirmation{
		ID:                uuid.New(),
		TransactionID:     tx.ID,
		SenderBankName:    req.SenderBank,
		SenderAccountName: req.SenderAccountName,
		TransferAmount:    req.TransferAmount,
		TransferTime:      transferTime,
		ReceiptImageURL:   receiptURL,
		OCRExtractedData:  ocrResult.ToJSON(),
		Status:            domain.ManualStatusPending,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// If a confirmation already exists for this transaction, overwrite or update it
	existingConf, err := s.txRepo.GetManualConfirmationByTransactionID(ctx, tx.ID)
	if err == nil && existingConf != nil {
		conf.ID = existingConf.ID
		if err := s.txRepo.UpdateManualConfirmation(ctx, nil, conf); err != nil {
			return nil, fmt.Errorf("gagal memperbarui konfirmasi struk: %w", err)
		}
	} else {
		if err := s.txRepo.CreateManualConfirmation(ctx, nil, conf); err != nil {
			return nil, fmt.Errorf("gagal menyimpan konfirmasi struk: %w", err)
		}
	}

	// Update transaction payment method and channel to manual
	_ = s.txRepo.UpdatePaymentChannel(ctx, nil, tx.ID, domain.PaymentMethodManualATM, "MANUAL_"+req.SenderBank, "MANUAL-"+conf.ID.String()[:8])

	return &domain.ManualConfirmationResponse{
		ID:                conf.ID,
		TransactionID:     tx.ID,
		InvoiceNo:         tx.InvoiceNo,
		SenderBankName:    conf.SenderBankName,
		SenderAccountName: conf.SenderAccountName,
		TransferAmount:    conf.TransferAmount,
		TransferTime:      conf.TransferTime,
		ReceiptImageURL:   conf.ReceiptImageURL,
		OCRExtractedData:  ocrResult,
		Status:            conf.Status,
		CreatedAt:         conf.CreatedAt,
	}, nil
}

// ListPendingManualConfirmations lists all manual payment slips awaiting approval
func (s *paymentService) ListPendingManualConfirmations(ctx context.Context) ([]domain.ManualConfirmationResponse, error) {
	list, err := s.txRepo.GetPendingManualConfirmations(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]domain.ManualConfirmationResponse, 0, len(list))
	for _, item := range list {
		invNo := ""
		if item.Transaction != nil {
			invNo = item.Transaction.InvoiceNo
		}
		res = append(res, domain.ManualConfirmationResponse{
			ID:                item.ID,
			TransactionID:     item.TransactionID,
			InvoiceNo:         invNo,
			SenderBankName:    item.SenderBankName,
			SenderAccountName: item.SenderAccountName,
			TransferAmount:    item.TransferAmount,
			TransferTime:      item.TransferTime,
			ReceiptImageURL:   item.ReceiptImageURL,
			OCRExtractedData:  item.OCRExtractedData,
			AdminNotes:        item.AdminNotes,
			VerifiedBy:        item.VerifiedBy,
			VerifiedAt:        item.VerifiedAt,
			Status:            item.Status,
			CreatedAt:         item.CreatedAt,
		})
	}
	return res, nil
}

// ApproveManualPayment validates manual confirmation and triggers Zero-Deficit 5-Pos Auto-Split
func (s *paymentService) ApproveManualPayment(
	ctx context.Context,
	confirmationID uuid.UUID,
	financeAdminID uuid.UUID,
	notes string,
) (*domain.CommissionBreakdownResponse, error) {
	conf, err := s.txRepo.GetManualConfirmationByID(ctx, confirmationID)
	if err != nil {
		return nil, ErrManualConfirmationNotFound
	}

	if conf.Status != domain.ManualStatusPending {
		return nil, ErrManualConfirmationNotPending
	}

	now := time.Now()
	conf.Status = domain.ManualStatusApproved
	conf.VerifiedBy = &financeAdminID
	conf.VerifiedAt = &now
	if notes != "" {
		conf.AdminNotes = notes
	}

	if err := s.txRepo.UpdateManualConfirmation(ctx, nil, conf); err != nil {
		return nil, fmt.Errorf("gagal memperbarui status verifikasi: %w", err)
	}

	// Trigger 5-Pos Auto-Split
	gatewayRef := fmt.Sprintf("MANUAL-APPR-%s", conf.ID.String()[:8])
	simReq := &domain.PaymentSimulationRequest{
		TransactionID:    conf.TransactionID.String(),
		GatewayReference: gatewayRef,
		PaidAmount:       conf.TransferAmount,
	}

	return s.commissionService.ProcessPaymentAndSplit(ctx, simReq)
}

// RejectManualPayment rejects a manual payment confirmation and marks transaction as rejected
func (s *paymentService) RejectManualPayment(
	ctx context.Context,
	confirmationID uuid.UUID,
	financeAdminID uuid.UUID,
	reason string,
) error {
	conf, err := s.txRepo.GetManualConfirmationByID(ctx, confirmationID)
	if err != nil {
		return ErrManualConfirmationNotFound
	}

	if conf.Status != domain.ManualStatusPending {
		return ErrManualConfirmationNotPending
	}

	now := time.Now()
	conf.Status = domain.ManualStatusRejected
	conf.VerifiedBy = &financeAdminID
	conf.VerifiedAt = &now
	conf.AdminNotes = reason

	if err := s.txRepo.UpdateManualConfirmation(ctx, nil, conf); err != nil {
		return fmt.Errorf("gagal menyimpan penolakan transfer manual: %w", err)
	}

	// Mark transaction rejected
	_ = s.txRepo.UpdateStatus(ctx, nil, conf.TransactionID, domain.PaymentStatusRejected, nil, "REJECTED_BY_FINANCE")

	return nil
}

// generateDynamicQRISString constructs an ASPI-compliant EMVCo dynamic QR string
func generateDynamicQRISString(invoiceNo string, amount float64) string {
	var payload strings.Builder

	// Tag 00: Payload Format Indicator (01)
	payload.WriteString("000201")
	// Tag 01: Point of Initiation Method (12 = Dynamic QR)
	payload.WriteString("010212")

	// Tag 26: Merchant Account Information - ASPI standard National QRIS
	tag26Val := "0014ID.CO.QRIS.WWW01189360099900000000010215" + invoiceNo
	payload.WriteString(fmt.Sprintf("26%02d%s", len(tag26Val), tag26Val))

	// Tag 52: Merchant Category Code (4722 = Travel agencies and tour operations)
	payload.WriteString("52044722")
	// Tag 53: Transaction Currency (360 = IDR)
	payload.WriteString("5303360")

	// Tag 54: Transaction Amount (e.g. 1000000.00 or 1000000)
	amountStr := fmt.Sprintf("%.0f", amount)
	payload.WriteString(fmt.Sprintf("54%02d%s", len(amountStr), amountStr))

	// Tag 58: Country Code (ID)
	payload.WriteString("5802ID")
	// Tag 59: Merchant Name
	merchantName := "ANIDAR TRAVEL"
	payload.WriteString(fmt.Sprintf("59%02d%s", len(merchantName), merchantName))
	// Tag 60: Merchant City
	merchantCity := "JAKARTA"
	payload.WriteString(fmt.Sprintf("60%02d%s", len(merchantCity), merchantCity))

	// Tag 62: Additional Data Field (Invoice / Bill Number)
	tag62Val := fmt.Sprintf("01%02d%s", len(invoiceNo), invoiceNo)
	payload.WriteString(fmt.Sprintf("62%02d%s", len(tag62Val), tag62Val))

	// Tag 63: CRC16 Checksum (Prefix "6304")
	baseStr := payload.String() + "6304"
	crc := computeCRC16CCITT([]byte(baseStr))
	return fmt.Sprintf("%s%04X", baseStr, crc)
}

// computeCRC16CCITT calculates standard 16-bit CRC for QRIS (Polynomial 0x1021, Init 0xFFFF)
func computeCRC16CCITT(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
