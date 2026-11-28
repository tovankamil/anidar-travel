package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"anidar-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrWithdrawalNotFound = errors.New("data penarikan tidak ditemukan")
)

type WithdrawalRepository interface {
	Create(ctx context.Context, tx *gorm.DB, withdrawal *domain.Withdrawal) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Withdrawal, error)
	GetByWithdrawalNo(ctx context.Context, withdrawalNo string) (*domain.Withdrawal, error)
	ListByAgentID(ctx context.Context, agentID uuid.UUID, limit, offset int) ([]domain.Withdrawal, error)
	ListAll(ctx context.Context, status string, limit, offset int) ([]domain.Withdrawal, error)
	UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string, gatewayRef string, completedAt *time.Time) error
	GetDB() *gorm.DB
}

type withdrawalRepository struct {
	db *gorm.DB
}

// NewWithdrawalRepository instantiates a new WithdrawalRepository
func NewWithdrawalRepository(db *gorm.DB) WithdrawalRepository {
	return &withdrawalRepository{db: db}
}

func (r *withdrawalRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *withdrawalRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *withdrawalRepository) Create(ctx context.Context, tx *gorm.DB, withdrawal *domain.Withdrawal) error {
	if withdrawal.ID == uuid.Nil {
		withdrawal.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(withdrawal).Error; err != nil {
		return fmt.Errorf("failed to create withdrawal record: %w", err)
	}
	return nil
}

func (r *withdrawalRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Withdrawal, error) {
	var w domain.Withdrawal
	err := r.db.WithContext(ctx).
		Preload("Agent").
		Where("id = ?", id).
		First(&w).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWithdrawalNotFound
		}
		return nil, fmt.Errorf("failed to get withdrawal by id: %w", err)
	}
	return &w, nil
}

func (r *withdrawalRepository) GetByWithdrawalNo(ctx context.Context, withdrawalNo string) (*domain.Withdrawal, error) {
	var w domain.Withdrawal
	err := r.db.WithContext(ctx).
		Preload("Agent").
		Where("withdrawal_no = ?", withdrawalNo).
		First(&w).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWithdrawalNotFound
		}
		return nil, fmt.Errorf("failed to get withdrawal by withdrawal_no: %w", err)
	}
	return &w, nil
}

func (r *withdrawalRepository) ListByAgentID(ctx context.Context, agentID uuid.UUID, limit, offset int) ([]domain.Withdrawal, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	var list []domain.Withdrawal
	err := r.db.WithContext(ctx).
		Where("agent_id = ?", agentID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("failed to list agent withdrawals: %w", err)
	}
	return list, nil
}

func (r *withdrawalRepository) ListAll(ctx context.Context, status string, limit, offset int) ([]domain.Withdrawal, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	query := r.db.WithContext(ctx).Preload("Agent").Preload("Agent.User")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var list []domain.Withdrawal
	err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("failed to list all withdrawals: %w", err)
	}
	return list, nil
}

func (r *withdrawalRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string, gatewayRef string, completedAt *time.Time) error {
	db := r.getDB(tx).WithContext(ctx)
	updates := map[string]interface{}{
		"status": status,
	}
	if gatewayRef != "" {
		updates["gateway_reference"] = gatewayRef
	}
	if completedAt != nil {
		updates["completed_at"] = completedAt
	}
	if err := db.Model(&domain.Withdrawal{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update withdrawal status: %w", err)
	}
	return nil
}
