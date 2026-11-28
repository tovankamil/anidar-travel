package service

import (
	"context"
	"fmt"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
)

type AgentService interface {
	GetDashboard(ctx context.Context, userID uuid.UUID) (*domain.AgentDashboardResponse, error)
	GetAllAgents(ctx context.Context) ([]domain.AgentAdminResponse, error)
	GetGenealogyTree(ctx context.Context, rootID *uuid.UUID) ([]domain.GenealogyNode, error)
	UpdateAgentProfile(ctx context.Context, agentID uuid.UUID, req *domain.AdminUpdateAgentProfileRequest) (*domain.AgentAdminResponse, error)
}

type agentService struct {
	cfg       *config.Config
	agentRepo postgres.AgentRepository
	userRepo  postgres.UserRepository
}

// NewAgentService instantiates a new AgentService
func NewAgentService(
	cfg *config.Config,
	agentRepo postgres.AgentRepository,
	userRepo postgres.UserRepository,
) AgentService {
	return &agentService{
		cfg:       cfg,
		agentRepo: agentRepo,
		userRepo:  userRepo,
	}
}

// GetDashboard implements the Blind Tree Policy:
// Mitra is strictly restricted to viewing own wallet balance, personal referral link, and direct syiar count.
// Mitra CANNOT inspect or view downline network hierarchy.
func (s *agentService) GetDashboard(ctx context.Context, userID uuid.UUID) (*domain.AgentDashboardResponse, error) {
	agent, err := s.agentRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data mitra: %w", err)
	}

	// Hitung total syiar langsung (direct downlines level 1)
	directSyiarCount, err := s.agentRepo.CountDirectDownlines(ctx, agent.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal menghitung syiar langsung: %w", err)
	}

	referralLink := fmt.Sprintf("%s/register?ref=%s", s.cfg.Server.AppURL, agent.ReferralCode)

	var withdrawNotice string
	if !agent.HasCompletedUmrah {
		withdrawNotice = "Syarat penarikan dana: Mitra wajib telah menyelesaikan ibadah Umroh (has_completed_umrah = true) demi kepatuhan syariah dan regulasi internal Anidar Travel."
	}

	return &domain.AgentDashboardResponse{
		AgentID:           agent.ID,
		Name:              agent.User.Name,
		ReferralCode:      agent.ReferralCode,
		ReferralLink:      referralLink,
		RankCode:          agent.RankCode,
		HasCompletedUmrah: agent.HasCompletedUmrah,
		WalletBalance:     agent.WalletBalance,
		TotalDirectSyiar:  directSyiarCount,
		Status:            agent.Status,
		CanWithdraw:       agent.HasCompletedUmrah,
		WithdrawNotice:    withdrawNotice,
	}, nil
}

// GetAllAgents returns list of all registered agents for Super Admin
func (s *agentService) GetAllAgents(ctx context.Context) ([]domain.AgentAdminResponse, error) {
	agents, err := s.agentRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat daftar mitra admin: %w", err)
	}

	response := make([]domain.AgentAdminResponse, 0, len(agents))
	for _, a := range agents {
		directCount, _ := s.agentRepo.CountDirectDownlines(ctx, a.AgentID)

		response = append(response, domain.AgentAdminResponse{
			AgentID:           a.AgentID,
			UserID:            a.UserID,
			Name:              a.Name,
			Email:             a.Email,
			Phone:             a.Phone,
			ReferralCode:      a.ReferralCode,
			RankCode:          a.RankCode,
			HasCompletedUmrah: a.HasCompletedUmrah,
			WalletBalance:     a.WalletBalance,
			NIK:               a.NIK,
			BankName:          a.BankName,
			BankAccountNumber: a.BankAccountNumber,
			BankAccountHolder: a.BankAccountHolder,
			Status:            a.Status,
			UplineID:          a.UplineID,
			UplineName:        a.UplineName,
			DirectDownlines:   directCount,
			CreatedAt:         a.CreatedAt,
		})
	}

	return response, nil
}

// GetGenealogyTree returns hierarchical tree using PostgreSQL Recursive CTE for Super Admin ONLY
func (s *agentService) GetGenealogyTree(ctx context.Context, rootID *uuid.UUID) ([]domain.GenealogyNode, error) {
	return s.agentRepo.GetGenealogyTree(ctx, rootID)
}

// UpdateAgentProfile updates both user & agent profile fields atomically for Super Admin
func (s *agentService) UpdateAgentProfile(ctx context.Context, agentID uuid.UUID, req *domain.AdminUpdateAgentProfileRequest) (*domain.AgentAdminResponse, error) {
	updated, err := s.agentRepo.UpdateAgentProfileByAdmin(ctx, agentID, req)
	if err != nil {
		return nil, err
	}
	directCount, _ := s.agentRepo.CountDirectDownlines(ctx, updated.AgentID)
	return &domain.AgentAdminResponse{
		AgentID:           updated.AgentID,
		UserID:            updated.UserID,
		Name:              updated.Name,
		Email:             updated.Email,
		Phone:             updated.Phone,
		ReferralCode:      updated.ReferralCode,
		RankCode:          updated.RankCode,
		HasCompletedUmrah: updated.HasCompletedUmrah,
		WalletBalance:     updated.WalletBalance,
		NIK:               updated.NIK,
		BankName:          updated.BankName,
		BankAccountNumber: updated.BankAccountNumber,
		BankAccountHolder: updated.BankAccountHolder,
		Status:            updated.Status,
		UplineID:          updated.UplineID,
		UplineName:        updated.UplineName,
		DirectDownlines:   directCount,
		CreatedAt:         updated.CreatedAt,
	}, nil
}
