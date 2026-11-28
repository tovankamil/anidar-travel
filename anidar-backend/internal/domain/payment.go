package domain

import (
	"time"

	"github.com/google/uuid"
)

// Supported Bank Constants
const (
	BankBSI     = "BSI"
	BankBCA     = "BCA"
	BankMandiri = "MANDIRI"
	BankBRI     = "BRI"
	BankBNI     = "BNI"
)

// Manual Payment Status Constants
const (
	ManualStatusPending  = "pending"
	ManualStatusApproved = "approved"
	ManualStatusRejected = "rejected"
)

// Webhook Status Constants
const (
	WebhookStatusSettlement = "settlement"
	WebhookStatusPaid       = "paid"
	WebhookStatusExpired    = "expired"
	WebhookStatusFailed     = "failed"
)

// GenerateVAPaymentRequest is used to generate a Virtual Account for an existing or DP transaction
type GenerateVAPaymentRequest struct {
	TransactionID string `json:"transaction_id"`
	InvoiceNo     string `json:"invoice_no"`
	Bank          string `json:"bank" binding:"required"` // BSI, BCA, MANDIRI, BRI, BNI
}

// VAPaymentResponse contains details of the issued Virtual Account
type VAPaymentResponse struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	InvoiceNo     string    `json:"invoice_no"`
	Bank          string    `json:"bank"`
	VANumber      string    `json:"va_number"`
	Amount        float64   `json:"amount"`
	ExpiredAt     time.Time `json:"expired_at"`
	Status        string    `json:"status"`
}

// GenerateQRISPaymentRequest is used to generate Dynamic QRIS for a transaction
type GenerateQRISPaymentRequest struct {
	TransactionID string `json:"transaction_id"`
	InvoiceNo     string `json:"invoice_no"`
}

// QRISPaymentResponse contains details of the generated dynamic QRIS
type QRISPaymentResponse struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	InvoiceNo     string    `json:"invoice_no"`
	QRISString    string    `json:"qris_string"`
	QRCodeURL     string    `json:"qr_code_url"`
	Amount        float64   `json:"amount"`
	ExpiredAt     time.Time `json:"expired_at"`
	Status        string    `json:"status"`
}

// PaymentWebhookPayload represents the callback payload sent by Payment Gateway
type PaymentWebhookPayload struct {
	InvoiceNo       string  `json:"invoice_no" binding:"required"`
	PaymentMethod   string  `json:"payment_method"`
	PaymentChannel  string  `json:"payment_channel"`
	Amount          float64 `json:"amount" binding:"required"`
	Status          string  `json:"status" binding:"required"` // 'settlement', 'paid', 'expired', 'failed'
	Signature       string  `json:"signature"`
	GatewayRef      string  `json:"gateway_ref"`
	TransactionTime string  `json:"transaction_time,omitempty"`
}

// ManualPaymentConfirmRequest represents the request submitted by user with ATM slip
type ManualPaymentConfirmRequest struct {
	TransactionID     string    `json:"transaction_id" form:"transaction_id"`
	InvoiceNo         string    `json:"invoice_no" form:"invoice_no"`
	SenderBank        string    `json:"sender_bank" form:"sender_bank" binding:"required"`
	SenderAccountName string    `json:"sender_account_name" form:"sender_account_name" binding:"required"`
	TransferAmount    float64   `json:"transfer_amount" form:"transfer_amount" binding:"required"`
	TransferTime      time.Time `json:"transfer_time" form:"transfer_time"`
	ReceiptImage      string    `json:"receipt_image" form:"receipt_image"`
	ReceiptText       string    `json:"receipt_text,omitempty" form:"receipt_text"` // optional mock/raw OCR text passed in test or simulated
}

// ApprovePaymentRequest represents finance approval
type ApprovePaymentRequest struct {
	TransactionID string `json:"transaction_id"`
	AdminNotes    string `json:"admin_notes"`
}

// RejectPaymentRequest represents finance rejection
type RejectPaymentRequest struct {
	TransactionID string `json:"transaction_id"`
	Reason        string `json:"reason" binding:"required"`
}

// ManualConfirmationResponse represents confirmation item for responses & admin lists
type ManualConfirmationResponse struct {
	ID                uuid.UUID   `json:"id"`
	TransactionID     uuid.UUID   `json:"transaction_id"`
	InvoiceNo         string      `json:"invoice_no"`
	SenderBankName    string      `json:"sender_bank_name"`
	SenderAccountName string      `json:"sender_account_name"`
	TransferAmount    float64     `json:"transfer_amount"`
	TransferTime      time.Time   `json:"transfer_time"`
	ReceiptImageURL   string      `json:"receipt_image_url"`
	OCRExtractedData  interface{} `json:"ocr_extracted_data,omitempty"`
	AdminNotes        string      `json:"admin_notes,omitempty"`
	VerifiedBy        *uuid.UUID  `json:"verified_by,omitempty"`
	VerifiedAt        *time.Time  `json:"verified_at,omitempty"`
	Status            string      `json:"status"`
	CreatedAt         time.Time   `json:"created_at"`
}
