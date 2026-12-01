package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidTransactionAmount    = errors.New("jumlah pembayaran tidak sesuai dengan harga paket")
	ErrTransactionAlreadyPaid      = errors.New("transaksi sudah berhasil dibayar sebelumnya")
	ErrTransactionNotPending       = errors.New("status transaksi bukan pending")
	ErrDeficitDetected             = errors.New("zero-deficit violation: total alokasi 5 pos tidak sama dengan Rp 1.000.000")
	ErrUnauthorizedBreakdownAccess = errors.New("akses ditolak: Anda tidak memiliki wewenang untuk melihat rincian transaksi ini")
)

type CommissionService interface {
	CreateDPTransaction(ctx context.Context, userID uuid.UUID, req *domain.CreateTransactionRequest) (*domain.TransactionResponse, error)
	ProcessPaymentAndSplit(ctx context.Context, req *domain.PaymentSimulationRequest) (*domain.CommissionBreakdownResponse, error)
	GetBreakdown(ctx context.Context, transactionID uuid.UUID) (*domain.CommissionBreakdownResponse, error)
	GetBreakdownAuthorized(ctx context.Context, transactionID uuid.UUID, callerUserID uuid.UUID, callerRole string, callerAgentID *uuid.UUID) (*domain.CommissionBreakdownResponse, error)
	CalculateBreakdownPreview(ctx context.Context, sponsorAgentID uuid.UUID) (*domain.CommissionBreakdownResponse, error)
	GetAdminDPBonusHistory(ctx context.Context, page, limit int, search string) (*domain.AdminDPBonusHistoryResponse, error)
	GetAdminFinancialLedger(ctx context.Context, generationFilter int) (*domain.AdminFinancialLedgerResponse, error)
	GetAgentBonusHistory(ctx context.Context, userID uuid.UUID, page, limit int) (*domain.AgentBonusHistoryResponse, error)
	SetNotificationService(notifier NotificationService)
}

type commissionService struct {
	cfg       *config.Config
	txRepo    postgres.TransactionRepository
	commRepo  postgres.CommissionRepository
	agentRepo postgres.AgentRepository
	userRepo  postgres.UserRepository
	db        *gorm.DB
	notifier  NotificationService
}

// NewCommissionService instantiates a new CommissionService
func NewCommissionService(
	cfg *config.Config,
	txRepo postgres.TransactionRepository,
	commRepo postgres.CommissionRepository,
	agentRepo postgres.AgentRepository,
	userRepo postgres.UserRepository,
	db *gorm.DB,
) CommissionService {
	return &commissionService{
		cfg:       cfg,
		txRepo:    txRepo,
		commRepo:  commRepo,
		agentRepo: agentRepo,
		userRepo:  userRepo,
		db:        db,
	}
}

func (s *commissionService) SetNotificationService(notifier NotificationService) {
	s.notifier = notifier
}

func generateInvoiceNumber() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(90000))
	randomPart := n.Int64() + 10000
	return fmt.Sprintf("INV-DP-%s-%05d", time.Now().Format("20060102"), randomPart)
}

func generateVirtualAccountNumber(channel string) string {
	prefix := "8808"
	if channel == "BCA_VA" {
		prefix = "7707"
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(9000000000))
	return fmt.Sprintf("%s%010d", prefix, n.Int64()+1000000000)
}

// CreateDPTransaction generates a new pending DP invoice for agency / umrah package
func (s *commissionService) CreateDPTransaction(ctx context.Context, userID uuid.UUID, req *domain.CreateTransactionRequest) (*domain.TransactionResponse, error) {
	pkgCode := req.PackageCode
	if pkgCode == "" {
		pkgCode = "DP-UMROH-1JT"
	}

	pkg, err := s.txRepo.GetPackageByCode(ctx, pkgCode)
	if err != nil {
		return nil, fmt.Errorf("master paket tidak ditemukan: %w", err)
	}

	// Cek apakah user sudah memiliki profil agen (misal status CNPB)
	var agentID *uuid.UUID
	agent, err := s.agentRepo.FindByUserID(ctx, userID)
	if err == nil && agent != nil {
		agentID = &agent.ID
	}

	invoiceNo := generateInvoiceNumber()
	vaNumber := ""
	qrisPayload := ""

	if req.PaymentMethod == domain.PaymentMethodGatewayVA {
		vaNumber = generateVirtualAccountNumber(req.PaymentChannel)
	} else if req.PaymentMethod == domain.PaymentMethodGatewayQRIS {
		qrisPayload = fmt.Sprintf("00020101021226680016ID.CO.ANIDAR.WWW01189360091100%s5204581253033605802ID5914ANIDAR TRAVEL6007JAKARTA62070703A016304", invoiceNo)
	}

	tx := &domain.Transaction{
		ID:             uuid.New(),
		InvoiceNo:      invoiceNo,
		UserID:         userID,
		AgentID:        agentID,
		PackageID:      pkg.ID,
		Amount:         pkg.Price,
		PaymentMethod:  req.PaymentMethod,
		PaymentChannel: req.PaymentChannel,
		PaymentStatus:  domain.PaymentStatusPending,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.txRepo.Create(ctx, nil, tx); err != nil {
		return nil, fmt.Errorf("gagal membuat invoice transaksi: %w", err)
	}

	return &domain.TransactionResponse{
		TransactionID:  tx.ID,
		InvoiceNo:      tx.InvoiceNo,
		PackageCode:    pkg.Code,
		PackageName:    pkg.Name,
		Amount:         tx.Amount,
		PaymentMethod:  tx.PaymentMethod,
		PaymentChannel: tx.PaymentChannel,
		PaymentStatus:  tx.PaymentStatus,
		VANumber:       vaNumber,
		QRISPayload:    qrisPayload,
		ExpiryTime:     time.Now().Add(24 * time.Hour),
		CreatedAt:      tx.CreatedAt,
	}, nil
}

func getBaseCommissionRate(level int) float64 {
	switch level {
	case 1:
		return 250000.00 // G1: Direct Sponsor
	case 2:
		return 100000.00 // G2: Upline Level 2
	case 3:
		return 50000.00  // G3: Upline Level 3
	case 4:
		return 50000.00  // G4: Upline Level 4
	case 5:
		return 50000.00  // G5: Upline Level 5
	default:
		return 0.00
	}
}

// ProcessPaymentAndSplit handles the payment success webhook/simulation, executes the Zero-Deficit 5-Pos split,
// and ensures ACID integrity with PostgreSQL Row-Level Locking (FOR UPDATE) to prevent concurrency double spending.
func (s *commissionService) ProcessPaymentAndSplit(ctx context.Context, req *domain.PaymentSimulationRequest) (*domain.CommissionBreakdownResponse, error) {
	// 1. Begin Database Transaction and Lock Transaction Row (FOR UPDATE)
	// This prevents race conditions, concurrency double spending, and duplicate credit attacks.
	dbTx := s.db.WithContext(ctx).Begin()
	if dbTx.Error != nil {
		return nil, fmt.Errorf("failed to begin database transaction: %w", dbTx.Error)
	}

	var tx domain.Transaction
	var err error

	if req.InvoiceNo != "" {
		err = dbTx.Raw("SELECT * FROM transactions WHERE invoice_no = ? FOR UPDATE", req.InvoiceNo).Scan(&tx).Error
	} else if req.TransactionID != "" {
		txUUID, parseErr := uuid.Parse(req.TransactionID)
		if parseErr != nil {
			dbTx.Rollback()
			return nil, fmt.Errorf("invalid transaction_id uuid: %w", parseErr)
		}
		err = dbTx.Raw("SELECT * FROM transactions WHERE id = ? FOR UPDATE", txUUID).Scan(&tx).Error
	} else {
		dbTx.Rollback()
		return nil, errors.New("invoice_no atau transaction_id wajib disertakan")
	}

	if err != nil || tx.ID == uuid.Nil {
		dbTx.Rollback()
		return nil, fmt.Errorf("transaksi tidak ditemukan: %w", err)
	}

	// 2. Idempotency Check under Row-Level Lock:
	// If already paid, safely rollback this lock transaction and return the existing breakdown
	if tx.PaymentStatus == domain.PaymentStatusPaid {
		dbTx.Rollback()
		return s.GetBreakdown(ctx, tx.ID)
	}

	if tx.PaymentStatus != domain.PaymentStatusPending {
		dbTx.Rollback()
		return nil, fmt.Errorf("transaksi tidak dapat diproses (status: %s)", tx.PaymentStatus)
	}

	paidAmount := req.PaidAmount
	if paidAmount <= 0 {
		paidAmount = tx.Amount
	}
	if paidAmount != tx.Amount {
		dbTx.Rollback()
		return nil, fmt.Errorf("jumlah bayar (Rp %.2f) tidak sesuai dengan tagihan (Rp %.2f)", paidAmount, tx.Amount)
	}

	gatewayRef := req.GatewayReference
	if gatewayRef == "" {
		gatewayRef = fmt.Sprintf("SIM-PAY-%d", time.Now().UnixNano())
	}

	// 3. Ambil data Paket
	pkg, err := s.txRepo.GetPackageByID(ctx, tx.PackageID)
	if err != nil {
		dbTx.Rollback()
		return nil, fmt.Errorf("paket transaksi tidak ditemukan: %w", err)
	}

	// 4. Telusuri Upline Hierarchy (Maksimal 5 Generasi)
	// Cari agent pembeli jika belum tercatat di transaksi
	buyerAgentID := tx.AgentID
	if buyerAgentID == nil {
		agent, err := s.agentRepo.FindByUserID(ctx, tx.UserID)
		if err == nil && agent != nil {
			buyerAgentID = &agent.ID
		}
	}

	var uplineChain []domain.AgentHierarchy
	if buyerAgentID != nil {
		uplineChain, err = s.agentRepo.FindUplineChain5Levels(ctx, *buyerAgentID)
		if err != nil {
			dbTx.Rollback()
			return nil, fmt.Errorf("gagal menelusuri rantai upline: %w", err)
		}
	}

	uplineByLevel := make(map[int]domain.AgentHierarchy)
	for _, up := range uplineChain {
		uplineByLevel[up.Level] = up
	}

	// 5. Kalkulasi Ujroh Generasi Upline (Pos 4 & Pos 5) & Model A Career Upgrade
	upgradeCount := 0
	totalCommissionsDistributed := 0.0
	undistributedUplineBuffer := 0.0
	var commissions []domain.Commission
	var commissionBreakdowns []domain.PosCommissionBreakdown
	agentCredits := make(map[uuid.UUID]float64)

	for level := 1; level <= 5; level++ {
		baseRate := getBaseCommissionRate(level)
		up, exists := uplineByLevel[level]

		if !exists {
			// Upline tidak ada di level ini (rantai terputus).
			// Alokasikan ujroh dasar ke Cadangan Reward Pool (Zero-Deficit Guarantee)
			undistributedUplineBuffer += baseRate
			commissionBreakdowns = append(commissionBreakdowns, domain.PosCommissionBreakdown{
				GenerationLevel: level,
				BaseAmount:      baseRate,
				FinalAmount:     0,
				IsRankUpgraded:  false,
				Status:          "undistributed_to_reward_pool",
			})
			continue
		}

		// Upline ada! Evaluasi kenaikan peringkat (Model A)
		isUpgraded := domain.EvaluateRankUpgrade(level, up.RankCode)
		finalRate := baseRate
		if isUpgraded {
			finalRate += 50000.00
			upgradeCount++
		}

		commType := domain.CommissionTypeGenerationOverride
		if level == 1 {
			commType = domain.CommissionTypeDirectSponsor
		}

		comm := domain.Commission{
			ID:                 uuid.New(),
			TransactionID:      tx.ID,
			BeneficiaryAgentID: up.AgentID,
			GenerationLevel:    level,
			CommissionType:     commType,
			Amount:             finalRate,
			IsRankUpgraded:     isUpgraded,
			Status:             domain.CommissionStatusCredited,
			CreatedAt:          time.Now(),
		}
		commissions = append(commissions, comm)
		totalCommissionsDistributed += finalRate
		agentCredits[up.AgentID] += finalRate

		agentIDCopy := up.AgentID
		commissionBreakdowns = append(commissionBreakdowns, domain.PosCommissionBreakdown{
			GenerationLevel: level,
			AgentID:         &agentIDCopy,
			AgentName:       up.Name,
			ReferralCode:    up.ReferralCode,
			RankCode:        up.RankCode,
			BaseAmount:      baseRate,
			FinalAmount:     finalRate,
			IsRankUpgraded:  isUpgraded,
			Status:          domain.CommissionStatusCredited,
		})
	}

	// 6. Pos 1: Tabungan Umroh Jamaah (Rp 100.000 Tetap)
	savingsDeposit := 100000.00

	// 7. Pos 2: Merchandise Starter Kit (Dinamis: Rp 350.000 - Rp 50.000 * N_upgrade)
	merchandiseBudget := 350000.00 - (float64(upgradeCount) * 50000.00)
	if merchandiseBudget < 0 {
		merchandiseBudget = 0
	}
	merchandiseOrder := &domain.MerchandiseOrder{
		ID:              uuid.New(),
		TransactionID:   tx.ID,
		UserID:          tx.UserID,
		BudgetAllocated: merchandiseBudget,
		PackageItems:    "Starter Kit Keagenan Anidar (Koper Kabin, Bahan Batik Resmi, Syal Eksklusif, ID Card, Buku Panduan)",
		ShippingStatus:  domain.ShippingStatusProcessing,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// 8. Pos 3: Cadangan Reward Pool (Rp 50.000 Tetap + Buffer Sisa Ujroh Tak Terdistribusi)
	baseRewardPool := 50000.00
	var rewardPoolEntries []domain.RewardPoolLedger
	rewardPoolEntries = append(rewardPoolEntries, domain.RewardPoolLedger{
		ID:            uuid.New(),
		TransactionID: tx.ID,
		Amount:        baseRewardPool,
		Description:   "Alokasi Cadangan Reward Pool DP Keagenan (Tetap)",
		CreatedAt:     time.Now(),
	})

	if undistributedUplineBuffer > 0 {
		rewardPoolEntries = append(rewardPoolEntries, domain.RewardPoolLedger{
			ID:            uuid.New(),
			TransactionID: tx.ID,
			Amount:        undistributedUplineBuffer,
			Description:   fmt.Sprintf("Alokasi Sisa Ujroh Generasi Tak Terdistribusi ke Reward Pool (Rp %.2f)", undistributedUplineBuffer),
			CreatedAt:     time.Now(),
		})
	}

	totalRewardPool := baseRewardPool + undistributedUplineBuffer

	// 9. Zero-Deficit Assertion Verification:
	// Total Pengeluaran = Tabungan + Merchandise + RewardPool + Ujroh Terdistribusi
	totalSpent := savingsDeposit + merchandiseBudget + totalRewardPool + totalCommissionsDistributed
	if totalSpent != tx.Amount {
		dbTx.Rollback()
		return nil, fmt.Errorf("%w: total alokasi (Rp %.2f) != nilai transaksi (Rp %.2f)", ErrDeficitDetected, totalSpent, tx.Amount)
	}

	// 10. Eksekusi Pembagian 5 Pos Secara ACID Transaction di PostgreSQL
	paidAt := time.Now()
	payload := &postgres.Split5PosPayload{
		TransactionID:     tx.ID,
		UserID:            tx.UserID,
		SavingsDeposit:    savingsDeposit,
		Merchandise:       merchandiseOrder,
		RewardPoolEntries: rewardPoolEntries,
		Commissions:       commissions,
		AgentCredits:      agentCredits,
		PaidAt:            paidAt,
		GatewayReference:  gatewayRef,
	}

	savingsAcc, err := s.commRepo.AtomicSplit5Pos(ctx, dbTx, payload)
	if err != nil {
		dbTx.Rollback()
		return nil, fmt.Errorf("gagal mengeksekusi atomic split 5 pos: %w", err)
	}

	if err := dbTx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit split transaction: %w", err)
	}

	if s.notifier != nil {
		// 1. Send Transactional Email e-Kwitansi & Akad Wakalah bil Ujrah to buyer
		if buyer, uErr := s.userRepo.FindByID(ctx, tx.UserID); uErr == nil && buyer != nil {
			s.notifier.Enqueue(domain.NotificationJob{
				Channel:       domain.NotificationChannelEmail,
				Recipient:     buyer.Email,
				RecipientName: buyer.Name,
				EventType:     domain.EventPaymentSettled,
				Metadata: map[string]interface{}{
					"transaction_id":  tx.ID.String(),
					"invoice_no":      tx.InvoiceNo,
					"amount":          tx.Amount,
					"savings_account": savingsAcc.AccountNumber,
					"akad":            "Wakalah bil Ujrah",
				},
			})
		}

		// 2. Send Real-time Ujroh Alert via WhatsApp to each credited upline G1-G5
		for _, cb := range commissionBreakdowns {
			if cb.AgentID == nil || cb.FinalAmount <= 0 || cb.Status != domain.CommissionStatusCredited {
				continue
			}
			var uplineContact struct {
				Name  string
				Phone string
			}
			if qErr := s.db.WithContext(ctx).
				Table("agents").
				Select("users.name, users.phone").
				Joins("JOIN users ON users.id = agents.user_id").
				Where("agents.id = ?", *cb.AgentID).
				Scan(&uplineContact).Error; qErr == nil && uplineContact.Phone != "" {
				s.notifier.Enqueue(domain.NotificationJob{
					Channel:       domain.NotificationChannelWhatsApp,
					Recipient:     uplineContact.Phone,
					RecipientName: uplineContact.Name,
					EventType:     domain.EventUjrohCredited,
					Metadata: map[string]interface{}{
						"transaction_id":   tx.ID.String(),
						"invoice_no":       tx.InvoiceNo,
						"agent_id":         cb.AgentID.String(),
						"generation_level": cb.GenerationLevel,
						"amount":           cb.FinalAmount,
						"is_rank_upgraded": cb.IsRankUpgraded,
					},
				})
			}
		}
	}

	resp := &domain.CommissionBreakdownResponse{
		TransactionID: tx.ID,
		InvoiceNo:     tx.InvoiceNo,
		PackageCode:   pkg.Code,
		TotalPaid:     tx.Amount,
		TotalSpent:    totalSpent,
		IsZeroDeficit: totalSpent == tx.Amount,
		Pos1Savings: domain.Pos1SavingsBreakdown{
			AccountNumber: savingsAcc.AccountNumber,
			Amount:        savingsDeposit,
			TotalBalance:  savingsAcc.Balance,
		},
		Pos2Merchandise: domain.Pos2MerchandiseBreakdown{
			BudgetAllocated: merchandiseBudget,
			UpgradeCount:    upgradeCount,
			PackageItems:    merchandiseOrder.PackageItems,
			ShippingStatus:  merchandiseOrder.ShippingStatus,
		},
		Pos3RewardPool: domain.Pos3RewardPoolBreakdown{
			BaseAmount:          baseRewardPool,
			UndistributedAmount: undistributedUplineBuffer,
			TotalAmount:         totalRewardPool,
			Description:         "Alokasi Cadangan Reward Pool DP Keagenan",
		},
		Pos45Commissions: commissionBreakdowns,
		TotalCommission:  totalCommissionsDistributed,
		UpgradeCount:     upgradeCount,
		PaidAt:           &paidAt,
	}
	_ = s.evaluateCareerRankPromotions(ctx, tx.UserID)
	return resp, nil
}

// evaluateCareerRankPromotions promotes the paying CNPB -> PB and checks upline quotas per Business Plan:
// PB -> KD (>= 10 PB+), KD -> M (>= 10 KD+), M -> ME (>= 6 M+), ME -> GM (>= 2 ME+).
func (s *commissionService) evaluateCareerRankPromotions(ctx context.Context, payerUserID uuid.UUID) error {
	payerAgent, err := s.agentRepo.FindByUserID(ctx, payerUserID)
	if err != nil || payerAgent == nil {
		return nil
	}

	if payerAgent.RankCode == domain.RankCNPB {
		_ = s.db.WithContext(ctx).
			Model(&domain.Agent{}).
			Where("id = ? AND rank_code = ?", payerAgent.ID, domain.RankCNPB).
			Update("rank_code", domain.RankPB).Error
	}

	allAgents, err := s.agentRepo.FindAll(ctx)
	if err != nil || len(allAgents) == 0 {
		return err
	}

	rankByID := make(map[uuid.UUID]string, len(allAgents))
	uplineByID := make(map[uuid.UUID]*uuid.UUID, len(allAgents))
	childrenByID := make(map[uuid.UUID][]uuid.UUID, len(allAgents))
	for _, a := range allAgents {
		rankByID[a.AgentID] = a.RankCode
		uplineByID[a.AgentID] = a.UplineID
		if a.UplineID != nil {
			childrenByID[*a.UplineID] = append(childrenByID[*a.UplineID], a.AgentID)
		}
	}

	rankTier := func(code string) int {
		switch code {
		case domain.RankPB:
			return 1
		case domain.RankKD:
			return 2
		case domain.RankM:
			return 3
		case domain.RankME:
			return 4
		case domain.RankGM:
			return 5
		default:
			return 0
		}
	}

	countDescendantsAtLeast := func(rootID uuid.UUID, minTier int) int {
		visited := map[uuid.UUID]bool{rootID: true}
		queue := append([]uuid.UUID(nil), childrenByID[rootID]...)
		count := 0
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			if visited[curr] {
				continue
			}
			visited[curr] = true
			if rankTier(rankByID[curr]) >= minTier {
				count++
			}
			queue = append(queue, childrenByID[curr]...)
		}
		return count
	}

	curr := payerAgent.UplineID
	visitedUp := make(map[uuid.UUID]bool)
	for curr != nil && !visitedUp[*curr] {
		visitedUp[*curr] = true
		uid := *curr
		currentRank := rankByID[uid]
		nextRank := currentRank

		for {
			promoted := false
			switch nextRank {
			case domain.RankPB:
				if countDescendantsAtLeast(uid, 1) >= 10 {
					nextRank = domain.RankKD
					promoted = true
				}
			case domain.RankKD:
				if countDescendantsAtLeast(uid, 2) >= 10 {
					nextRank = domain.RankM
					promoted = true
				}
			case domain.RankM:
				if countDescendantsAtLeast(uid, 3) >= 6 {
					nextRank = domain.RankME
					promoted = true
				}
			case domain.RankME:
				if countDescendantsAtLeast(uid, 4) >= 2 {
					nextRank = domain.RankGM
					promoted = true
				}
			}
			if !promoted {
				break
			}
		}

		if nextRank != currentRank {
			rankByID[uid] = nextRank
			_ = s.db.WithContext(ctx).
				Model(&domain.Agent{}).
				Where("id = ?", uid).
				Update("rank_code", nextRank).Error
		}
		curr = uplineByID[uid]
	}

	return nil
}

// GetBreakdown retrieves historical 5-pos breakdown for an existing transaction
func (s *commissionService) GetBreakdown(ctx context.Context, transactionID uuid.UUID) (*domain.CommissionBreakdownResponse, error) {
	tx, err := s.txRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("transaksi tidak ditemukan: %w", err)
	}

	pkg, err := s.txRepo.GetPackageByID(ctx, tx.PackageID)
	if err != nil {
		return nil, fmt.Errorf("paket tidak ditemukan: %w", err)
	}

	// Pos 1
	savingsAcc, err := s.commRepo.GetSavingsAccountByUserID(ctx, tx.UserID)
	var pos1 domain.Pos1SavingsBreakdown
	if err == nil && savingsAcc != nil {
		pos1 = domain.Pos1SavingsBreakdown{
			AccountNumber: savingsAcc.AccountNumber,
			Amount:        100000.00,
			TotalBalance:  savingsAcc.Balance,
		}
	}

	// Pos 2
	merch, err := s.commRepo.GetMerchandiseOrderByTransactionID(ctx, tx.ID)
	var pos2 domain.Pos2MerchandiseBreakdown
	if err == nil && merch != nil {
		upgradeCount := int((350000.00 - merch.BudgetAllocated) / 50000.00)
		if upgradeCount < 0 {
			upgradeCount = 0
		}
		pos2 = domain.Pos2MerchandiseBreakdown{
			BudgetAllocated: merch.BudgetAllocated,
			UpgradeCount:    upgradeCount,
			PackageItems:    merch.PackageItems,
			ShippingStatus:  merch.ShippingStatus,
		}
	}

	// Pos 3
	rpEntries, err := s.commRepo.GetRewardPoolByTransactionID(ctx, tx.ID)
	var pos3 domain.Pos3RewardPoolBreakdown
	pos3.BaseAmount = 50000.00
	totalRp := 0.0
	for _, entry := range rpEntries {
		totalRp += entry.Amount
	}
	pos3.TotalAmount = totalRp
	if totalRp > 50000.00 {
		pos3.UndistributedAmount = totalRp - 50000.00
	}

	// Pos 4 & 5
	comms, err := s.commRepo.GetCommissionsByTransactionID(ctx, tx.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat komisi transaksi: %w", err)
	}

	totalComm := 0.0
	upgradeCount := 0
	commMap := make(map[int]domain.Commission)
	for _, c := range comms {
		commMap[c.GenerationLevel] = c
		totalComm += c.Amount
		if c.IsRankUpgraded {
			upgradeCount++
		}
	}

	var breakdowns []domain.PosCommissionBreakdown
	for level := 1; level <= 5; level++ {
		base := getBaseCommissionRate(level)
		if c, exists := commMap[level]; exists {
			var agentName, refCode, rankCode string
			var agentIDCopy *uuid.UUID
			if c.BeneficiaryAgent != nil {
				agentIDCopy = &c.BeneficiaryAgent.ID
				refCode = c.BeneficiaryAgent.ReferralCode
				rankCode = c.BeneficiaryAgent.RankCode
				if c.BeneficiaryAgent.User != nil {
					agentName = c.BeneficiaryAgent.User.Name
				}
			}
			breakdowns = append(breakdowns, domain.PosCommissionBreakdown{
				GenerationLevel: level,
				AgentID:         agentIDCopy,
				AgentName:       agentName,
				ReferralCode:    refCode,
				RankCode:        rankCode,
				BaseAmount:      base,
				FinalAmount:     c.Amount,
				IsRankUpgraded:  c.IsRankUpgraded,
				Status:          c.Status,
			})
		} else {
			breakdowns = append(breakdowns, domain.PosCommissionBreakdown{
				GenerationLevel: level,
				BaseAmount:      base,
				FinalAmount:     0,
				IsRankUpgraded:  false,
				Status:          "undistributed_to_reward_pool",
			})
		}
	}

	totalSpent := pos1.Amount + pos2.BudgetAllocated + pos3.TotalAmount + totalComm

	return &domain.CommissionBreakdownResponse{
		TransactionID:    tx.ID,
		InvoiceNo:        tx.InvoiceNo,
		PackageCode:      pkg.Code,
		TotalPaid:        tx.Amount,
		TotalSpent:       totalSpent,
		IsZeroDeficit:    totalSpent == tx.Amount,
		Pos1Savings:      pos1,
		Pos2Merchandise:  pos2,
		Pos3RewardPool:   pos3,
		Pos45Commissions: breakdowns,
		TotalCommission:  totalComm,
		UpgradeCount:     upgradeCount,
		PaidAt:           tx.PaidAt,
	}, nil
}

// CalculateBreakdownPreview calculates 5-pos distribution without committing to database (dry-run simulation)
func (s *commissionService) CalculateBreakdownPreview(ctx context.Context, sponsorAgentID uuid.UUID) (*domain.CommissionBreakdownResponse, error) {
	uplineChain, err := s.agentRepo.FindUplineChain5Levels(ctx, sponsorAgentID)
	if err != nil {
		return nil, fmt.Errorf("gagal menelusuri upline sponsor: %w", err)
	}

	uplineByLevel := make(map[int]domain.AgentHierarchy)
	for _, up := range uplineChain {
		uplineByLevel[up.Level] = up
	}

	upgradeCount := 0
	totalCommissionsDistributed := 0.0
	undistributedUplineBuffer := 0.0
	var commissionBreakdowns []domain.PosCommissionBreakdown

	for level := 1; level <= 5; level++ {
		baseRate := getBaseCommissionRate(level)
		up, exists := uplineByLevel[level]

		if !exists {
			undistributedUplineBuffer += baseRate
			commissionBreakdowns = append(commissionBreakdowns, domain.PosCommissionBreakdown{
				GenerationLevel: level,
				BaseAmount:      baseRate,
				FinalAmount:     0,
				IsRankUpgraded:  false,
				Status:          "undistributed_to_reward_pool",
			})
			continue
		}

		isUpgraded := domain.EvaluateRankUpgrade(level, up.RankCode)
		finalRate := baseRate
		if isUpgraded {
			finalRate += 50000.00
			upgradeCount++
		}

		totalCommissionsDistributed += finalRate
		agentIDCopy := up.AgentID
		commissionBreakdowns = append(commissionBreakdowns, domain.PosCommissionBreakdown{
			GenerationLevel: level,
			AgentID:         &agentIDCopy,
			AgentName:       up.Name,
			ReferralCode:    up.ReferralCode,
			RankCode:        up.RankCode,
			BaseAmount:      baseRate,
			FinalAmount:     finalRate,
			IsRankUpgraded:  isUpgraded,
			Status:          domain.CommissionStatusCredited,
		})
	}

	savingsDeposit := 100000.00
	merchandiseBudget := 350000.00 - (float64(upgradeCount) * 50000.00)
	baseRewardPool := 50000.00
	totalRewardPool := baseRewardPool + undistributedUplineBuffer
	totalSpent := savingsDeposit + merchandiseBudget + totalRewardPool + totalCommissionsDistributed

	return &domain.CommissionBreakdownResponse{
		PackageCode:   "DP-UMROH-1JT",
		TotalPaid:     1000000.00,
		TotalSpent:    totalSpent,
		IsZeroDeficit: totalSpent == 1000000.00,
		Pos1Savings: domain.Pos1SavingsBreakdown{
			Amount: savingsDeposit,
		},
		Pos2Merchandise: domain.Pos2MerchandiseBreakdown{
			BudgetAllocated: merchandiseBudget,
			UpgradeCount:    upgradeCount,
			PackageItems:    "Starter Kit Keagenan Anidar (Koper Kabin, Bahan Batik Resmi, Syal Eksklusif, ID Card, Buku Panduan)",
			ShippingStatus:  domain.ShippingStatusProcessing,
		},
		Pos3RewardPool: domain.Pos3RewardPoolBreakdown{
			BaseAmount:          baseRewardPool,
			UndistributedAmount: undistributedUplineBuffer,
			TotalAmount:         totalRewardPool,
		},
		Pos45Commissions: commissionBreakdowns,
		TotalCommission:  totalCommissionsDistributed,
		UpgradeCount:     upgradeCount,
	}, nil
}

// GetBreakdownAuthorized verifies caller permissions before returning 5-pos breakdown (Prevents IDOR)
func (s *commissionService) GetBreakdownAuthorized(ctx context.Context, transactionID uuid.UUID, callerUserID uuid.UUID, callerRole string, callerAgentID *uuid.UUID) (*domain.CommissionBreakdownResponse, error) {
	tx, err := s.txRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("transaksi tidak ditemukan: %w", err)
	}

	// Super Admin always has full visibility
	if callerRole == domain.RoleSuperAdmin {
		return s.GetBreakdown(ctx, transactionID)
	}

	// Buyer can always view their own transaction breakdown
	if tx.UserID == callerUserID {
		return s.GetBreakdown(ctx, transactionID)
	}

	// Beneficiary agent who received commission on this transaction can view
	if callerAgentID != nil {
		comms, err := s.commRepo.GetCommissionsByTransactionID(ctx, tx.ID)
		if err == nil {
			for _, c := range comms {
				if c.BeneficiaryAgentID == *callerAgentID {
					return s.GetBreakdown(ctx, transactionID)
				}
			}
		}
	}

	// IDOR Violation: Caller is not super_admin, not the buyer, and not an upline beneficiary agent
	return nil, ErrUnauthorizedBreakdownAccess
}

func normalizePagination(page, limit int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	return page, limit, offset
}

// GetAdminDPBonusHistory retrieves paginated paid DP transactions with 5-Pos distribution & G1-G5 beneficiaries
func (s *commissionService) GetAdminDPBonusHistory(ctx context.Context, page, limit int, search string) (*domain.AdminDPBonusHistoryResponse, error) {
	_, limit, offset := normalizePagination(page, limit)
	items, total, summary, err := s.commRepo.GetAdminDPBonusHistory(ctx, limit, offset, search)
	if err != nil {
		return nil, err
	}
	return &domain.AdminDPBonusHistoryResponse{
		Items:   items,
		Total:   total,
		Summary: summary,
	}, nil
}

// GetAgentBonusHistory retrieves paginated commission history for the authenticated agent (Blind Tree Policy compliant)
func (s *commissionService) GetAgentBonusHistory(ctx context.Context, userID uuid.UUID, page, limit int) (*domain.AgentBonusHistoryResponse, error) {
	_, limit, offset := normalizePagination(page, limit)
	agent, err := s.agentRepo.FindByUserID(ctx, userID)
	if err != nil || agent == nil {
		return &domain.AgentBonusHistoryResponse{
			Items: []domain.AgentBonusHistoryItem{},
			Total: 0,
		}, nil
	}

	items, total, err := s.commRepo.GetAgentBonusHistory(ctx, agent.ID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &domain.AgentBonusHistoryResponse{
		Items: items,
		Total: total,
	}, nil
}

// GetAdminFinancialLedger aggregates bookkeeping totals (Ujroh withdrawn vs remaining, Reward/Pos 1-3, and G1-G5 breakdown)
func (s *commissionService) GetAdminFinancialLedger(ctx context.Context, generationFilter int) (*domain.AdminFinancialLedgerResponse, error) {
	_, _, summary, err := s.commRepo.GetAdminDPBonusHistory(ctx, 1, 0, "")
	if err != nil {
		return nil, fmt.Errorf("gagal memuat ringkasan 5 pos: %w", err)
	}

	var totalUjrohWithdrawn float64
	_ = s.db.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE status IN ('success', 'completed', 'approved')").
		Scan(&totalUjrohWithdrawn).Error

	var totalUjrohPendingWD float64
	_ = s.db.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE status IN ('pending', 'processing')").
		Scan(&totalUjrohPendingWD).Error

	var totalUjrohRemaining float64
	_ = s.db.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(wallet_balance), 0) FROM agents").
		Scan(&totalUjrohRemaining).Error

	var pos1SavingsRemaining float64
	_ = s.db.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(balance), 0) FROM savings_accounts").
		Scan(&pos1SavingsRemaining).Error

	// Aggregate G1..G5 summary from commissions
	type genAggRow struct {
		GenerationLevel int     `gorm:"column:generation_level"`
		TotalRecords    int64   `gorm:"column:total_records"`
		TotalAmount     float64 `gorm:"column:total_amount"`
	}
	var genAgg []genAggRow
	_ = s.db.WithContext(ctx).
		Raw("SELECT generation_level, COUNT(*) AS total_records, COALESCE(SUM(amount), 0) AS total_amount FROM commissions WHERE generation_level BETWEEN 1 AND 5 GROUP BY generation_level ORDER BY generation_level ASC").
		Scan(&genAgg).Error

	genLabels := map[int]string{
		1: "Generasi 1 (Ujroh Sponsor Langsung)",
		2: "Generasi 2 (Royalti Upline G2)",
		3: "Generasi 3 (Royalti Upline G3)",
		4: "Generasi 4 (Royalti Upline G4)",
		5: "Generasi 5 (Royalti Upline G5)",
	}
	aggByLevel := make(map[int]genAggRow, 5)
	for _, r := range genAgg {
		aggByLevel[r.GenerationLevel] = r
	}
	generations := make([]domain.GenerationSummaryItem, 0, 5)
	for lvl := 1; lvl <= 5; lvl++ {
		agg := aggByLevel[lvl]
		generations = append(generations, domain.GenerationSummaryItem{
			GenerationLevel: lvl,
			Label:           genLabels[lvl],
			TotalRecords:    agg.TotalRecords,
			TotalAmount:     agg.TotalAmount,
		})
	}

	// Detailed rows (filtered by generation 1..5 if specified)
	rowsQuery := `
		SELECT
			CAST(c.id AS TEXT) AS commission_id,
			COALESCE(t.invoice_no, '-') AS invoice_no,
			c.generation_level,
			c.commission_type,
			c.amount,
			c.status,
			COALESCE(bu.name, '-') AS beneficiary_name,
			COALESCE(ba.referral_code, '-') AS beneficiary_code,
			COALESCE(ba.rank_code, '-') AS beneficiary_rank,
			COALESCE(pu.name, '-') AS payer_name,
			COALESCE(t.payment_method, '') AS payment_method,
			c.created_at
		FROM commissions c
		LEFT JOIN transactions t ON c.transaction_id = t.id
		LEFT JOIN users pu ON t.user_id = pu.id
		LEFT JOIN agents ba ON c.beneficiary_agent_id = ba.id
		LEFT JOIN users bu ON ba.user_id = bu.id
	`
	var queryArgs []interface{}
	if generationFilter >= 1 && generationFilter <= 5 {
		rowsQuery += " WHERE c.generation_level = ?"
		queryArgs = append(queryArgs, generationFilter)
	}
	rowsQuery += " ORDER BY c.created_at DESC LIMIT 200"

	var rows []domain.GenerationCommissionRow
	if err := s.db.WithContext(ctx).Raw(rowsQuery, queryArgs...).Scan(&rows).Error; err != nil {
		rows = []domain.GenerationCommissionRow{}
	}
	if rows == nil {
		rows = []domain.GenerationCommissionRow{}
	}
	for i := range rows {
		switch rows[i].PaymentMethod {
		case "MIDTRANS_SNAP":
			rows[i].PaymentSourceLabel = "Midtrans Sandbox"
		case domain.PaymentMethodManualATM, "MANUAL_TRANSFER":
			rows[i].PaymentSourceLabel = "Manual Transfer"
		default:
			rows[i].PaymentSourceLabel = "Otomatis (VA/QRIS)"
		}
	}

	pos3Withdrawn := 0.0
	pos3Remaining := summary.TotalPos3RewardPool - pos3Withdrawn
	if pos3Remaining < 0 {
		pos3Remaining = 0
	}

	return &domain.AdminFinancialLedgerResponse{
		TotalPaidDPCount:     summary.TotalPaidDPCount,
		TotalDPGross:         summary.TotalDPAmount,
		TotalUjrohAllocated:  summary.TotalPos45Commissions,
		TotalUjrohWithdrawn:  totalUjrohWithdrawn,
		TotalUjrohPendingWD:  totalUjrohPendingWD,
		TotalUjrohRemaining:  totalUjrohRemaining,
		TotalPos1Savings:     summary.TotalPos1Savings,
		Pos1SavingsRemaining: pos1SavingsRemaining,
		TotalPos2Merchandise: summary.TotalPos2Merchandise,
		TotalPos3RewardPool:  summary.TotalPos3RewardPool,
		Pos3RewardWithdrawn:  pos3Withdrawn,
		Pos3RewardRemaining:  pos3Remaining,
		Generations:          generations,
		GenerationRows:       rows,
	}, nil
}
