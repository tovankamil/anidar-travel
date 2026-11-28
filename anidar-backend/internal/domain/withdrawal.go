package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Withdrawal Status Constants
const (
	WithdrawalStatusProcessing = "processing"
	WithdrawalStatusSuccess    = "success"
	WithdrawalStatusFailed     = "failed"
	WithdrawalStatusRejected   = "rejected"
)

// Disbursement Business Rules & Fee Constants
const (
	MinWithdrawalAmount     float64 = 50000.00
	MinConvertSavingsAmount float64 = 10000.00
	DefaultDisbursementFee  float64 = 6500.00
	BSIDisbursementFee      float64 = 0.00
)

// CalculateDisbursementFee returns the admin/transfer fee based on bank code.
// BSI Syariah (Bank Syariah Indonesia) enjoys Rp 0 transfer fee; other banks incur Rp 6.500 flat fee.
func CalculateDisbursementFee(bankCode string) float64 {
	normalized := strings.ToUpper(strings.TrimSpace(bankCode))
	if normalized == "BSI" || strings.Contains(normalized, "BSI") || strings.Contains(normalized, "BANK SYARIAH INDONESIA") {
		return BSIDisbursementFee
	}
	return DefaultDisbursementFee
}

// Withdrawal represents an automated bank disbursement ledger entry in the withdrawals table
type Withdrawal struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	WithdrawalNo     string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"withdrawal_no"`
	AgentID          uuid.UUID  `gorm:"type:uuid;index;not null" json:"agent_id"`
	Amount           float64    `gorm:"type:numeric(15,2);not null" json:"amount"`
	DisbursementFee  float64    `gorm:"type:numeric(15,2);default:0.00;not null" json:"disbursement_fee"`
	NetAmount        float64    `gorm:"type:numeric(15,2);not null" json:"net_amount"`
	BankCode         string     `gorm:"type:varchar(30);not null" json:"bank_code"`
	AccountNumber    string     `gorm:"type:varchar(50);not null" json:"account_number"`
	AccountName      string     `gorm:"type:varchar(150);not null" json:"account_name"`
	GatewayReference string     `gorm:"type:varchar(100)" json:"gateway_reference,omitempty"`
	Status           string     `gorm:"type:varchar(20);default:'processing';not null" json:"status"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	CreatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	Agent *Agent `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
}

func (Withdrawal) TableName() string {
	return "withdrawals"
}

// CreateWithdrawalRequest represents a partner request to withdraw ujroh wallet balance
type CreateWithdrawalRequest struct {
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	BankCode      string  `json:"bank_code"`
	AccountNumber string  `json:"account_number"`
	AccountName   string  `json:"account_name"`
}

// WithdrawalResponse represents the disbursement response returned to clients
type WithdrawalResponse struct {
	ID                 uuid.UUID  `json:"id"`
	WithdrawalNo       string     `json:"withdrawal_no"`
	AgentID            uuid.UUID  `json:"agent_id"`
	AgentName          string     `json:"agent_name,omitempty"`
	ReferralCode       string     `json:"referral_code,omitempty"`
	Amount             float64    `json:"amount"`
	DisbursementFee    float64    `json:"disbursement_fee"`
	NetAmount          float64    `json:"net_amount"`
	BankCode           string     `json:"bank_code"`
	AccountNumber      string     `json:"account_number"`
	AccountName        string     `json:"account_name"`
	GatewayReference   string     `json:"gateway_reference,omitempty"`
	Status             string     `json:"status"`
	WalletBalanceAfter *float64   `json:"wallet_balance_after,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

// DisbursementWebhookPayload represents inbound payout callback from Xendit/Flip/Midtrans Iris
type DisbursementWebhookPayload struct {
	WithdrawalNo     string `json:"withdrawal_no" binding:"required"`
	Status           string `json:"status" binding:"required"` // success, failed, rejected
	GatewayReference string `json:"gateway_reference"`
	Signature        string `json:"signature"`
	FailureReason    string `json:"failure_reason,omitempty"`
}

// AdminUpdateWithdrawalStatusRequest represents manual approval/rejection by Finance/Super Admin
type AdminUpdateWithdrawalStatusRequest struct {
	Status string `json:"status" binding:"required"` // success, rejected
}

// ConvertToUmrahSavingsRequest represents a sharia-compliant transfer of ujroh balance to personal Umrah savings
type ConvertToUmrahSavingsRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// ConvertToUmrahSavingsResponse represents the result of converting wallet balance to Umrah savings
type ConvertToUmrahSavingsResponse struct {
	AgentID              uuid.UUID `json:"agent_id"`
	UserID               uuid.UUID `json:"user_id"`
	SavingsAccountNumber string    `json:"savings_account_number"`
	ConvertedAmount      float64   `json:"converted_amount"`
	WalletBalanceAfter   float64   `json:"wallet_balance_after"`
	SavingsBalanceAfter  float64   `json:"savings_balance_after"`
	ConvertedAt          time.Time `json:"converted_at"`
}

// VerifyUmrahStatusRequest represents admin verification for Golden Ka'bah Badge (has_completed_umrah)
type VerifyUmrahStatusRequest struct {
	HasCompletedUmrah bool `json:"has_completed_umrah"`
}
