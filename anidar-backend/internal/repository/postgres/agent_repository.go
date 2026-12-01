package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	ErrAgentNotFound      = errors.New("profil mitra agen tidak ditemukan")
	ErrDuplicateNIK       = errors.New("NIK KTP sudah terdaftar pada sistem")
	ErrDuplicateReferral  = errors.New("kode referral sudah digunakan")
	ErrUplineNotFound     = errors.New("kode referral sponsor / upline tidak ditemukan")
	ErrInactiveUpline     = errors.New("mitra sponsor / upline saat ini berstatus tidak aktif")
)

type AgentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, agent *domain.Agent) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Agent, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.Agent, error)
	FindByReferralCode(ctx context.Context, code string) (*domain.Agent, error)
	ExistsByNIK(ctx context.Context, nik string) (bool, error)
	ExistsByReferralCode(ctx context.Context, code string) (bool, error)
	CountDirectDownlines(ctx context.Context, agentID uuid.UUID) (int64, error)
	FindDirectDownlines(ctx context.Context, agentID uuid.UUID) ([]domain.AgentWithUser, error)
	FindAll(ctx context.Context) ([]domain.AgentWithUser, error)
	FindUplineChain5Levels(ctx context.Context, agentID uuid.UUID) ([]domain.AgentHierarchy, error)
	GetGenealogyTree(ctx context.Context, rootAgentID *uuid.UUID) ([]domain.GenealogyNode, error)
	UpdateWalletBalance(ctx context.Context, tx *gorm.DB, agentID uuid.UUID, newBalance float64) error
	UpdateAgentProfileByAdmin(ctx context.Context, agentID uuid.UUID, req *domain.AdminUpdateAgentProfileRequest) (*domain.AgentWithUser, error)
	GetDB() *gorm.DB
}

type agentRepository struct {
	db *gorm.DB
}

// NewAgentRepository instantiates a new AgentRepository implementation
func NewAgentRepository(db *gorm.DB) AgentRepository {
	return &agentRepository{db: db}
}

func (r *agentRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *agentRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *agentRepository) Create(ctx context.Context, tx *gorm.DB, agent *domain.Agent) error {
	if agent.ID == uuid.Nil {
		agent.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(agent).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "agents_nik_key":
				return ErrDuplicateNIK
			case "agents_referral_code_key":
				return ErrDuplicateReferral
			}
		}
		return fmt.Errorf("failed to create agent profile: %w", err)
	}
	return nil
}

func (r *agentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Agent, error) {
	var agent domain.Agent
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Upline").
		Where("id = ?", id).
		First(&agent).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAgentNotFound
		}
		return nil, fmt.Errorf("failed to find agent by id: %w", err)
	}
	return &agent, nil
}

func (r *agentRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.Agent, error) {
	var agent domain.Agent
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Upline").
		Where("user_id = ?", userID).
		First(&agent).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAgentNotFound
		}
		return nil, fmt.Errorf("failed to find agent by user_id: %w", err)
	}
	return &agent, nil
}

func (r *agentRepository) FindByReferralCode(ctx context.Context, code string) (*domain.Agent, error) {
	var agent domain.Agent
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("referral_code = ?", code).
		First(&agent).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAgentNotFound
		}
		return nil, fmt.Errorf("failed to find agent by referral code: %w", err)
	}
	return &agent, nil
}

func (r *agentRepository) ExistsByNIK(ctx context.Context, nik string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Agent{}).
		Where("nik = ?", nik).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check NIK existence: %w", err)
	}
	return count > 0, nil
}

func (r *agentRepository) ExistsByReferralCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Agent{}).
		Where("referral_code = ?", code).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check referral code existence: %w", err)
	}
	return count > 0, nil
}

func (r *agentRepository) CountDirectDownlines(ctx context.Context, agentID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Agent{}).
		Where("upline_id = ? AND status = ?", agentID, domain.AgentStatusActive).
		Count(&count).Error

	if err != nil {
		return 0, fmt.Errorf("failed to count direct downlines: %w", err)
	}
	return count, nil
}

func (r *agentRepository) FindDirectDownlines(ctx context.Context, agentID uuid.UUID) ([]domain.AgentWithUser, error) {
	var agents []domain.AgentWithUser
	query := `
		SELECT 
			a.id AS agent_id,
			a.user_id,
			u.name,
			u.email,
			u.phone,
			a.referral_code,
			a.rank_code,
			a.has_completed_umrah,
			a.wallet_balance,
			a.status,
			a.upline_id,
			a.created_at
		FROM agents a
		JOIN users u ON a.user_id = u.id
		WHERE a.upline_id = ?
		ORDER BY a.created_at DESC
	`
	if err := r.db.WithContext(ctx).Raw(query, agentID).Scan(&agents).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch direct downlines: %w", err)
	}
	return agents, nil
}

func (r *agentRepository) FindAll(ctx context.Context) ([]domain.AgentWithUser, error) {
	var agents []domain.AgentWithUser
	query := `
		SELECT 
			a.id AS agent_id,
			a.user_id,
			u.name,
			u.email,
			u.phone,
			a.referral_code,
			a.rank_code,
			a.has_completed_umrah,
			a.wallet_balance,
			COALESCE(a.nik, '') AS nik,
			COALESCE(a.bank_name, '') AS bank_name,
			COALESCE(a.bank_account_number, '') AS bank_account_number,
			COALESCE(a.bank_account_holder, '') AS bank_account_holder,
			a.status,
			a.upline_id,
			COALESCE(up_u.name, '') AS upline_name,
			a.created_at
		FROM agents a
		JOIN users u ON a.user_id = u.id
		LEFT JOIN agents up_a ON a.upline_id = up_a.id
		LEFT JOIN users up_u ON up_a.user_id = up_u.id
		ORDER BY a.created_at ASC
	`
	if err := r.db.WithContext(ctx).Raw(query).Scan(&agents).Error; err != nil {
		return nil, fmt.Errorf("failed to find all agents: %w", err)
	}
	return agents, nil
}

// FindUplineChain5Levels executes PostgreSQL Recursive CTE to retrieve up to 5 levels of upline
func (r *agentRepository) FindUplineChain5Levels(ctx context.Context, agentID uuid.UUID) ([]domain.AgentHierarchy, error) {
	var uplines []domain.AgentHierarchy
	query := `
		WITH RECURSIVE upline_tree AS (
			-- Anchor Member: direct upline (level 1)
			SELECT 
				1 AS level,
				a.id AS agent_id,
				a.user_id,
				u.name,
				a.referral_code,
				a.rank_code,
				a.has_completed_umrah,
				a.upline_id
			FROM agents a
			JOIN users u ON a.user_id = u.id
			WHERE a.id = (SELECT upline_id FROM agents WHERE id = ?)

			UNION ALL

			-- Recursive Member: walk up the tree up to level 5
			SELECT 
				ut.level + 1 AS level,
				a.id AS agent_id,
				a.user_id,
				u.name,
				a.referral_code,
				a.rank_code,
				a.has_completed_umrah,
				a.upline_id
			FROM agents a
			JOIN users u ON a.user_id = u.id
			JOIN upline_tree ut ON a.id = ut.upline_id
			WHERE ut.level < 5
		)
		SELECT level, agent_id, user_id, name, referral_code, rank_code, has_completed_umrah, upline_id
		FROM upline_tree
		ORDER BY level ASC;
	`
	if err := r.db.WithContext(ctx).Raw(query, agentID).Scan(&uplines).Error; err != nil {
		return nil, fmt.Errorf("failed to query 5 levels upline chain: %w", err)
	}
	return uplines, nil
}

// GetGenealogyTree builds a hierarchical tree representation for Super Admin
func (r *agentRepository) GetGenealogyTree(ctx context.Context, rootAgentID *uuid.UUID) ([]domain.GenealogyNode, error) {
	// 1. Fetch all nodes with recursive depth
	var flatNodes []struct {
		AgentID           uuid.UUID  `gorm:"column:agent_id"`
		UserID            uuid.UUID  `gorm:"column:user_id"`
		Name              string     `gorm:"column:name"`
		Email             string     `gorm:"column:email"`
		Phone             string     `gorm:"column:phone"`
		ReferralCode      string     `gorm:"column:referral_code"`
		RankCode          string     `gorm:"column:rank_code"`
		HasCompletedUmrah bool       `gorm:"column:has_completed_umrah"`
		WalletBalance     float64    `gorm:"column:wallet_balance"`
		Status            string     `gorm:"column:status"`
		UplineID          *uuid.UUID `gorm:"column:upline_id"`
		Depth             int        `gorm:"column:depth"`
	}

	var query string
	var args []interface{}

	if rootAgentID != nil {
		query = `
			WITH RECURSIVE downline_tree AS (
				SELECT 
					0 AS depth,
					a.id AS agent_id,
					a.user_id,
					u.name,
					u.email,
					u.phone,
					a.referral_code,
					a.rank_code,
					a.has_completed_umrah,
					a.wallet_balance,
					a.status,
					a.upline_id
				FROM agents a
				JOIN users u ON a.user_id = u.id
				WHERE a.id = ?

				UNION ALL

				SELECT 
					dt.depth + 1,
					a.id,
					a.user_id,
					u.name,
					u.email,
					u.phone,
					a.referral_code,
					a.rank_code,
					a.has_completed_umrah,
					a.wallet_balance,
					a.status,
					a.upline_id
				FROM agents a
				JOIN users u ON a.user_id = u.id
				JOIN downline_tree dt ON a.upline_id = dt.agent_id
				WHERE dt.depth < 8
			)
			SELECT * FROM downline_tree ORDER BY depth ASC, name ASC LIMIT 1500;
		`
		args = append(args, *rootAgentID)
	} else {
		query = `
			WITH RECURSIVE network_tree AS (
				SELECT 
					0 AS depth,
					a.id AS agent_id,
					a.user_id,
					u.name,
					u.email,
					u.phone,
					a.referral_code,
					a.rank_code,
					a.has_completed_umrah,
					a.wallet_balance,
					a.status,
					a.upline_id
				FROM agents a
				JOIN users u ON a.user_id = u.id
				WHERE a.upline_id IS NULL

				UNION ALL

				SELECT 
					nt.depth + 1,
					a.id,
					a.user_id,
					u.name,
					u.email,
					u.phone,
					a.referral_code,
					a.rank_code,
					a.has_completed_umrah,
					a.wallet_balance,
					a.status,
					a.upline_id
				FROM agents a
				JOIN users u ON a.user_id = u.id
				JOIN network_tree nt ON a.upline_id = nt.agent_id
				WHERE nt.depth < 5
			)
			SELECT * FROM network_tree ORDER BY depth ASC, name ASC LIMIT 1500;
		`
	}

	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&flatNodes).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch genealogy tree CTE: %w", err)
	}

	// 2. Build tree in memory
	nodeMap := make(map[uuid.UUID]*domain.GenealogyNode)
	childrenMap := make(map[uuid.UUID][]*domain.GenealogyNode)

	for _, fn := range flatNodes {
		node := &domain.GenealogyNode{
			AgentID:           fn.AgentID,
			UserID:            fn.UserID,
			Name:              fn.Name,
			Email:             fn.Email,
			Phone:             fn.Phone,
			ReferralCode:      fn.ReferralCode,
			RankCode:          fn.RankCode,
			HasCompletedUmrah: fn.HasCompletedUmrah,
			WalletBalance:     fn.WalletBalance,
			Status:            fn.Status,
			UplineID:          fn.UplineID,
			Depth:             fn.Depth,
			Children:          []domain.GenealogyNode{},
		}
		nodeMap[fn.AgentID] = node

		if fn.UplineID != nil {
			childrenMap[*fn.UplineID] = append(childrenMap[*fn.UplineID], node)
		}
	}

	// Populate Children bottom-up (deepest depth first) so value copies include all nested descendants
	for i := len(flatNodes) - 1; i >= 0; i-- {
		fn := flatNodes[i]
		if children, exists := childrenMap[fn.AgentID]; exists {
			nodeMap[fn.AgentID].DirectDownlines = len(children)
			for _, child := range children {
				nodeMap[fn.AgentID].Children = append(nodeMap[fn.AgentID].Children, *child)
			}
		}
	}

	var rootNodes []domain.GenealogyNode
	for _, fn := range flatNodes {
		if (rootAgentID != nil && fn.AgentID == *rootAgentID) || (rootAgentID == nil && fn.UplineID == nil) {
			rootNodes = append(rootNodes, *nodeMap[fn.AgentID])
		}
	}

	return rootNodes, nil
}

func (r *agentRepository) UpdateWalletBalance(ctx context.Context, tx *gorm.DB, agentID uuid.UUID, newBalance float64) error {
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Model(&domain.Agent{}).
		Where("id = ?", agentID).
		Update("wallet_balance", newBalance).Error; err != nil {
		return fmt.Errorf("failed to update wallet balance: %w", err)
	}
	return nil
}

func (r *agentRepository) UpdateAgentProfileByAdmin(ctx context.Context, agentID uuid.UUID, req *domain.AdminUpdateAgentProfileRequest) (*domain.AgentWithUser, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var agent domain.Agent
		if err := tx.First(&agent, "id = ?", agentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAgentNotFound
			}
			return fmt.Errorf("failed to find agent: %w", err)
		}

		// Update user identity fields (and password if provided)
		userUpdates := map[string]interface{}{
			"name":  req.Name,
			"email": req.Email,
			"phone": req.Phone,
		}
		if trimmedPwd := strings.TrimSpace(req.NewPassword); trimmedPwd != "" {
			hashedPwd, hashErr := utils.HashPassword(trimmedPwd)
			if hashErr != nil {
				return fmt.Errorf("failed to hash new password: %w", hashErr)
			}
			userUpdates["password_hash"] = hashedPwd
		}

		if err := tx.Model(&domain.User{}).
			Where("id = ?", agent.UserID).
			Updates(userUpdates).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if pgErr.ConstraintName == "users_email_key" {
					return ErrDuplicateEmail
				}
				if pgErr.ConstraintName == "users_phone_key" {
					return ErrDuplicatePhone
				}
			}
			return fmt.Errorf("failed to update user profile: %w", err)
		}

		agentUpdates := map[string]interface{}{
			"rank_code":           req.RankCode,
			"bank_name":           req.BankName,
			"bank_account_number": req.BankAccountNumber,
			"bank_account_holder": req.BankAccountHolder,
			"status":              req.Status,
			"has_completed_umrah": req.HasCompletedUmrah,
		}
		if req.NIK != "" {
			agentUpdates["nik"] = req.NIK
		}

		if err := tx.Model(&domain.Agent{}).
			Where("id = ?", agentID).
			Updates(agentUpdates).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if pgErr.ConstraintName == "agents_nik_key" {
					return ErrDuplicateNIK
				}
			}
			return fmt.Errorf("failed to update agent profile: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	var updated domain.AgentWithUser
	query := `
		SELECT 
			a.id AS agent_id,
			a.user_id,
			u.name,
			u.email,
			u.phone,
			a.referral_code,
			a.rank_code,
			a.has_completed_umrah,
			a.wallet_balance,
			COALESCE(a.nik, '') AS nik,
			COALESCE(a.bank_name, '') AS bank_name,
			COALESCE(a.bank_account_number, '') AS bank_account_number,
			COALESCE(a.bank_account_holder, '') AS bank_account_holder,
			a.status,
			a.upline_id,
			COALESCE(up_u.name, '') AS upline_name,
			a.created_at
		FROM agents a
		JOIN users u ON a.user_id = u.id
		LEFT JOIN agents up_a ON a.upline_id = up_a.id
		LEFT JOIN users up_u ON up_a.user_id = up_u.id
		WHERE a.id = ?
	`
	if err := r.db.WithContext(ctx).Raw(query, agentID).Scan(&updated).Error; err != nil {
		return nil, fmt.Errorf("failed to reload updated agent profile: %w", err)
	}
	return &updated, nil
}
