package service

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
)

type AgentService interface {
	GetDashboard(ctx context.Context, userID uuid.UUID) (*domain.AgentDashboardResponse, error)
	GetDirectSponsors(ctx context.Context, userID uuid.UUID) (*domain.DirectSponsorsResponse, error)
	GetLeaderboard(ctx context.Context) (*domain.LeaderboardResponse, error)
	GetAllAgents(ctx context.Context) ([]domain.AgentAdminResponse, error)
	GetGenealogyTree(ctx context.Context, rootID *uuid.UUID) ([]domain.GenealogyNode, error)
	UpdateAgentProfile(ctx context.Context, agentID uuid.UUID, req *domain.AdminUpdateAgentProfileRequest) (*domain.AgentAdminResponse, error)
}

type agentService struct {
	cfg              *config.Config
	agentRepo        postgres.AgentRepository
	userRepo         postgres.UserRepository
	cacheMu          sync.RWMutex
	cachedAgents     []domain.AgentAdminResponse
	cachedAgentsAt   time.Time
	cachedBoard      *domain.LeaderboardResponse
	cachedBoardAt    time.Time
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

type networkMetrics struct {
	childrenByUpline map[uuid.UUID][]domain.AgentWithUser
	totalLegMemo     map[uuid.UUID]int64
	maxGenMemo       map[uuid.UUID]int
}

func buildNetworkMetrics(allAgents []domain.AgentWithUser) *networkMetrics {
	m := &networkMetrics{
		childrenByUpline: make(map[uuid.UUID][]domain.AgentWithUser),
		totalLegMemo:     make(map[uuid.UUID]int64, len(allAgents)),
		maxGenMemo:       make(map[uuid.UUID]int, len(allAgents)),
	}
	for _, a := range allAgents {
		if a.UplineID != nil {
			m.childrenByUpline[*a.UplineID] = append(m.childrenByUpline[*a.UplineID], a)
		}
	}
	return m
}

func (m *networkMetrics) totalLegAgents(agentID uuid.UUID, visiting map[uuid.UUID]bool) int64 {
	if val, ok := m.totalLegMemo[agentID]; ok {
		return val
	}
	if visiting[agentID] {
		return 0
	}
	visiting[agentID] = true
	var total int64
	for _, child := range m.childrenByUpline[agentID] {
		total += 1 + m.totalLegAgents(child.AgentID, visiting)
	}
	delete(visiting, agentID)
	m.totalLegMemo[agentID] = total
	return total
}

func (m *networkMetrics) maxGeneration(agentID uuid.UUID, visiting map[uuid.UUID]bool) int {
	if val, ok := m.maxGenMemo[agentID]; ok {
		return val
	}
	if visiting[agentID] {
		return 0
	}
	visiting[agentID] = true
	maxDepth := 0
	for _, child := range m.childrenByUpline[agentID] {
		d := 1 + m.maxGeneration(child.AgentID, visiting)
		if d > maxDepth {
			maxDepth = d
		}
	}
	delete(visiting, agentID)
	m.maxGenMemo[agentID] = maxDepth
	return maxDepth
}

// GetDirectSponsors returns only G1 partners directly sponsored by the authenticated agent (Blind Tree Policy compliant),
// along with the total agent development count under each G1 sponsor's leg.
func (s *agentService) GetDirectSponsors(ctx context.Context, userID uuid.UUID) (*domain.DirectSponsorsResponse, error) {
	agent, err := s.agentRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data mitra: %w", err)
	}

	allAgents, err := s.agentRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat daftar sponsor langsung: %w", err)
	}
	metrics := buildNetworkMetrics(allAgents)
	directChildren := metrics.childrenByUpline[agent.ID]

	items := make([]domain.DirectSponsorItem, 0, len(directChildren))
	visiting := make(map[uuid.UUID]bool)
	for _, r := range directChildren {
		legCount := 1 + metrics.totalLegAgents(r.AgentID, visiting)
		items = append(items, domain.DirectSponsorItem{
			AgentID:           r.AgentID,
			Name:              r.Name,
			Email:             r.Email,
			Phone:             r.Phone,
			ReferralCode:      r.ReferralCode,
			RankCode:          r.RankCode,
			HasCompletedUmrah: r.HasCompletedUmrah,
			Status:            r.Status,
			LegAgentsCount:    legCount,
			CreatedAt:         r.CreatedAt,
		})
	}

	totalLeg := metrics.totalLegAgents(agent.ID, visiting)
	return &domain.DirectSponsorsResponse{
		TotalDirectSponsors: int64(len(items)),
		TotalLegAgents:      totalLeg,
		Sponsors:            items,
	}, nil
}

// GetLeaderboard returns top-ranked partners across Direct Sponsors, Leg Development, and Generation Depth.
func (s *agentService) GetLeaderboard(ctx context.Context) (*domain.LeaderboardResponse, error) {
	s.cacheMu.RLock()
	if s.cachedBoard != nil && time.Since(s.cachedBoardAt) < 15*time.Second {
		cached := s.cachedBoard
		s.cacheMu.RUnlock()
		return cached, nil
	}
	s.cacheMu.RUnlock()

	allAgents, err := s.agentRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data leaderboard: %w", err)
	}
	metrics := buildNetworkMetrics(allAgents)
	visiting := make(map[uuid.UUID]bool)

	entries := make([]domain.LeaderboardEntry, 0, len(allAgents))
	for _, a := range allAgents {
		entries = append(entries, domain.LeaderboardEntry{
			AgentID:             a.AgentID,
			Name:                a.Name,
			ReferralCode:        a.ReferralCode,
			RankCode:            a.RankCode,
			DirectSponsorsCount: int64(len(metrics.childrenByUpline[a.AgentID])),
			TotalLegAgents:      metrics.totalLegAgents(a.AgentID, visiting),
			MaxGeneration:       metrics.maxGeneration(a.AgentID, visiting),
		})
	}

	topSponsors := append([]domain.LeaderboardEntry(nil), entries...)
	sort.Slice(topSponsors, func(i, j int) bool {
		if topSponsors[i].DirectSponsorsCount != topSponsors[j].DirectSponsorsCount {
			return topSponsors[i].DirectSponsorsCount > topSponsors[j].DirectSponsorsCount
		}
		return topSponsors[i].TotalLegAgents > topSponsors[j].TotalLegAgents
	})

	topLegs := append([]domain.LeaderboardEntry(nil), entries...)
	sort.Slice(topLegs, func(i, j int) bool {
		if topLegs[i].TotalLegAgents != topLegs[j].TotalLegAgents {
			return topLegs[i].TotalLegAgents > topLegs[j].TotalLegAgents
		}
		return topLegs[i].DirectSponsorsCount > topLegs[j].DirectSponsorsCount
	})

	topGen := append([]domain.LeaderboardEntry(nil), entries...)
	sort.Slice(topGen, func(i, j int) bool {
		if topGen[i].MaxGeneration != topGen[j].MaxGeneration {
			return topGen[i].MaxGeneration > topGen[j].MaxGeneration
		}
		return topGen[i].TotalLegAgents > topGen[j].TotalLegAgents
	})

	limit := func(list []domain.LeaderboardEntry) []domain.LeaderboardEntry {
		if len(list) > 20 {
			return list[:20]
		}
		return list
	}

	res := &domain.LeaderboardResponse{
		TopSponsors:  limit(topSponsors),
		TopLegAgents: limit(topLegs),
		TopGenerasi:  limit(topGen),
	}
	s.cacheMu.Lock()
	s.cachedBoard = res
	s.cachedBoardAt = time.Now()
	s.cacheMu.Unlock()
	return res, nil
}

// GetAllAgents returns list of all registered agents for Super Admin
func (s *agentService) GetAllAgents(ctx context.Context) ([]domain.AgentAdminResponse, error) {
	s.cacheMu.RLock()
	if s.cachedAgents != nil && time.Since(s.cachedAgentsAt) < 15*time.Second {
		cached := s.cachedAgents
		s.cacheMu.RUnlock()
		return cached, nil
	}
	s.cacheMu.RUnlock()

	agents, err := s.agentRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat daftar mitra admin: %w", err)
	}

	metrics := buildNetworkMetrics(agents)
	visiting := make(map[uuid.UUID]bool)

	response := make([]domain.AgentAdminResponse, 0, len(agents))
	for _, a := range agents {
		directCount := int64(len(metrics.childrenByUpline[a.AgentID]))
		totalLeg := metrics.totalLegAgents(a.AgentID, visiting)
		maxGen := metrics.maxGeneration(a.AgentID, visiting)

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
			TotalLegAgents:    totalLeg,
			MaxGeneration:     maxGen,
			CreatedAt:         a.CreatedAt,
		})
	}

	s.cacheMu.Lock()
	s.cachedAgents = response
	s.cachedAgentsAt = time.Now()
	s.cacheMu.Unlock()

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
	s.cacheMu.Lock()
	s.cachedAgents = nil
	s.cachedBoard = nil
	s.cacheMu.Unlock()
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
