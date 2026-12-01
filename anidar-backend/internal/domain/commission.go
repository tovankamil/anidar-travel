package domain

import (
	"time"

	"github.com/google/uuid"
)

// Commission Type Constants
const (
	CommissionTypeDirectSponsor      = "direct_sponsor"
	CommissionTypeGenerationOverride = "generation_override"
)

// Commission Status Constants
const (
	CommissionStatusCredited = "credited"
	CommissionStatusReversed = "reversed"
	CommissionStatusPending  = "pending"
)

// Merchandise Shipping Status
const (
	ShippingStatusProcessing = "processing"
	ShippingStatusShipped    = "shipped"
	ShippingStatusDelivered  = "delivered"
	ShippingStatusCancelled  = "cancelled"
)

// Commission represents Pos 4 & 5 distribution in commissions table
type Commission struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TransactionID      uuid.UUID `gorm:"type:uuid;index;not null" json:"transaction_id"`
	BeneficiaryAgentID uuid.UUID `gorm:"type:uuid;index;not null" json:"beneficiary_agent_id"`
	GenerationLevel    int       `gorm:"type:int;not null" json:"generation_level"` // 1 s/d 5
	CommissionType     string    `gorm:"type:varchar(50);not null" json:"commission_type"`
	Amount             float64   `gorm:"type:numeric(15,2);not null" json:"amount"`
	IsRankUpgraded     bool      `gorm:"default:false;not null" json:"is_rank_upgraded"`
	Status             string    `gorm:"type:varchar(20);default:'credited';not null" json:"status"`
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`

	// Associations
	BeneficiaryAgent *Agent       `gorm:"foreignKey:BeneficiaryAgentID" json:"beneficiary_agent,omitempty"`
	Transaction      *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

func (Commission) TableName() string {
	return "commissions"
}

// SavingsAccount represents Pos 1: Tabungan Umroh Jamaah (Rp 100.000)
type SavingsAccount struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	AccountNumber string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"account_number"`
	Balance       float64   `gorm:"type:numeric(15,2);default:0.00;not null" json:"balance"`
	Status        string    `gorm:"type:varchar(20);default:'active';not null" json:"status"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (SavingsAccount) TableName() string {
	return "savings_accounts"
}

// MerchandiseOrder represents Pos 2: Dynamic Starter Kit Order (Rp 350.000 - (Rp 50.000 * N_upgrade))
type MerchandiseOrder struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TransactionID   uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"transaction_id"`
	UserID          uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	BudgetAllocated float64    `gorm:"type:numeric(15,2);not null" json:"budget_allocated"`
	PackageItems    string     `gorm:"type:text;not null" json:"package_items"`
	ShippingStatus  string     `gorm:"type:varchar(20);default:'processing';not null" json:"shipping_status"`
	CourierName     string     `gorm:"type:varchar(50)" json:"courier_name,omitempty"`
	TrackingNumber  string     `gorm:"type:varchar(100)" json:"tracking_number,omitempty"`
	ShippedAt       *time.Time `json:"shipped_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	User        *User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

func (MerchandiseOrder) TableName() string {
	return "merchandise_orders"
}

// RewardPoolLedger represents Pos 3: Cadangan Reward Pool (Rp 50.000 + Undistributed buffer)
type RewardPoolLedger struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TransactionID uuid.UUID `gorm:"type:uuid;index;not null" json:"transaction_id"`
	Amount        float64   `gorm:"type:numeric(15,2);not null" json:"amount"`
	Description   string    `gorm:"type:varchar(255)" json:"description"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`

	// Associations
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

func (RewardPoolLedger) TableName() string {
	return "reward_pool_ledger"
}

// EvaluateRankUpgrade verifies if upline at given level qualifies for career rank upgrade (+Rp 50.000)
// Per Business Plan (DOKUMENTASI_SISTEM_BONUS_ANIDAR_TRAVEL.md 4.1 & 4.2):
// G3, G4, and G5 each qualify when upline rank is KD, M, ME, or GM (>= KD).
func EvaluateRankUpgrade(generation int, rankCode string) bool {
	if generation >= 3 && generation <= 5 {
		return rankCode == RankKD || rankCode == RankM || rankCode == RankME || rankCode == RankGM
	}
	return false
}

// CommissionBreakdownResponse provides 100% transparent audit of the 5-Pos Zero-Deficit split
type CommissionBreakdownResponse struct {
	TransactionID    uuid.UUID                `json:"transaction_id"`
	InvoiceNo        string                   `json:"invoice_no"`
	PackageCode      string                   `json:"package_code"`
	TotalPaid        float64                  `json:"total_paid"`  // Always Rp 1.000.000
	TotalSpent       float64                  `json:"total_spent"` // Sum of all 5 pos = Rp 1.000.000
	IsZeroDeficit    bool                     `json:"is_zero_deficit"`
	Pos1Savings      Pos1SavingsBreakdown     `json:"pos_1_savings"`
	Pos2Merchandise  Pos2MerchandiseBreakdown `json:"pos_2_merchandise"`
	Pos3RewardPool   Pos3RewardPoolBreakdown  `json:"pos_3_reward_pool"`
	Pos45Commissions []PosCommissionBreakdown `json:"pos_4_5_commissions"`
	TotalCommission  float64                  `json:"total_commission"`
	UpgradeCount     int                      `json:"upgrade_count"`
	PaidAt           *time.Time               `json:"paid_at,omitempty"`
}

type Pos1SavingsBreakdown struct {
	AccountNumber string  `json:"account_number"`
	Amount        float64 `json:"amount"` // Rp 100.000
	TotalBalance  float64 `json:"total_balance"`
}

type Pos2MerchandiseBreakdown struct {
	BudgetAllocated float64 `json:"budget_allocated"` // Rp 350.000 - (50.000 * N_up)
	UpgradeCount    int     `json:"upgrade_count"`
	PackageItems    string  `json:"package_items"`
	ShippingStatus  string  `json:"shipping_status"`
}

type Pos3RewardPoolBreakdown struct {
	BaseAmount          float64 `json:"base_amount"`          // Rp 50.000
	UndistributedAmount float64 `json:"undistributed_amount"` // Sisa ujroh dari upline yang tidak ada
	TotalAmount         float64 `json:"total_amount"`
	Description         string  `json:"description,omitempty"`
}

type PosCommissionBreakdown struct {
	GenerationLevel int        `json:"generation_level"`
	AgentID         *uuid.UUID `json:"agent_id,omitempty"`
	AgentName       string     `json:"agent_name,omitempty"`
	ReferralCode    string     `json:"referral_code,omitempty"`
	RankCode        string     `json:"rank_code,omitempty"`
	BaseAmount      float64    `json:"base_amount"`
	FinalAmount     float64    `json:"final_amount"`
	IsRankUpgraded  bool       `json:"is_rank_upgraded"`
	Status          string     `json:"status"`
}

// DPBonusBeneficiaryItem represents a single G1-G5 commission recipient for a paid DP transaction
type DPBonusBeneficiaryItem struct {
	BeneficiaryAgentID      uuid.UUID `json:"beneficiary_agent_id"`
	BeneficiaryName         string    `json:"beneficiary_name"`
	BeneficiaryReferralCode string    `json:"beneficiary_referral_code"`
	GenerationLevel         int       `json:"generation_level"`
	RankCode                string    `json:"rank_code"`
	Amount                  float64   `json:"amount"`
	IsRankUpgraded          bool      `json:"is_rank_upgraded"`
}

// DPBonusHistoryItem represents an Admin/Finance audit row for a paid DP transaction & its 5-pos split
type DPBonusHistoryItem struct {
	TransactionID      uuid.UUID                `json:"transaction_id"`
	InvoiceNo          string                   `json:"invoice_no"`
	Amount             float64                  `json:"amount"`
	PaymentMethod      string                   `json:"payment_method"`
	PaymentChannel     string                   `json:"payment_channel,omitempty"`
	PaymentSourceLabel string                   `json:"payment_source_label"`
	VerifiedByName     string                   `json:"verified_by_name,omitempty"`
	PaidAt             *time.Time               `json:"paid_at,omitempty"`
	PayerUserID        uuid.UUID                `json:"payer_user_id"`
	PayerName          string                   `json:"payer_name"`
	PayerEmail         string                   `json:"payer_email"`
	PayerPhone         string                   `json:"payer_phone"`
	Pos1Savings        float64                  `json:"pos1_savings"`
	Pos2Merchandise    float64                  `json:"pos2_merchandise"`
	Pos3RewardPool     float64                  `json:"pos3_reward_pool"`
	TotalCommissions   float64                  `json:"total_commissions"`
	Commissions        []DPBonusBeneficiaryItem `json:"commissions"`
}

// AdminDPBonusSummary aggregates 5-Pos totals across all paid DP transactions
type AdminDPBonusSummary struct {
	TotalPaidDPCount      int64   `json:"total_paid_dp_count"`
	TotalDPAmount         float64 `json:"total_dp_amount"`
	TotalPos1Savings      float64 `json:"total_pos1_savings"`
	TotalPos2Merchandise  float64 `json:"total_pos2_merchandise"`
	TotalPos3RewardPool   float64 `json:"total_pos3_reward_pool"`
	TotalPos45Commissions float64 `json:"total_pos45_commissions"`
}

// AdminDPBonusHistoryResponse is the paginated response for Admin/Finance DP bonus history
type AdminDPBonusHistoryResponse struct {
	Items   []DPBonusHistoryItem `json:"items"`
	Total   int64                `json:"total"`
	Summary AdminDPBonusSummary  `json:"summary"`
}

// GenerationSummaryItem summarizes commissions for a single generation (G1..G5)
type GenerationSummaryItem struct {
	GenerationLevel int     `json:"generation_level"`
	Label           string  `json:"label"`
	TotalRecords    int64   `json:"total_records"`
	TotalAmount     float64 `json:"total_amount"`
}

// GenerationCommissionRow represents a detailed ledger row for G1..G5 inspection & export
type GenerationCommissionRow struct {
	CommissionID    string    `json:"commission_id"`
	InvoiceNo       string    `json:"invoice_no"`
	GenerationLevel int       `json:"generation_level"`
	CommissionType  string    `json:"commission_type"`
	Amount          float64   `json:"amount"`
	Status          string    `json:"status"`
	BeneficiaryName string    `json:"beneficiary_name"`
	BeneficiaryCode string    `json:"beneficiary_code"`
	BeneficiaryRank    string    `json:"beneficiary_rank"`
	PayerName          string    `json:"payer_name"`
	PaymentMethod      string    `json:"payment_method"`
	PaymentSourceLabel string    `json:"payment_source_label"`
	CreatedAt          time.Time `json:"created_at"`
}

// AdminFinancialLedgerResponse provides bookkeeping totals (withdrawn vs remaining) for Ujroh, Reward, 5 Pos, and G1-G5 breakdown
type AdminFinancialLedgerResponse struct {
	TotalPaidDPCount     int64                     `json:"total_paid_dp_count"`
	TotalDPGross         float64                   `json:"total_dp_gross"`
	TotalUjrohAllocated  float64                   `json:"total_ujroh_allocated"`
	TotalUjrohWithdrawn  float64                   `json:"total_ujroh_withdrawn"`
	TotalUjrohPendingWD  float64                   `json:"total_ujroh_pending_wd"`
	TotalUjrohRemaining  float64                   `json:"total_ujroh_remaining"`
	TotalPos1Savings     float64                   `json:"total_pos1_savings"`
	Pos1SavingsRemaining float64                   `json:"pos1_savings_remaining"`
	TotalPos2Merchandise float64                   `json:"total_pos2_merchandise"`
	TotalPos3RewardPool  float64                   `json:"total_pos3_reward_pool"`
	Pos3RewardWithdrawn  float64                   `json:"pos3_reward_withdrawn"`
	Pos3RewardRemaining  float64                   `json:"pos3_reward_remaining"`
	Generations          []GenerationSummaryItem   `json:"generations"`
	GenerationRows       []GenerationCommissionRow `json:"generation_rows"`
}

// AgentBonusHistoryItem represents a Blind-Tree-compliant bonus history row for an Agent
type AgentBonusHistoryItem struct {
	CommissionID       uuid.UUID  `json:"commission_id"`
	TransactionID      uuid.UUID  `json:"transaction_id"`
	InvoiceNo          string     `json:"invoice_no"`
	PayerName          string     `json:"payer_name"`
	PayerPhone         string     `json:"payer_phone"`
	PaymentMethod      string     `json:"payment_method"`
	PaymentChannel     string     `json:"payment_channel,omitempty"`
	PaymentSourceLabel string     `json:"payment_source_label"`
	GenerationLevel    int        `json:"generation_level"`
	CommissionType     string     `json:"commission_type"`
	Amount             float64    `json:"amount"`
	IsRankUpgraded     bool       `json:"is_rank_upgraded"`
	Status             string     `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
	PaidAt             *time.Time `json:"paid_at,omitempty"`
}

// AgentBonusHistoryResponse is the paginated response for Agent bonus history
type AgentBonusHistoryResponse struct {
	Items []AgentBonusHistoryItem `json:"items"`
	Total int64                   `json:"total"`
}
