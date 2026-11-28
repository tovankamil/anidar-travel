package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUmrahNotCompleted           = errors.New("saldo ujroh terkunci untuk penarikan tunai: mitra wajib menyelesaikan ibadah Umroh (has_completed_umrah = true), namun saldo dapat digunakan untuk memotong pelunasan/tabungan paket umroh")
	ErrAgentInactive               = errors.New("akun mitra tidak dalam status aktif")
	ErrInsufficientBalance         = errors.New("saldo dompet ujroh tidak mencukupi")
	ErrBelowMinimumWithdrawal      = errors.New("nominal penarikan di bawah batas minimum Rp 50.000")
	ErrBelowMinimumSavingsConvert  = errors.New("nominal konversi tabungan umroh minimal Rp 10.000")
	ErrInvalidNetAmount            = errors.New("nominal bersih setelah biaya transfer harus lebih besar dari Rp 0")
	ErrMissingBankDetails          = errors.New("data rekening bank tujuan belum lengkap")
	ErrWithdrawalNotFound          = errors.New("data penarikan tidak ditemukan")
	ErrInvalidDisbursementSignature = errors.New("signature webhook disbursement tidak valid")
)

type DisbursementService interface {
	RequestDisbursement(ctx context.Context, agentUserID uuid.UUID, req *domain.CreateWithdrawalRequest) (*domain.WithdrawalResponse, error)
	ConvertWalletToUmrahSavings(ctx context.Context, agentUserID uuid.UUID, amount float64) (*domain.ConvertToUmrahSavingsResponse, error)
	HandleDisbursementCallback(ctx context.Context, payload *domain.DisbursementWebhookPayload, rawBody []byte, signature string) (*domain.WithdrawalResponse, error)
	GetWithdrawalHistory(ctx context.Context, agentUserID uuid.UUID, limit, offset int) ([]domain.WithdrawalResponse, error)
	ListAllWithdrawals(ctx context.Context, status string, limit, offset int) ([]domain.WithdrawalResponse, error)
	AdminUpdateWithdrawalStatus(ctx context.Context, withdrawalNo string, status string) (*domain.WithdrawalResponse, error)
	AdminVerifyUmrahStatus(ctx context.Context, agentID uuid.UUID, adminUserID uuid.UUID, hasCompleted bool) (*domain.Agent, error)
	GenerateWebhookSignature(withdrawalNo, status string) string
	SetNotificationService(notifier NotificationService)
}

type disbursementService struct {
	cfg            *config.Config
	withdrawalRepo postgres.WithdrawalRepository
	agentRepo      postgres.AgentRepository
	commRepo       postgres.CommissionRepository
	db             *gorm.DB
	notifier       NotificationService
}

// NewDisbursementService instantiates a new DisbursementService
func NewDisbursementService(
	cfg *config.Config,
	withdrawalRepo postgres.WithdrawalRepository,
	agentRepo postgres.AgentRepository,
	commRepo postgres.CommissionRepository,
	db *gorm.DB,
) DisbursementService {
	return &disbursementService{
		cfg:            cfg,
		withdrawalRepo: withdrawalRepo,
		agentRepo:      agentRepo,
		commRepo:       commRepo,
		db:             db,
	}
}

func (s *disbursementService) SetNotificationService(notifier NotificationService) {
	s.notifier = notifier
}

func generateWithdrawalNo() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	return fmt.Sprintf("WD-%s-%06d", time.Now().Format("20060102"), n.Int64()+100000)
}

func generateGatewayDisbursementRef(withdrawalNo string) string {
	return fmt.Sprintf("DISB-247-%s", withdrawalNo)
}

func generateNewSavingsAccountNo() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(90000000))
	return fmt.Sprintf("SAV-100%08d", n.Int64()+10000000)
}

func toWithdrawalResponse(w *domain.Withdrawal, balanceAfter *float64) *domain.WithdrawalResponse {
	resp := &domain.WithdrawalResponse{
		ID:                 w.ID,
		WithdrawalNo:       w.WithdrawalNo,
		AgentID:            w.AgentID,
		Amount:             w.Amount,
		DisbursementFee:    w.DisbursementFee,
		NetAmount:          w.NetAmount,
		BankCode:           w.BankCode,
		AccountNumber:      w.AccountNumber,
		AccountName:        w.AccountName,
		GatewayReference:   w.GatewayReference,
		Status:             w.Status,
		WalletBalanceAfter: balanceAfter,
		CompletedAt:        w.CompletedAt,
		CreatedAt:          w.CreatedAt,
	}
	if w.Agent != nil {
		resp.ReferralCode = w.Agent.ReferralCode
		if w.Agent.User.ID != uuid.Nil {
			resp.AgentName = w.Agent.User.Name
		}
	}
	return resp
}

// RequestDisbursement processes a 24/7 automated bank payout with Pessimistic Row-Level Locking (FOR UPDATE)
// and DB-level Golden Ka'bah Badge (has_completed_umrah) validation.
func (s *disbursementService) RequestDisbursement(
	ctx context.Context,
	agentUserID uuid.UUID,
	req *domain.CreateWithdrawalRequest,
) (*domain.WithdrawalResponse, error) {
	if req.Amount < domain.MinWithdrawalAmount {
		return nil, ErrBelowMinimumWithdrawal
	}

	var result *domain.WithdrawalResponse

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Pessimistic Row-Level Lock on agent row (SELECT ... FOR UPDATE)
		var agent domain.Agent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", agentUserID).
			First(&agent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return postgres.ErrAgentNotFound
			}
			return fmt.Errorf("gagal mengunci baris agen: %w", err)
		}

		// 2. DB-Level Gate Validation: Badge Ka'bah Emas (has_completed_umrah)
		if !agent.HasCompletedUmrah {
			return ErrUmrahNotCompleted
		}

		// 3. Validate agent status
		if agent.Status != domain.AgentStatusActive {
			return ErrAgentInactive
		}

		// 4. Validate sufficient balance
		if agent.WalletBalance < req.Amount {
			return ErrInsufficientBalance
		}

		// 5. Resolve bank details (request override or agent profile fallback)
		bankCode := strings.TrimSpace(req.BankCode)
		if bankCode == "" {
			bankCode = strings.TrimSpace(agent.BankName)
		}
		accountNumber := strings.TrimSpace(req.AccountNumber)
		if accountNumber == "" {
			accountNumber = strings.TrimSpace(agent.BankAccountNumber)
		}
		accountName := strings.TrimSpace(req.AccountName)
		if accountName == "" {
			accountName = strings.TrimSpace(agent.BankAccountHolder)
		}
		if bankCode == "" || accountNumber == "" || accountName == "" {
			return ErrMissingBankDetails
		}

		// 6. Compute disbursement fee & net amount
		fee := domain.CalculateDisbursementFee(bankCode)
		netAmount := req.Amount - fee
		if netAmount <= 0 {
			return ErrInvalidNetAmount
		}

		// 7. Deduct wallet_balance atomically inside the locked transaction
		newBalance := agent.WalletBalance - req.Amount
		if err := tx.Model(&domain.Agent{}).
			Where("id = ?", agent.ID).
			Update("wallet_balance", newBalance).Error; err != nil {
			return fmt.Errorf("gagal memotong saldo dompet agen: %w", err)
		}

		// 8. Create Withdrawal record (queued for 24/7 automated gateway payout)
		withdrawalNo := generateWithdrawalNo()
		gatewayRef := generateGatewayDisbursementRef(withdrawalNo)
		withdrawal := &domain.Withdrawal{
			ID:               uuid.New(),
			WithdrawalNo:     withdrawalNo,
			AgentID:          agent.ID,
			Amount:           req.Amount,
			DisbursementFee:  fee,
			NetAmount:        netAmount,
			BankCode:         bankCode,
			AccountNumber:    accountNumber,
			AccountName:      accountName,
			GatewayReference: gatewayRef,
			Status:           domain.WithdrawalStatusProcessing,
		}

		if err := s.withdrawalRepo.Create(ctx, tx, withdrawal); err != nil {
			return err
		}

		result = toWithdrawalResponse(withdrawal, &newBalance)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return result, nil
}

// ConvertWalletToUmrahSavings moves ujroh balance from agent's wallet_balance to their own savings_accounts.balance
// using ACID Pessimistic Row-Level Locking (FOR UPDATE) on both rows. Available to both un-umrah and alumni agents.
func (s *disbursementService) ConvertWalletToUmrahSavings(
	ctx context.Context,
	agentUserID uuid.UUID,
	amount float64,
) (*domain.ConvertToUmrahSavingsResponse, error) {
	if amount < domain.MinConvertSavingsAmount {
		return nil, ErrBelowMinimumSavingsConvert
	}

	var resp *domain.ConvertToUmrahSavingsResponse

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock agent row (FOR UPDATE)
		var agent domain.Agent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", agentUserID).
			First(&agent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return postgres.ErrAgentNotFound
			}
			return fmt.Errorf("gagal mengunci baris agen: %w", err)
		}

		if agent.Status != domain.AgentStatusActive {
			return ErrAgentInactive
		}
		if agent.WalletBalance < amount {
			return ErrInsufficientBalance
		}

		// 2. Deduct wallet balance
		newWalletBalance := agent.WalletBalance - amount
		if err := tx.Model(&domain.Agent{}).
			Where("id = ?", agent.ID).
			Update("wallet_balance", newWalletBalance).Error; err != nil {
			return fmt.Errorf("gagal memperbarui saldo dompet: %w", err)
		}

		// 3. Lock or create savings_accounts row (FOR UPDATE)
		var savings domain.SavingsAccount
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", agentUserID).
			First(&savings).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				savings = domain.SavingsAccount{
					ID:            uuid.New(),
					UserID:        agentUserID,
					AccountNumber: generateNewSavingsAccountNo(),
					Balance:       amount,
					Status:        "active",
				}
				if createErr := tx.Create(&savings).Error; createErr != nil {
					return fmt.Errorf("gagal membuat rekening tabungan umroh: %w", createErr)
				}
			} else {
				return fmt.Errorf("gagal mengunci rekening tabungan umroh: %w", err)
			}
		} else {
			newSavingsBalance := savings.Balance + amount
			if updateErr := tx.Model(&domain.SavingsAccount{}).
				Where("id = ?", savings.ID).
				Update("balance", newSavingsBalance).Error; updateErr != nil {
				return fmt.Errorf("gagal menambah saldo tabungan umroh: %w", updateErr)
			}
			savings.Balance = newSavingsBalance
		}

		resp = &domain.ConvertToUmrahSavingsResponse{
			AgentID:              agent.ID,
			UserID:               agentUserID,
			SavingsAccountNumber: savings.AccountNumber,
			ConvertedAmount:      amount,
			WalletBalanceAfter:   newWalletBalance,
			SavingsBalanceAfter:  savings.Balance,
			ConvertedAt:          time.Now(),
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GenerateWebhookSignature computes HMAC-SHA512 for disbursement webhook verification
func (s *disbursementService) GenerateWebhookSignature(withdrawalNo, status string) string {
	secret := s.cfg.Payment.WebhookSecret
	data := fmt.Sprintf("%s:%s", withdrawalNo, strings.ToLower(strings.TrimSpace(status)))
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *disbursementService) verifyWebhookSignature(payload *domain.DisbursementWebhookPayload, rawBody []byte, headerSig string) bool {
	sig := strings.TrimSpace(headerSig)
	if sig == "" {
		sig = strings.TrimSpace(payload.Signature)
	}
	if sig == "" {
		return false
	}

	expected1 := s.GenerateWebhookSignature(payload.WithdrawalNo, payload.Status)
	if hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expected1))) {
		return true
	}

	if len(rawBody) > 0 {
		mac2 := hmac.New(sha512.New, []byte(s.cfg.Payment.WebhookSecret))
		mac2.Write(rawBody)
		expected2 := hex.EncodeToString(mac2.Sum(nil))
		if hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expected2))) {
			return true
		}
	}

	return false
}

// HandleDisbursementCallback processes payout gateway webhook notifications with HMAC verification
// and idempotent ACID refund on failed/rejected payouts.
func (s *disbursementService) HandleDisbursementCallback(
	ctx context.Context,
	payload *domain.DisbursementWebhookPayload,
	rawBody []byte,
	signature string,
) (*domain.WithdrawalResponse, error) {
	if !s.verifyWebhookSignature(payload, rawBody, signature) {
		return nil, ErrInvalidDisbursementSignature
	}

	newStatus := strings.ToLower(strings.TrimSpace(payload.Status))
	if newStatus != domain.WithdrawalStatusSuccess &&
		newStatus != domain.WithdrawalStatusFailed &&
		newStatus != domain.WithdrawalStatusRejected {
		return nil, fmt.Errorf("status webhook disbursement tidak dikenali: %s", payload.Status)
	}

	return s.processStatusTransition(ctx, payload.WithdrawalNo, newStatus, payload.GatewayReference)
}

// AdminUpdateWithdrawalStatus allows Finance/Super Admin to finalize or reject a processing withdrawal
func (s *disbursementService) AdminUpdateWithdrawalStatus(
	ctx context.Context,
	withdrawalNo string,
	status string,
) (*domain.WithdrawalResponse, error) {
	newStatus := strings.ToLower(strings.TrimSpace(status))
	if newStatus != domain.WithdrawalStatusSuccess && newStatus != domain.WithdrawalStatusRejected {
		return nil, fmt.Errorf("status tidak valid, gunakan 'success' atau 'rejected': %s", status)
	}
	return s.processStatusTransition(ctx, withdrawalNo, newStatus, "ADMIN-MANUAL-"+time.Now().Format("20060102150405"))
}

func (s *disbursementService) processStatusTransition(
	ctx context.Context,
	withdrawalNo string,
	newStatus string,
	gatewayRefInput string,
) (*domain.WithdrawalResponse, error) {
	var result *domain.WithdrawalResponse
	var transitioned bool

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock withdrawal row (FOR UPDATE)
		var withdrawal domain.Withdrawal
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("withdrawal_no = ?", withdrawalNo).
			First(&withdrawal).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrWithdrawalNotFound
			}
			return fmt.Errorf("gagal mengunci data penarikan: %w", err)
		}

		// 2. Idempotency check: only process if previous status was 'processing'
		if withdrawal.Status != domain.WithdrawalStatusProcessing {
			result = toWithdrawalResponse(&withdrawal, nil)
			return nil
		}

		now := time.Now()
		gatewayRef := strings.TrimSpace(gatewayRefInput)
		if gatewayRef == "" {
			gatewayRef = withdrawal.GatewayReference
		}

		var balanceAfter *float64

		// 3. If failed or rejected, atomically refund wallet_balance with FOR UPDATE on agent row
		if newStatus == domain.WithdrawalStatusFailed || newStatus == domain.WithdrawalStatusRejected {
			var agent domain.Agent
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ?", withdrawal.AgentID).
				First(&agent).Error; err != nil {
				return fmt.Errorf("gagal mengunci akun agen untuk refund: %w", err)
			}

			refundedBalance := agent.WalletBalance + withdrawal.Amount
			if err := tx.Model(&domain.Agent{}).
				Where("id = ?", agent.ID).
				Update("wallet_balance", refundedBalance).Error; err != nil {
				return fmt.Errorf("gagal mengembalikan saldo dompet agen: %w", err)
			}
			balanceAfter = &refundedBalance
		}

		// 4. Update withdrawal status
		if err := s.withdrawalRepo.UpdateStatus(ctx, tx, withdrawal.ID, newStatus, gatewayRef, &now); err != nil {
			return err
		}

		withdrawal.Status = newStatus
		withdrawal.GatewayReference = gatewayRef
		withdrawal.CompletedAt = &now
		transitioned = true

		result = toWithdrawalResponse(&withdrawal, balanceAfter)
		return nil
	})

	if err != nil {
		return nil, err
	}

	if transitioned && s.notifier != nil && result != nil {
		var agentContact struct {
			Name  string
			Phone string
		}
		if qErr := s.db.WithContext(ctx).
			Table("agents").
			Select("users.name, users.phone").
			Joins("JOIN users ON users.id = agents.user_id").
			Where("agents.id = ?", result.AgentID).
			Scan(&agentContact).Error; qErr == nil && agentContact.Phone != "" {
			eventType := domain.EventDisbursementSuccess
			if newStatus == domain.WithdrawalStatusFailed || newStatus == domain.WithdrawalStatusRejected {
				eventType = domain.EventDisbursementFailed
			}
			s.notifier.Enqueue(domain.NotificationJob{
				Channel:       domain.NotificationChannelWhatsApp,
				Recipient:     agentContact.Phone,
				RecipientName: agentContact.Name,
				EventType:     eventType,
				Metadata: map[string]interface{}{
					"withdrawal_no":     result.WithdrawalNo,
					"amount":            result.Amount,
					"net_amount":        result.NetAmount,
					"bank_code":         result.BankCode,
					"gateway_reference": result.GatewayReference,
					"status":            result.Status,
				},
			})
		}
	}

	return result, nil
}

// GetWithdrawalHistory returns the authenticated agent's withdrawal history
func (s *disbursementService) GetWithdrawalHistory(
	ctx context.Context,
	agentUserID uuid.UUID,
	limit, offset int,
) ([]domain.WithdrawalResponse, error) {
	agent, err := s.agentRepo.FindByUserID(ctx, agentUserID)
	if err != nil {
		return nil, err
	}

	records, err := s.withdrawalRepo.ListByAgentID(ctx, agent.ID, limit, offset)
	if err != nil {
		return nil, err
	}

	res := make([]domain.WithdrawalResponse, 0, len(records))
	for i := range records {
		res = append(res, *toWithdrawalResponse(&records[i], nil))
	}
	return res, nil
}

// ListAllWithdrawals lists all withdrawals for Finance & Super Admin
func (s *disbursementService) ListAllWithdrawals(
	ctx context.Context,
	status string,
	limit, offset int,
) ([]domain.WithdrawalResponse, error) {
	records, err := s.withdrawalRepo.ListAll(ctx, status, limit, offset)
	if err != nil {
		return nil, err
	}

	res := make([]domain.WithdrawalResponse, 0, len(records))
	for i := range records {
		res = append(res, *toWithdrawalResponse(&records[i], nil))
	}
	return res, nil
}

// AdminVerifyUmrahStatus activates or updates the Golden Ka'bah Badge (has_completed_umrah) in DB
func (s *disbursementService) AdminVerifyUmrahStatus(
	ctx context.Context,
	agentID uuid.UUID,
	adminUserID uuid.UUID,
	hasCompleted bool,
) (*domain.Agent, error) {
	var updated domain.Agent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", agentID).
			First(&updated).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return postgres.ErrAgentNotFound
			}
			return err
		}

		now := time.Now()
		updates := map[string]interface{}{
			"has_completed_umrah": hasCompleted,
			"umrah_verified_by":   adminUserID,
			"umrah_verified_at":   &now,
		}
		if !hasCompleted {
			updates["umrah_verified_by"] = nil
			updates["umrah_verified_at"] = nil
		}

		if err := tx.Model(&domain.Agent{}).Where("id = ?", agentID).Updates(updates).Error; err != nil {
			return fmt.Errorf("gagal memperbarui status verifikasi umroh: %w", err)
		}

		updated.HasCompletedUmrah = hasCompleted
		if hasCompleted {
			updated.UmrahVerifiedBy = &adminUserID
			updated.UmrahVerifiedAt = &now
		} else {
			updated.UmrahVerifiedBy = nil
			updated.UmrahVerifiedAt = nil
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
