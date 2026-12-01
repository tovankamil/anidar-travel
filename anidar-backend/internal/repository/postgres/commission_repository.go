package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"anidar-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrSavingsAccountNotFound = errors.New("rekening tabungan umroh tidak ditemukan")
	ErrMerchandiseNotFound    = errors.New("order merchandise tidak ditemukan")
)

type Split5PosPayload struct {
	TransactionID       uuid.UUID
	UserID              uuid.UUID
	SavingsDeposit      float64
	Merchandise         *domain.MerchandiseOrder
	RewardPoolEntries   []domain.RewardPoolLedger
	Commissions         []domain.Commission
	AgentCredits        map[uuid.UUID]float64
	PaidAt              time.Time
	GatewayReference    string
}

type CommissionRepository interface {
	CreateCommissionBatch(ctx context.Context, tx *gorm.DB, comms []domain.Commission) error
	GetCommissionsByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.Commission, error)
	GetSavingsAccountByUserID(ctx context.Context, userID uuid.UUID) (*domain.SavingsAccount, error)
	UpsertSavingsAccount(ctx context.Context, tx *gorm.DB, userID uuid.UUID, depositAmount float64) (*domain.SavingsAccount, error)
	CreateMerchandiseOrder(ctx context.Context, tx *gorm.DB, order *domain.MerchandiseOrder) error
	GetMerchandiseOrderByTransactionID(ctx context.Context, transactionID uuid.UUID) (*domain.MerchandiseOrder, error)
	CreateRewardPoolLedger(ctx context.Context, tx *gorm.DB, entry *domain.RewardPoolLedger) error
	GetRewardPoolByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.RewardPoolLedger, error)
	CreditAgentWalletWithLock(ctx context.Context, tx *gorm.DB, agentID uuid.UUID, amount float64) error
	AtomicSplit5Pos(ctx context.Context, tx *gorm.DB, payload *Split5PosPayload) (*domain.SavingsAccount, error)
	GetAdminDPBonusHistory(ctx context.Context, limit, offset int, search string) ([]domain.DPBonusHistoryItem, int64, domain.AdminDPBonusSummary, error)
	GetAgentBonusHistory(ctx context.Context, agentID uuid.UUID, limit, offset int) ([]domain.AgentBonusHistoryItem, int64, error)
	GetDB() *gorm.DB
}

type commissionRepository struct {
	db *gorm.DB
}

// NewCommissionRepository instantiates a new CommissionRepository
func NewCommissionRepository(db *gorm.DB) CommissionRepository {
	return &commissionRepository{db: db}
}

func (r *commissionRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *commissionRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *commissionRepository) CreateCommissionBatch(ctx context.Context, tx *gorm.DB, comms []domain.Commission) error {
	if len(comms) == 0 {
		return nil
	}
	db := r.getDB(tx).WithContext(ctx)
	for i := range comms {
		if comms[i].ID == uuid.Nil {
			comms[i].ID = uuid.New()
		}
	}
	if err := db.Create(&comms).Error; err != nil {
		return fmt.Errorf("failed to insert commissions batch: %w", err)
	}
	return nil
}

func (r *commissionRepository) GetCommissionsByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.Commission, error) {
	var comms []domain.Commission
	err := r.db.WithContext(ctx).
		Preload("BeneficiaryAgent").
		Preload("BeneficiaryAgent.User").
		Where("transaction_id = ?", transactionID).
		Order("generation_level ASC").
		Find(&comms).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get commissions by transaction id: %w", err)
	}
	return comms, nil
}

func (r *commissionRepository) GetSavingsAccountByUserID(ctx context.Context, userID uuid.UUID) (*domain.SavingsAccount, error) {
	var acc domain.SavingsAccount
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&acc).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSavingsAccountNotFound
		}
		return nil, fmt.Errorf("failed to get savings account: %w", err)
	}
	return &acc, nil
}

func generateSavingsAccountNumber() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(90000000))
	return fmt.Sprintf("SAV-100%08d", n.Int64()+10000000)
}

func (r *commissionRepository) UpsertSavingsAccount(ctx context.Context, tx *gorm.DB, userID uuid.UUID, depositAmount float64) (*domain.SavingsAccount, error) {
	db := r.getDB(tx).WithContext(ctx)

	// Check if savings account exists for user
	var acc domain.SavingsAccount
	err := db.Raw("SELECT * FROM savings_accounts WHERE user_id = ? FOR UPDATE", userID).Scan(&acc).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to query savings account with lock: %w", err)
	}

	if acc.ID == uuid.Nil {
		// Create new savings account
		acc = domain.SavingsAccount{
			ID:            uuid.New(),
			UserID:        userID,
			AccountNumber: generateSavingsAccountNumber(),
			Balance:       depositAmount,
			Status:        "active",
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if err := db.Create(&acc).Error; err != nil {
			return nil, fmt.Errorf("failed to create savings account: %w", err)
		}
	} else {
		// Update existing balance
		newBalance := acc.Balance + depositAmount
		acc.Balance = newBalance
		acc.UpdatedAt = time.Now()
		if err := db.Model(&domain.SavingsAccount{}).Where("id = ?", acc.ID).
			Updates(map[string]interface{}{
				"balance":    newBalance,
				"updated_at": time.Now(),
			}).Error; err != nil {
			return nil, fmt.Errorf("failed to update savings balance: %w", err)
		}
	}

	return &acc, nil
}

func (r *commissionRepository) CreateMerchandiseOrder(ctx context.Context, tx *gorm.DB, order *domain.MerchandiseOrder) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(order).Error; err != nil {
		return fmt.Errorf("failed to create merchandise order: %w", err)
	}
	return nil
}

func (r *commissionRepository) GetMerchandiseOrderByTransactionID(ctx context.Context, transactionID uuid.UUID) (*domain.MerchandiseOrder, error) {
	var order domain.MerchandiseOrder
	err := r.db.WithContext(ctx).
		Where("transaction_id = ?", transactionID).
		First(&order).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMerchandiseNotFound
		}
		return nil, fmt.Errorf("failed to get merchandise order: %w", err)
	}
	return &order, nil
}

func (r *commissionRepository) CreateRewardPoolLedger(ctx context.Context, tx *gorm.DB, entry *domain.RewardPoolLedger) error {
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	db := r.getDB(tx).WithContext(ctx)
	if err := db.Create(entry).Error; err != nil {
		return fmt.Errorf("failed to create reward pool ledger: %w", err)
	}
	return nil
}

func (r *commissionRepository) GetRewardPoolByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.RewardPoolLedger, error) {
	var entries []domain.RewardPoolLedger
	err := r.db.WithContext(ctx).
		Where("transaction_id = ?", transactionID).
		Order("created_at ASC").
		Find(&entries).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get reward pool entries: %w", err)
	}
	return entries, nil
}

// CreditAgentWalletWithLock acquires Row-Level Lock (FOR UPDATE) on agents row to prevent race conditions & double credits
func (r *commissionRepository) CreditAgentWalletWithLock(ctx context.Context, tx *gorm.DB, agentID uuid.UUID, amount float64) error {
	db := r.getDB(tx).WithContext(ctx)

	var currentBalance float64
	err := db.Raw("SELECT wallet_balance FROM agents WHERE id = ? FOR UPDATE", agentID).Scan(&currentBalance).Error
	if err != nil {
		return fmt.Errorf("failed to lock agent wallet for update (agent_id=%s): %w", agentID, err)
	}

	newBalance := currentBalance + amount
	if err := db.Exec("UPDATE agents SET wallet_balance = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", newBalance, agentID).Error; err != nil {
		return fmt.Errorf("failed to credit agent wallet balance: %w", err)
	}

	return nil
}

// AtomicSplit5Pos encapsulates all 5 financial posts in a single ACID PostgreSQL transaction
func (r *commissionRepository) AtomicSplit5Pos(ctx context.Context, tx *gorm.DB, payload *Split5PosPayload) (*domain.SavingsAccount, error) {
	db := r.getDB(tx).WithContext(ctx)

	// 1. Pos 1: Tabungan Umroh Jamaah (Rp 100.000)
	savingsAcc, err := r.UpsertSavingsAccount(ctx, db, payload.UserID, payload.SavingsDeposit)
	if err != nil {
		return nil, fmt.Errorf("pos 1 (tabungan umroh) failed: %w", err)
	}

	// 2. Pos 2: Merchandise Starter Kit (Rp 350.000 - 50.000 * N_up)
	if payload.Merchandise != nil {
		if err := r.CreateMerchandiseOrder(ctx, db, payload.Merchandise); err != nil {
			return nil, fmt.Errorf("pos 2 (merchandise) failed: %w", err)
		}
	}

	// 3. Pos 3: Cadangan Reward Pool (Rp 50.000 + Undistributed Buffer)
	for _, rp := range payload.RewardPoolEntries {
		rpEntry := rp
		if err := r.CreateRewardPoolLedger(ctx, db, &rpEntry); err != nil {
			return nil, fmt.Errorf("pos 3 (reward pool) failed: %w", err)
		}
	}

	// 4. Pos 4 & 5: Ujroh Generasi Upline (G1 s/d G5)
	if len(payload.Commissions) > 0 {
		if err := r.CreateCommissionBatch(ctx, db, payload.Commissions); err != nil {
			return nil, fmt.Errorf("pos 4 & 5 (commissions) failed: %w", err)
		}
	}

	// 5. Credit Wallets of each eligible Agent with Row-Level Locking
	for agentID, creditAmt := range payload.AgentCredits {
		if creditAmt > 0 {
			if err := r.CreditAgentWalletWithLock(ctx, db, agentID, creditAmt); err != nil {
				return nil, fmt.Errorf("failed to credit agent wallet: %w", err)
			}
		}
	}

	// 6. Mark Transaction as Paid
	updates := map[string]interface{}{
		"payment_status": domain.PaymentStatusPaid,
		"paid_at":        payload.PaidAt,
		"updated_at":     time.Now(),
	}
	if payload.GatewayReference != "" {
		updates["gateway_reference"] = payload.GatewayReference
	}
	if err := db.Model(&domain.Transaction{}).Where("id = ?", payload.TransactionID).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to mark transaction as paid: %w", err)
	}

	return savingsAcc, nil
}

func formatAdminPaymentSourceLabel(method, verifierName string) string {
	switch method {
	case domain.PaymentMethodManualATM, "MANUAL_TRANSFER":
		if verifierName != "" {
			return fmt.Sprintf("Manual (Approval Finance: %s)", verifierName)
		}
		return "Manual (Approval Finance)"
	case "MIDTRANS_SNAP":
		return "Midtrans Sandbox (Otomatis)"
	default:
		return "Otomatis Sistem (VA/QRIS)"
	}
}

func formatAgentPaymentSourceLabel(method string) string {
	switch method {
	case domain.PaymentMethodManualATM, "MANUAL_TRANSFER":
		return "Manual Transfer"
	case "MIDTRANS_SNAP":
		return "Midtrans (Otomatis)"
	default:
		return "Otomatis Sistem"
	}
}

// GetAdminDPBonusHistory returns paginated paid DP transactions with 5-pos breakdown and G1-G5 beneficiaries
func (r *commissionRepository) GetAdminDPBonusHistory(ctx context.Context, limit, offset int, search string) ([]domain.DPBonusHistoryItem, int64, domain.AdminDPBonusSummary, error) {
	db := r.db.WithContext(ctx)
	var summary domain.AdminDPBonusSummary

	summarySQL := `
		SELECT
			COUNT(*) AS total_paid_dp_count,
			COALESCE(SUM(t.amount), 0) AS total_dp_amount,
			COALESCE(SUM(100000.00), 0) AS total_pos1_savings,
			COALESCE(SUM(COALESCE(mo.budget_allocated, 0)), 0) AS total_pos2_merchandise,
			COALESCE(SUM(COALESCE(rp.total_rp, 0)), 0) AS total_pos3_reward_pool,
			COALESCE(SUM(COALESCE(cm.total_comm, 0)), 0) AS total_pos45_commissions
		FROM transactions t
		LEFT JOIN merchandise_orders mo ON mo.transaction_id = t.id
		LEFT JOIN (
			SELECT transaction_id, SUM(amount) AS total_rp
			FROM reward_pool_ledger
			GROUP BY transaction_id
		) rp ON rp.transaction_id = t.id
		LEFT JOIN (
			SELECT transaction_id, SUM(amount) AS total_comm
			FROM commissions
			GROUP BY transaction_id
		) cm ON cm.transaction_id = t.id
		WHERE t.payment_status = ?
	`
	if err := db.Raw(summarySQL, domain.PaymentStatusPaid).Scan(&summary).Error; err != nil {
		return nil, 0, summary, fmt.Errorf("failed to aggregate 5-pos summary: %w", err)
	}

	trimmedSearch := strings.TrimSpace(search)
	likePattern := "%" + trimmedSearch + "%"

	var total int64
	countSQL := `
		SELECT COUNT(*)
		FROM transactions t
		JOIN users u ON u.id = t.user_id
		WHERE t.payment_status = ?
	`
	countArgs := []interface{}{domain.PaymentStatusPaid}
	if trimmedSearch != "" {
		countSQL += ` AND (t.invoice_no ILIKE ? OR u.name ILIKE ? OR u.email ILIKE ? OR u.phone ILIKE ?)`
		countArgs = append(countArgs, likePattern, likePattern, likePattern, likePattern)
	}
	if err := db.Raw(countSQL, countArgs...).Scan(&total).Error; err != nil {
		return nil, 0, summary, fmt.Errorf("failed to count paid DP transactions: %w", err)
	}

	if total == 0 {
		return []domain.DPBonusHistoryItem{}, 0, summary, nil
	}

	type rawHistoryRow struct {
		TransactionID    uuid.UUID  `gorm:"column:transaction_id"`
		InvoiceNo        string     `gorm:"column:invoice_no"`
		Amount           float64    `gorm:"column:amount"`
		PaymentMethod    string     `gorm:"column:payment_method"`
		PaymentChannel   string     `gorm:"column:payment_channel"`
		VerifiedByName   string     `gorm:"column:verified_by_name"`
		PaidAt           *time.Time `gorm:"column:paid_at"`
		PayerUserID      uuid.UUID  `gorm:"column:payer_user_id"`
		PayerName        string     `gorm:"column:payer_name"`
		PayerEmail       string     `gorm:"column:payer_email"`
		PayerPhone       string     `gorm:"column:payer_phone"`
		Pos1Savings      float64    `gorm:"column:pos1_savings"`
		Pos2Merchandise  float64    `gorm:"column:pos2_merchandise"`
		Pos3RewardPool   float64    `gorm:"column:pos3_reward_pool"`
		TotalCommissions float64    `gorm:"column:total_commissions"`
	}

	listSQL := `
		SELECT
			t.id AS transaction_id,
			t.invoice_no,
			t.amount,
			t.payment_method,
			COALESCE(t.payment_channel, '') AS payment_channel,
			COALESCE(v.name, '') AS verified_by_name,
			t.paid_at,
			t.user_id AS payer_user_id,
			u.name AS payer_name,
			u.email AS payer_email,
			u.phone AS payer_phone,
			100000.00 AS pos1_savings,
			COALESCE(mo.budget_allocated, 0) AS pos2_merchandise,
			COALESCE(rp.total_rp, 0) AS pos3_reward_pool,
			COALESCE(cm.total_comm, 0) AS total_commissions
		FROM transactions t
		JOIN users u ON u.id = t.user_id
		LEFT JOIN manual_payment_confirmations mpc ON mpc.transaction_id = t.id AND mpc.status = 'approved'
		LEFT JOIN users v ON v.id = mpc.verified_by
		LEFT JOIN merchandise_orders mo ON mo.transaction_id = t.id
		LEFT JOIN (
			SELECT transaction_id, SUM(amount) AS total_rp
			FROM reward_pool_ledger
			GROUP BY transaction_id
		) rp ON rp.transaction_id = t.id
		LEFT JOIN (
			SELECT transaction_id, SUM(amount) AS total_comm
			FROM commissions
			GROUP BY transaction_id
		) cm ON cm.transaction_id = t.id
		WHERE t.payment_status = ?
	`
	listArgs := []interface{}{domain.PaymentStatusPaid}
	if trimmedSearch != "" {
		listSQL += ` AND (t.invoice_no ILIKE ? OR u.name ILIKE ? OR u.email ILIKE ? OR u.phone ILIKE ?)`
		listArgs = append(listArgs, likePattern, likePattern, likePattern, likePattern)
	}
	listSQL += ` ORDER BY COALESCE(t.paid_at, t.created_at) DESC LIMIT ? OFFSET ?`
	listArgs = append(listArgs, limit, offset)

	var rows []rawHistoryRow
	if err := db.Raw(listSQL, listArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, summary, fmt.Errorf("failed to query admin DP bonus history: %w", err)
	}

	txIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		txIDs = append(txIDs, row.TransactionID)
	}

	type rawBeneficiaryRow struct {
		TransactionID           uuid.UUID `gorm:"column:transaction_id"`
		BeneficiaryAgentID      uuid.UUID `gorm:"column:beneficiary_agent_id"`
		BeneficiaryName         string    `gorm:"column:beneficiary_name"`
		BeneficiaryReferralCode string    `gorm:"column:beneficiary_referral_code"`
		GenerationLevel         int       `gorm:"column:generation_level"`
		RankCode                string    `gorm:"column:rank_code"`
		Amount                  float64   `gorm:"column:amount"`
		IsRankUpgraded          bool      `gorm:"column:is_rank_upgraded"`
	}

	commByTx := make(map[uuid.UUID][]domain.DPBonusBeneficiaryItem)
	if len(txIDs) > 0 {
		var commRows []rawBeneficiaryRow
		commSQL := `
			SELECT
				c.transaction_id,
				c.beneficiary_agent_id,
				u.name AS beneficiary_name,
				a.referral_code AS beneficiary_referral_code,
				c.generation_level,
				a.rank_code,
				c.amount,
				c.is_rank_upgraded
			FROM commissions c
			JOIN agents a ON a.id = c.beneficiary_agent_id
			JOIN users u ON u.id = a.user_id
			WHERE c.transaction_id IN ?
			ORDER BY c.generation_level ASC
		`
		if err := db.Raw(commSQL, txIDs).Scan(&commRows).Error; err != nil {
			return nil, 0, summary, fmt.Errorf("failed to query commission beneficiaries: %w", err)
		}
		for _, cr := range commRows {
			commByTx[cr.TransactionID] = append(commByTx[cr.TransactionID], domain.DPBonusBeneficiaryItem{
				BeneficiaryAgentID:      cr.BeneficiaryAgentID,
				BeneficiaryName:         cr.BeneficiaryName,
				BeneficiaryReferralCode: cr.BeneficiaryReferralCode,
				GenerationLevel:         cr.GenerationLevel,
				RankCode:                cr.RankCode,
				Amount:                  cr.Amount,
				IsRankUpgraded:          cr.IsRankUpgraded,
			})
		}
	}

	items := make([]domain.DPBonusHistoryItem, 0, len(rows))
	for _, row := range rows {
		comms := commByTx[row.TransactionID]
		if comms == nil {
			comms = []domain.DPBonusBeneficiaryItem{}
		}
		items = append(items, domain.DPBonusHistoryItem{
			TransactionID:      row.TransactionID,
			InvoiceNo:          row.InvoiceNo,
			Amount:             row.Amount,
			PaymentMethod:      row.PaymentMethod,
			PaymentChannel:     row.PaymentChannel,
			PaymentSourceLabel: formatAdminPaymentSourceLabel(row.PaymentMethod, row.VerifiedByName),
			VerifiedByName:     row.VerifiedByName,
			PaidAt:             row.PaidAt,
			PayerUserID:        row.PayerUserID,
			PayerName:          row.PayerName,
			PayerEmail:         row.PayerEmail,
			PayerPhone:         row.PayerPhone,
			Pos1Savings:        row.Pos1Savings,
			Pos2Merchandise:    row.Pos2Merchandise,
			Pos3RewardPool:     row.Pos3RewardPool,
			TotalCommissions:   row.TotalCommissions,
			Commissions:        comms,
		})
	}

	return items, total, summary, nil
}

// GetAgentBonusHistory returns Blind-Tree-compliant bonus history for a single beneficiary agent
func (r *commissionRepository) GetAgentBonusHistory(ctx context.Context, agentID uuid.UUID, limit, offset int) ([]domain.AgentBonusHistoryItem, int64, error) {
	db := r.db.WithContext(ctx)

	var total int64
	countSQL := `
		SELECT COUNT(*)
		FROM commissions c
		JOIN transactions t ON t.id = c.transaction_id
		WHERE c.beneficiary_agent_id = ? AND t.payment_status = ?
	`
	if err := db.Raw(countSQL, agentID, domain.PaymentStatusPaid).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count agent bonus history: %w", err)
	}

	if total == 0 {
		return []domain.AgentBonusHistoryItem{}, 0, nil
	}

	type rawAgentBonusRow struct {
		CommissionID    uuid.UUID  `gorm:"column:commission_id"`
		TransactionID   uuid.UUID  `gorm:"column:transaction_id"`
		InvoiceNo       string     `gorm:"column:invoice_no"`
		PayerName       string     `gorm:"column:payer_name"`
		PayerPhone      string     `gorm:"column:payer_phone"`
		PaymentMethod   string     `gorm:"column:payment_method"`
		PaymentChannel  string     `gorm:"column:payment_channel"`
		GenerationLevel int        `gorm:"column:generation_level"`
		CommissionType  string     `gorm:"column:commission_type"`
		Amount          float64    `gorm:"column:amount"`
		IsRankUpgraded  bool       `gorm:"column:is_rank_upgraded"`
		Status          string     `gorm:"column:status"`
		CreatedAt       time.Time  `gorm:"column:created_at"`
		PaidAt          *time.Time `gorm:"column:paid_at"`
	}

	querySQL := `
		SELECT
			c.id AS commission_id,
			c.transaction_id,
			t.invoice_no,
			u.name AS payer_name,
			u.phone AS payer_phone,
			t.payment_method,
			COALESCE(t.payment_channel, '') AS payment_channel,
			c.generation_level,
			c.commission_type,
			c.amount,
			c.is_rank_upgraded,
			c.status,
			c.created_at,
			t.paid_at
		FROM commissions c
		JOIN transactions t ON t.id = c.transaction_id
		JOIN users u ON u.id = t.user_id
		WHERE c.beneficiary_agent_id = ? AND t.payment_status = ?
		ORDER BY COALESCE(t.paid_at, c.created_at) DESC
		LIMIT ? OFFSET ?
	`
	var rows []rawAgentBonusRow
	if err := db.Raw(querySQL, agentID, domain.PaymentStatusPaid, limit, offset).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to query agent bonus history: %w", err)
	}

	items := make([]domain.AgentBonusHistoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.AgentBonusHistoryItem{
			CommissionID:       row.CommissionID,
			TransactionID:      row.TransactionID,
			InvoiceNo:          row.InvoiceNo,
			PayerName:          row.PayerName,
			PayerPhone:         row.PayerPhone,
			PaymentMethod:      row.PaymentMethod,
			PaymentChannel:     row.PaymentChannel,
			PaymentSourceLabel: formatAgentPaymentSourceLabel(row.PaymentMethod),
			GenerationLevel:    row.GenerationLevel,
			CommissionType:     row.CommissionType,
			Amount:             row.Amount,
			IsRankUpgraded:     row.IsRankUpgraded,
			Status:             row.Status,
			CreatedAt:          row.CreatedAt,
			PaidAt:             row.PaidAt,
		})
	}

	return items, total, nil
}
