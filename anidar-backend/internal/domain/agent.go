package domain

import (
	"time"

	"github.com/google/uuid"
)

// Agent Rank Constants
const (
	RankCNPB = "CNPB" // Calon Nasabah / Mitra Baru
	RankPB   = "PB"   // Pensyiar Baitullah
	RankKD   = "KD"   // Koordinator Desa
	RankM    = "M"    // Manajer
	RankME   = "ME"   // Manajer Eksekutif
	RankGM   = "GM"   // General Manager
)

// Agent Status Constants
const (
	AgentStatusActive    = "active"
	AgentStatusSuspended = "suspended"
	AgentStatusInactive  = "inactive"
)

// Agent represents partner profile in PostgreSQL agents table
type Agent struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID            uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	UplineID          *uuid.UUID `gorm:"type:uuid;index" json:"upline_id"`
	ReferralCode      string     `gorm:"type:varchar(30);uniqueIndex;not null" json:"referral_code"`
	RankCode          string     `gorm:"type:varchar(10);default:'CNPB';not null" json:"rank_code"`
	HasCompletedUmrah bool       `gorm:"default:false;not null" json:"has_completed_umrah"`
	UmrahVerifiedAt   *time.Time `json:"umrah_verified_at,omitempty"`
	UmrahVerifiedBy   *uuid.UUID `gorm:"type:uuid" json:"umrah_verified_by,omitempty"`
	WalletBalance     float64    `gorm:"type:numeric(15,2);default:0.00;not null" json:"wallet_balance"`
	NIK               string     `gorm:"type:varchar(30);uniqueIndex" json:"nik"`
	BankName          string     `gorm:"type:varchar(50)" json:"bank_name"`
	BankAccountNumber string     `gorm:"type:varchar(50)" json:"bank_account_number"`
	BankAccountHolder string     `gorm:"type:varchar(150)" json:"bank_account_holder"`
	IDCardImage       string     `gorm:"type:varchar(255)" json:"id_card_image,omitempty"`
	Status            string     `gorm:"type:varchar(20);default:'active';not null" json:"status"`
	CreatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	User   *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Upline *Agent `gorm:"foreignKey:UplineID" json:"upline,omitempty"`
}

func (Agent) TableName() string {
	return "agents"
}

// AgentHierarchy represents a node in upline/downline CTE query
type AgentHierarchy struct {
	Level             int        `json:"level"`
	AgentID           uuid.UUID  `json:"agent_id"`
	UserID            uuid.UUID  `json:"user_id"`
	Name              string     `json:"name"`
	ReferralCode      string     `json:"referral_code"`
	RankCode          string     `json:"rank_code"`
	HasCompletedUmrah bool       `json:"has_completed_umrah"`
	UplineID          *uuid.UUID `json:"upline_id"`
}

// GenealogyNode represents an administrative view of network tree
type GenealogyNode struct {
	AgentID           uuid.UUID       `json:"agent_id"`
	UserID            uuid.UUID       `json:"user_id"`
	Name              string          `json:"name"`
	Email             string          `json:"email"`
	Phone             string          `json:"phone"`
	ReferralCode      string          `json:"referral_code"`
	RankCode          string          `json:"rank_code"`
	HasCompletedUmrah bool            `json:"has_completed_umrah"`
	WalletBalance     float64         `json:"wallet_balance"`
	Status            string          `json:"status"`
	UplineID          *uuid.UUID      `json:"upline_id"`
	Depth             int             `json:"depth"`
	DirectDownlines   int             `json:"direct_downlines"`
	Children          []GenealogyNode `json:"children,omitempty"`
}

// AgentWithUser represents an agent joined with basic user info
type AgentWithUser struct {
	AgentID           uuid.UUID  `json:"agent_id"`
	UserID            uuid.UUID  `json:"user_id"`
	Name              string     `json:"name"`
	Email             string     `json:"email"`
	Phone             string     `json:"phone"`
	ReferralCode      string     `json:"referral_code"`
	RankCode          string     `json:"rank_code"`
	HasCompletedUmrah bool       `json:"has_completed_umrah"`
	WalletBalance     float64    `json:"wallet_balance"`
	NIK               string     `json:"nik"`
	BankName          string     `json:"bank_name"`
	BankAccountNumber string     `json:"bank_account_number"`
	BankAccountHolder string     `json:"bank_account_holder"`
	Status            string     `json:"status"`
	UplineID          *uuid.UUID `json:"upline_id"`
	UplineName        string     `json:"upline_name,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}
