package domain

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// RegisterRequest represents the payload for agent registration
type RegisterRequest struct {
	Name              string `json:"name" binding:"required,min=3,max=150"`
	Email             string `json:"email" binding:"required,email,max=150"`
	Phone             string `json:"phone" binding:"required,min=10,max=30"`
	Password          string `json:"password" binding:"required,min=8"`
	NIK               string `json:"nik" binding:"required,len=16"`
	ReferralCode      string `json:"referral_code"` // Optional upline referral code
	BankName          string `json:"bank_name" binding:"required"`
	BankAccountNumber string `json:"bank_account_number" binding:"required"`
	BankAccountHolder string `json:"bank_account_holder" binding:"required"`
}

// LoginRequest represents identifier (email/phone) and password
type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"` // Can be email or phone
	Password   string `json:"password" binding:"required"`
}

// TokenClaims represents the secure JWT dual-token payload
type TokenClaims struct {
	UserID            uuid.UUID  `json:"user_id"`
	AgentID           *uuid.UUID `json:"agent_id,omitempty"`
	Role              string     `json:"role"`
	HasCompletedUmrah bool       `json:"has_completed_umrah"`
	TokenType         string     `json:"token_type"` // "access" or "refresh"
	jwt.RegisteredClaims
}

// TokenPair represents generated access and refresh tokens
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"` // Access token expiry in seconds
}

// LoginResponse returns tokens and user profile
type LoginResponse struct {
	AccessToken  string              `json:"access_token"`
	RefreshToken string              `json:"refresh_token"`
	TokenType    string              `json:"token_type"`
	ExpiresIn    int64               `json:"expires_in"`
	User         UserProfileResponse `json:"user"`
}

// RefreshTokenRequest contains the refresh token payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AgentProfileResponse provides the sanitized agent profile
type AgentProfileResponse struct {
	ID                uuid.UUID  `json:"id"`
	ReferralCode      string     `json:"referral_code"`
	RankCode          string     `json:"rank_code"`
	HasCompletedUmrah bool       `json:"has_completed_umrah"`
	WalletBalance     float64    `json:"wallet_balance"`
	NIK               string     `json:"nik"`
	BankName          string     `json:"bank_name"`
	BankAccountNumber string     `json:"bank_account_number"`
	BankAccountHolder string     `json:"bank_account_holder"`
	Status            string     `json:"status"`
	UplineID          *uuid.UUID `json:"upline_id,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

// UserProfileResponse provides full user details + agent profile
type UserProfileResponse struct {
	ID        uuid.UUID             `json:"id"`
	Name      string                `json:"name"`
	Email     string                `json:"email"`
	Phone     string                `json:"phone"`
	Role      string                `json:"role"`
	IsActive  bool                  `json:"is_active"`
	Agent     *AgentProfileResponse `json:"agent,omitempty"`
	CreatedAt time.Time             `json:"created_at"`
}

// AgentDashboardResponse represents the Blind Tree Policy dashboard
// (Mitra can ONLY see own balance, referral link, and personal direct achievements; CANNOT see downline network tree)
type AgentDashboardResponse struct {
	AgentID           uuid.UUID `json:"agent_id"`
	Name              string    `json:"name"`
	ReferralCode      string    `json:"referral_code"`
	ReferralLink      string    `json:"referral_link"`
	RankCode          string    `json:"rank_code"`
	HasCompletedUmrah bool      `json:"has_completed_umrah"`
	WalletBalance     float64   `json:"wallet_balance"`
	TotalDirectSyiar  int64     `json:"total_direct_syiar"`
	Status            string    `json:"status"`
	CanWithdraw       bool      `json:"can_withdraw"`
	WithdrawNotice    string    `json:"withdraw_notice,omitempty"`
}

// DirectSponsorItem represents a G1 partner directly sponsored by the authenticated agent
type DirectSponsorItem struct {
	AgentID           uuid.UUID `json:"agent_id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	ReferralCode      string    `json:"referral_code"`
	RankCode          string    `json:"rank_code"`
	HasCompletedUmrah bool      `json:"has_completed_umrah"`
	Status            string    `json:"status"`
	LegAgentsCount    int64     `json:"leg_agents_count"`
	CreatedAt         time.Time `json:"created_at"`
}

// DirectSponsorsResponse summarizes direct G1 sponsors and total agent development across their legs
type DirectSponsorsResponse struct {
	TotalDirectSponsors int64               `json:"total_direct_sponsors"`
	TotalLegAgents      int64               `json:"total_leg_agents"`
	Sponsors            []DirectSponsorItem `json:"sponsors"`
}

// LeaderboardEntry represents a single agent ranking row on the Leader Board
type LeaderboardEntry struct {
	AgentID             uuid.UUID `json:"agent_id"`
	Name                string    `json:"name"`
	ReferralCode        string    `json:"referral_code"`
	RankCode            string    `json:"rank_code"`
	DirectSponsorsCount int64     `json:"direct_sponsors_count"`
	TotalLegAgents      int64     `json:"total_leg_agents"`
	MaxGeneration       int       `json:"max_generation"`
}

// LeaderboardResponse groups rankings for Top Sponsor, Top Leg Development, and Top Generation
type LeaderboardResponse struct {
	TopSponsors  []LeaderboardEntry `json:"top_sponsors"`
	TopLegAgents []LeaderboardEntry `json:"top_leg_agents"`
	TopGenerasi  []LeaderboardEntry `json:"top_generasi"`
}

// AgentAdminResponse represents detailed agent info for Super Admin
type AgentAdminResponse struct {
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
	DirectDownlines   int64      `json:"direct_downlines"`
	TotalLegAgents    int64      `json:"total_leg_agents"`
	MaxGeneration     int        `json:"max_generation"`
	CreatedAt         time.Time  `json:"created_at"`
}

// AdminUpdateAgentProfileRequest represents profile & rank update payload by Super Admin
type AdminUpdateAgentProfileRequest struct {
	Name              string `json:"name" binding:"required,min=2,max=150"`
	Email             string `json:"email" binding:"required,email"`
	Phone             string `json:"phone" binding:"required,min=8,max=30"`
	RankCode          string `json:"rank_code" binding:"required,oneof=CNPB PB KD M ME GM"`
	NIK               string `json:"nik"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	Status            string `json:"status" binding:"required,oneof=active suspended inactive"`
	HasCompletedUmrah bool   `json:"has_completed_umrah"`
	NewPassword       string `json:"new_password" binding:"omitempty,min=8,max=100"`
}

// UpdateProfileRequest represents the payload for authenticated user self-profile update
type UpdateProfileRequest struct {
	Name              string `json:"name" binding:"required,min=2,max=150"`
	Phone             string `json:"phone" binding:"required,min=8,max=30"`
	NIK               string `json:"nik" binding:"omitempty,len=16"`
	BankName          string `json:"bank_name" binding:"omitempty,max=50"`
	BankAccountNumber string `json:"bank_account_number" binding:"omitempty,max=50"`
	BankAccountHolder string `json:"bank_account_holder" binding:"omitempty,max=150"`
}

// ChangePasswordRequest represents the payload for changing the authenticated user's password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=100"`
}
