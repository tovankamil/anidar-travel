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
	ErrTransactionNotFound = errors.New("transaksi pembayaran tidak ditemukan")
	ErrPackageNotFound     = errors.New("master paket umroh / keagenan tidak ditemukan")
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByInvoice(ctx context.Context, invoiceNo string) (*domain.Transaction, error)
	UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string, paidAt *time.Time, gatewayRef string) error
	UpdatePaymentChannel(ctx context.Context, tx *gorm.DB, id uuid.UUID, paymentMethod string, paymentChannel string, gatewayRef string) error
	GetPackageByCode(ctx context.Context, code string) (*domain.Package, error)
	GetPackageByID(ctx context.Context, id uuid.UUID) (*domain.Package, error)
	CreateManualConfirmation(ctx context.Context, tx *gorm.DB, conf *domain.ManualPaymentConfirmation) error
	GetManualConfirmationByID(ctx context.Context, id uuid.UUID) (*domain.ManualPaymentConfirmation, error)
	GetManualConfirmationByTransactionID(ctx context.Context, txID uuid.UUID) (*domain.ManualPaymentConfirmation, error)
	GetPendingManualConfirmations(ctx context.Context) ([]domain.ManualPaymentConfirmation, error)
	UpdateManualConfirmation(ctx context.Context, tx *gorm.DB, conf *domain.ManualPaymentConfirmation) error
}

type transactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository instantiates a new TransactionRepository
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *transactionRepository) Create(ctx context.Context, tx *gorm.DB, transaction *domain.Transaction) error {
	if transaction.ID == uuid.Nil {
		transaction.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(transaction).Error; err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}

func (r *transactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Agent").
		Preload("Package").
		Where("id = ?", id).
		First(&tx).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTransactionNotFound
		}
		return nil, fmt.Errorf("failed to find transaction by id: %w", err)
	}
	return &tx, nil
}

func (r *transactionRepository) GetByInvoice(ctx context.Context, invoiceNo string) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Agent").
		Preload("Package").
		Where("invoice_no = ?", invoiceNo).
		First(&tx).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTransactionNotFound
		}
		return nil, fmt.Errorf("failed to find transaction by invoice: %w", err)
	}
	return &tx, nil
}

func (r *transactionRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string, paidAt *time.Time, gatewayRef string) error {
	db := r.getDB(tx).WithContext(ctx)
	updates := map[string]interface{}{
		"payment_status": status,
		"updated_at":     time.Now(),
	}
	if paidAt != nil {
		updates["paid_at"] = *paidAt
	}
	if gatewayRef != "" {
		updates["gateway_reference"] = gatewayRef
	}

	res := db.Model(&domain.Transaction{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("failed to update transaction status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrTransactionNotFound
	}
	return nil
}

func (r *transactionRepository) GetPackageByCode(ctx context.Context, code string) (*domain.Package, error) {
	var pkg domain.Package
	err := r.db.WithContext(ctx).
		Where("code = ? AND is_active = ?", code, true).
		First(&pkg).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, fmt.Errorf("failed to get package by code: %w", err)
	}
	return &pkg, nil
}

func (r *transactionRepository) GetPackageByID(ctx context.Context, id uuid.UUID) (*domain.Package, error) {
	var pkg domain.Package
	err := r.db.WithContext(ctx).
		Where("id = ? AND is_active = ?", id, true).
		First(&pkg).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, fmt.Errorf("failed to get package by id: %w", err)
	}
	return &pkg, nil
}

func (r *transactionRepository) UpdatePaymentChannel(ctx context.Context, tx *gorm.DB, id uuid.UUID, paymentMethod string, paymentChannel string, gatewayRef string) error {
	db := r.getDB(tx).WithContext(ctx)
	updates := map[string]interface{}{
		"payment_method":  paymentMethod,
		"payment_channel": paymentChannel,
		"updated_at":      time.Now(),
	}
	if gatewayRef != "" {
		updates["gateway_reference"] = gatewayRef
	}
	res := db.Model(&domain.Transaction{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("failed to update transaction payment channel: %w", res.Error)
	}
	return nil
}

func (r *transactionRepository) CreateManualConfirmation(ctx context.Context, tx *gorm.DB, conf *domain.ManualPaymentConfirmation) error {
	if conf.ID == uuid.Nil {
		conf.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(conf).Error; err != nil {
		return fmt.Errorf("failed to create manual confirmation: %w", err)
	}
	return nil
}

func (r *transactionRepository) GetManualConfirmationByID(ctx context.Context, id uuid.UUID) (*domain.ManualPaymentConfirmation, error) {
	var conf domain.ManualPaymentConfirmation
	err := r.db.WithContext(ctx).
		Preload("Transaction").
		Preload("Transaction.User").
		Where("id = ?", id).
		First(&conf).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("konfirmasi transfer manual tidak ditemukan")
		}
		return nil, fmt.Errorf("failed to find manual confirmation: %w", err)
	}
	return &conf, nil
}

func (r *transactionRepository) GetManualConfirmationByTransactionID(ctx context.Context, txID uuid.UUID) (*domain.ManualPaymentConfirmation, error) {
	var conf domain.ManualPaymentConfirmation
	err := r.db.WithContext(ctx).
		Where("transaction_id = ?", txID).
		First(&conf).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("konfirmasi manual untuk transaksi ini tidak ditemukan")
		}
		return nil, fmt.Errorf("failed to find manual confirmation by transaction: %w", err)
	}
	return &conf, nil
}

func (r *transactionRepository) GetPendingManualConfirmations(ctx context.Context) ([]domain.ManualPaymentConfirmation, error) {
	var list []domain.ManualPaymentConfirmation
	err := r.db.WithContext(ctx).
		Preload("Transaction").
		Preload("Transaction.User").
		Where("status = ?", domain.ManualStatusPending).
		Order("created_at DESC").
		Find(&list).Error

	if err != nil {
		return nil, fmt.Errorf("failed to list pending manual confirmations: %w", err)
	}
	return list, nil
}

func (r *transactionRepository) UpdateManualConfirmation(ctx context.Context, tx *gorm.DB, conf *domain.ManualPaymentConfirmation) error {
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Save(conf).Error; err != nil {
		return fmt.Errorf("failed to update manual confirmation: %w", err)
	}
	return nil
}
