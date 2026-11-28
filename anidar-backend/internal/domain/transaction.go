package domain

import (
	"time"

	"github.com/google/uuid"
)

// Payment Method Constants
const (
	PaymentMethodGatewayVA   = "gateway_va"
	PaymentMethodGatewayQRIS = "gateway_qris"
	PaymentMethodManualATM   = "manual_atm"
)

// Payment Status Constants
const (
	PaymentStatusPending  = "pending"
	PaymentStatusPaid     = "paid"
	PaymentStatusExpired  = "expired"
	PaymentStatusRejected = "rejected"
)

// Package Category Constants
const (
	PackageCategoryKeagenan = "KEAGENAN"
	PackageCategoryReguler  = "REGULER"
	PackageCategoryVIP      = "VIP"
)

// Package represents master package in PostgreSQL packages table
type Package struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code            string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name            string    `gorm:"type:varchar(150);not null" json:"name"`
	Category        string    `gorm:"type:varchar(30);not null" json:"category"`
	Price           float64   `gorm:"type:numeric(15,2);not null" json:"price"`
	InitialSavings  float64   `gorm:"type:numeric(15,2);default:0.00;not null" json:"initial_savings"`
	BaseMerchandise float64   `gorm:"type:numeric(15,2);default:0.00;not null" json:"base_merchandise"`
	RewardPool      float64   `gorm:"type:numeric(15,2);default:0.00;not null" json:"reward_pool"`
	IsActive        bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`
}

func (Package) TableName() string {
	return "packages"
}

// Transaction represents hybrid invoices & payment ledger in PostgreSQL transactions table
type Transaction struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InvoiceNo        string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"invoice_no"`
	UserID           uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	AgentID          *uuid.UUID `gorm:"type:uuid;index" json:"agent_id,omitempty"`
	PackageID        uuid.UUID  `gorm:"type:uuid;index;not null" json:"package_id"`
	Amount           float64    `gorm:"type:numeric(15,2);not null" json:"amount"`
	PaymentMethod    string     `gorm:"type:varchar(50);not null" json:"payment_method"`
	PaymentChannel   string     `gorm:"type:varchar(50)" json:"payment_channel,omitempty"`
	PaymentStatus    string     `gorm:"type:varchar(20);default:'pending';not null" json:"payment_status"`
	GatewayReference string     `gorm:"type:varchar(100)" json:"gateway_reference,omitempty"`
	PaidAt           *time.Time `json:"paid_at,omitempty"`
	CreatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Agent   *Agent   `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
	Package *Package `gorm:"foreignKey:PackageID" json:"package,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}

// ManualPaymentConfirmation represents ATM slip upload in manual_payment_confirmations table
type ManualPaymentConfirmation struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TransactionID     uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"transaction_id"`
	SenderBankName    string     `gorm:"type:varchar(50);not null" json:"sender_bank_name"`
	SenderAccountName string     `gorm:"type:varchar(150);not null" json:"sender_account_name"`
	TransferAmount    float64    `gorm:"type:numeric(15,2);not null" json:"transfer_amount"`
	TransferTime      time.Time  `gorm:"not null" json:"transfer_time"`
	ReceiptImageURL   string     `gorm:"type:varchar(255);not null" json:"receipt_image_url"`
	OCRExtractedData  string     `gorm:"type:jsonb;default:'{}'" json:"ocr_extracted_data,omitempty"`
	AdminNotes        string     `gorm:"type:text" json:"admin_notes,omitempty"`
	VerifiedBy        *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	Status            string     `gorm:"type:varchar(20);default:'pending';not null" json:"status"`
	CreatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

func (ManualPaymentConfirmation) TableName() string {
	return "manual_payment_confirmations"
}

// DTOs for Transactions
type CreateTransactionRequest struct {
	PackageCode    string `json:"package_code" binding:"required"`
	PaymentMethod  string `json:"payment_method" binding:"required"` // gateway_va, gateway_qris, manual_atm
	PaymentChannel string `json:"payment_channel"`                  // BSI_VA, BCA_VA, QRIS, MANUAL_BSI
}

type TransactionResponse struct {
	TransactionID  uuid.UUID `json:"transaction_id"`
	InvoiceNo      string    `json:"invoice_no"`
	PackageCode    string    `json:"package_code"`
	PackageName    string    `json:"package_name"`
	Amount         float64   `json:"amount"`
	PaymentMethod  string    `json:"payment_method"`
	PaymentChannel string    `json:"payment_channel,omitempty"`
	PaymentStatus  string    `json:"payment_status"`
	VANumber       string    `json:"va_number,omitempty"`
	QRISPayload    string    `json:"qris_payload,omitempty"`
	ExpiryTime     time.Time `json:"expiry_time"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSimulationRequest struct {
	InvoiceNo        string  `json:"invoice_no"`
	TransactionID    string  `json:"transaction_id"`
	GatewayReference string  `json:"gateway_reference"`
	PaidAmount       float64 `json:"paid_amount"`
}
