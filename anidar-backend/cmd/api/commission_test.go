package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Helper to seed a 5-level upline chain with configurable ranks
func seed5LevelUplineChain(t *testing.T, db *gorm.DB, ranks [5]string, prefix string) ([]*domain.Agent, *domain.Agent) {
	// Level 5 (Root of this branch) -> Level 4 -> Level 3 -> Level 2 -> Level 1 (Direct Sponsor) -> Buyer
	var agents []*domain.Agent
	var prevAgentID *uuid.UUID

	// Traverse from top (G5) to bottom (G1)
	for i := 4; i >= 0; i-- {
		level := i + 1
		rank := ranks[i]

		userID := uuid.New()
		agentID := uuid.New()
		email := fmt.Sprintf("%s_gen%d_%s@anidartest.com", prefix, level, agentID.String()[:8])
		phone := fmt.Sprintf("0899%s%d", agentID.String()[:6], level)
		refCode := fmt.Sprintf("REF-%s-G%d-%s", prefix, level, agentID.String()[:4])

		user := domain.User{
			ID:           userID,
			Name:         fmt.Sprintf("Agent %s G%d (%s)", prefix, level, rank),
			Email:        email,
			Phone:        phone,
			PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
			Role:         "agent",
			IsActive:     true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("Failed to seed user for G%d: %v", level, err)
		}

		agent := domain.Agent{
			ID:                agentID,
			UserID:            userID,
			UplineID:          prevAgentID,
			ReferralCode:      refCode,
			RankCode:          rank,
			HasCompletedUmrah: true,
			WalletBalance:     0.00,
			NIK:               fmt.Sprintf("3201%s%d", agentID.String()[:10], level),
			BankName:          "Bank Syariah Indonesia",
			BankAccountNumber: "7123456789",
			BankAccountHolder: user.Name,
			Status:            domain.AgentStatusActive,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}
		if err := db.Create(&agent).Error; err != nil {
			t.Fatalf("Failed to seed agent for G%d: %v", level, err)
		}

		agents = append(agents, &agent)
		prevAgentID = &agentID
	}

	// Now agents[4] is G1 (Direct Sponsor). Let's seed Buyer CNPB who points to G1 as upline
	g1Agent := agents[4]
	buyerUserID := uuid.New()
	buyerAgentID := uuid.New()
	buyerEmail := fmt.Sprintf("%s_buyer_%s@anidartest.com", prefix, buyerAgentID.String()[:8])
	buyerPhone := fmt.Sprintf("0898%s", buyerAgentID.String()[:8])
	buyerRefCode := fmt.Sprintf("REF-%s-BUYER-%s", prefix, buyerAgentID.String()[:4])

	buyerUser := domain.User{
		ID:           buyerUserID,
		Name:         fmt.Sprintf("Buyer CNPB %s", prefix),
		Email:        buyerEmail,
		Phone:        buyerPhone,
		PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
		Role:         "agent",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := db.Create(&buyerUser).Error; err != nil {
		t.Fatalf("Failed to seed buyer user: %v", err)
	}

	buyerAgent := domain.Agent{
		ID:                buyerAgentID,
		UserID:            buyerUserID,
		UplineID:          &g1Agent.ID,
		ReferralCode:      buyerRefCode,
		RankCode:          domain.RankCNPB,
		HasCompletedUmrah: false,
		WalletBalance:     0.00,
		NIK:               fmt.Sprintf("3202%s", buyerAgentID.String()[:12]),
		BankName:          "Bank Syariah Indonesia",
		BankAccountNumber: "7987654321",
		BankAccountHolder: buyerUser.Name,
		Status:            domain.AgentStatusActive,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if err := db.Create(&buyerAgent).Error; err != nil {
		t.Fatalf("Failed to seed buyer agent: %v", err)
	}

	return agents, &buyerAgent
}

// Helper to create DP transaction and simulate payment
func executeDPAndSimulate(t *testing.T, router http.Handler, token string, buyerAgent *domain.Agent) domain.CommissionBreakdownResponse {
	// 1. Create DP
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodGatewayVA,
		PaymentChannel: "BSI_VA",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+token)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)

	if dpW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for DP creation, got %d: %s", dpW.Code, dpW.Body.String())
	}

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	dpData := dpResp.Data.(map[string]interface{})
	invoiceNo := dpData["invoice_no"].(string)

	// 2. Simulate Payment
	simPayload := domain.PaymentSimulationRequest{
		InvoiceNo:  invoiceNo,
		PaidAmount: 1000000.00,
	}
	simBody, _ := json.Marshal(simPayload)
	simReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/simulate-payment", bytes.NewBuffer(simBody))
	simReq.Header.Set("Content-Type", "application/json")
	simReq.Header.Set("Authorization", "Bearer "+token)
	simW := httptest.NewRecorder()
	router.ServeHTTP(simW, simReq)

	if simW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for simulate payment, got %d: %s", simW.Code, simW.Body.String())
	}

	var simResp utils.Response
	_ = json.Unmarshal(simW.Body.Bytes(), &simResp)

	// Re-encode and decode into domain.CommissionBreakdownResponse
	dataBytes, _ := json.Marshal(simResp.Data)
	var breakdown domain.CommissionBreakdownResponse
	if err := json.Unmarshal(dataBytes, &breakdown); err != nil {
		t.Fatalf("Failed to decode breakdown response: %v", err)
	}

	return breakdown
}

// Helper to get JWT token for user
func getAuthToken(t *testing.T, router http.Handler, email string) string {
	loginPayload := map[string]string{
		"identifier": email,
		"password":   "Bismillah2026!",
	}
	body, _ := json.Marshal(loginPayload)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Failed to login as %s: %s", email, w.Body.String())
	}

	var resp utils.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	dataMap := resp.Data.(map[string]interface{})
	return dataMap["access_token"].(string)
}

func TestCommissionZeroDeficitScenarios(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	// =========================================================================
	// TEST CASE 1: 0 Upline Naik Peringkat (Semua PB)
	// G1=PB (250k), G2=PB (100k), G3=PB (50k), G4=PB (50k), G5=PB (50k)
	// Total Ujroh = 500k | Merchandise = 350k | Tabungan = 100k | Reward = 50k
	// TOTAL = Rp 1.000.000 PAS (Zero-Deficit)
	// =========================================================================
	t.Run("Test Case 1: 0 Upline Naik (Semua PB, Total Ujroh 500k, Merch 350k)", func(t *testing.T) {
		ranks := [5]string{
			domain.RankPB, // G1
			domain.RankPB, // G2
			domain.RankPB, // G3
			domain.RankPB, // G4
			domain.RankPB, // G5
		}
		_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "tc1")

		var buyerUser domain.User
		db.First(&buyerUser, "id = ?", buyerAgent.UserID)
		token := getAuthToken(t, router, buyerUser.Email)

		breakdown := executeDPAndSimulate(t, router, token, buyerAgent)

		if !breakdown.IsZeroDeficit {
			t.Errorf("Expected IsZeroDeficit to be true")
		}
		if breakdown.TotalSpent != 1000000.00 {
			t.Errorf("Expected TotalSpent 1000000, got %.2f", breakdown.TotalSpent)
		}
		if breakdown.UpgradeCount != 0 {
			t.Errorf("Expected UpgradeCount 0, got %d", breakdown.UpgradeCount)
		}
		if breakdown.TotalCommission != 500000.00 {
			t.Errorf("Expected TotalCommission 500000, got %.2f", breakdown.TotalCommission)
		}
		if breakdown.Pos2Merchandise.BudgetAllocated != 350000.00 {
			t.Errorf("Expected Merchandise 350000, got %.2f", breakdown.Pos2Merchandise.BudgetAllocated)
		}
		if breakdown.Pos1Savings.Amount != 100000.00 {
			t.Errorf("Expected Savings 100000, got %.2f", breakdown.Pos1Savings.Amount)
		}
		if breakdown.Pos3RewardPool.TotalAmount != 50000.00 {
			t.Errorf("Expected RewardPool 50000, got %.2f", breakdown.Pos3RewardPool.TotalAmount)
		}
	})

	// =========================================================================
	// TEST CASE 2: 1 Upline Naik (G3 naik ke KD)
	// G1=PB (250k), G2=PB (100k), G3=KD (100k), G4=PB (50k), G5=PB (50k)
	// Total Ujroh = 550k | Merchandise = 300k | Tabungan = 100k | Reward = 50k
	// TOTAL = Rp 1.000.000 PAS (Zero-Deficit)
	// =========================================================================
	t.Run("Test Case 2: 1 Upline Naik (G3 KD, Total Ujroh 550k, Merch 300k)", func(t *testing.T) {
		ranks := [5]string{
			domain.RankPB, // G1
			domain.RankPB, // G2
			domain.RankKD, // G3 (Upgraded! >= KD)
			domain.RankPB, // G4
			domain.RankPB, // G5
		}
		_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "tc2")

		var buyerUser domain.User
		db.First(&buyerUser, "id = ?", buyerAgent.UserID)
		token := getAuthToken(t, router, buyerUser.Email)

		breakdown := executeDPAndSimulate(t, router, token, buyerAgent)

		if !breakdown.IsZeroDeficit {
			t.Errorf("Expected IsZeroDeficit to be true")
		}
		if breakdown.TotalSpent != 1000000.00 {
			t.Errorf("Expected TotalSpent 1000000, got %.2f", breakdown.TotalSpent)
		}
		if breakdown.UpgradeCount != 1 {
			t.Errorf("Expected UpgradeCount 1, got %d", breakdown.UpgradeCount)
		}
		if breakdown.TotalCommission != 550000.00 {
			t.Errorf("Expected TotalCommission 550000, got %.2f", breakdown.TotalCommission)
		}
		if breakdown.Pos2Merchandise.BudgetAllocated != 300000.00 {
			t.Errorf("Expected Merchandise 300000, got %.2f", breakdown.Pos2Merchandise.BudgetAllocated)
		}
		if breakdown.Pos1Savings.Amount != 100000.00 {
			t.Errorf("Expected Savings 100000, got %.2f", breakdown.Pos1Savings.Amount)
		}
		if breakdown.Pos3RewardPool.TotalAmount != 50000.00 {
			t.Errorf("Expected RewardPool 50000, got %.2f", breakdown.Pos3RewardPool.TotalAmount)
		}

		// Verify G3 commission specifically
		for _, c := range breakdown.Pos45Commissions {
			if c.GenerationLevel == 3 {
				if c.FinalAmount != 100000.00 || !c.IsRankUpgraded {
					t.Errorf("Expected G3 to receive 100000 and upgraded=true, got %.2f, %v", c.FinalAmount, c.IsRankUpgraded)
				}
			}
		}
	})

	// =========================================================================
	// TEST CASE 3: 2 Upline Naik (G3 KD, G4 M)
	// G1=PB (250k), G2=PB (100k), G3=KD (100k), G4=M (100k), G5=PB (50k)
	// Total Ujroh = 600k | Merchandise = 250k | Tabungan = 100k | Reward = 50k
	// TOTAL = Rp 1.000.000 PAS (Zero-Deficit)
	// =========================================================================
	t.Run("Test Case 3: 2 Upline Naik (G3 KD & G4 M, Total Ujroh 600k, Merch 250k)", func(t *testing.T) {
		ranks := [5]string{
			domain.RankPB, // G1
			domain.RankPB, // G2
			domain.RankKD, // G3 (Upgraded! >= KD)
			domain.RankM,  // G4 (Upgraded! >= M)
			domain.RankPB, // G5
		}
		_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "tc3")

		var buyerUser domain.User
		db.First(&buyerUser, "id = ?", buyerAgent.UserID)
		token := getAuthToken(t, router, buyerUser.Email)

		breakdown := executeDPAndSimulate(t, router, token, buyerAgent)

		if !breakdown.IsZeroDeficit {
			t.Errorf("Expected IsZeroDeficit to be true")
		}
		if breakdown.TotalSpent != 1000000.00 {
			t.Errorf("Expected TotalSpent 1000000, got %.2f", breakdown.TotalSpent)
		}
		if breakdown.UpgradeCount != 2 {
			t.Errorf("Expected UpgradeCount 2, got %d", breakdown.UpgradeCount)
		}
		if breakdown.TotalCommission != 600000.00 {
			t.Errorf("Expected TotalCommission 600000, got %.2f", breakdown.TotalCommission)
		}
		if breakdown.Pos2Merchandise.BudgetAllocated != 250000.00 {
			t.Errorf("Expected Merchandise 250000, got %.2f", breakdown.Pos2Merchandise.BudgetAllocated)
		}
		if breakdown.Pos1Savings.Amount != 100000.00 {
			t.Errorf("Expected Savings 100000, got %.2f", breakdown.Pos1Savings.Amount)
		}
		if breakdown.Pos3RewardPool.TotalAmount != 50000.00 {
			t.Errorf("Expected RewardPool 50000, got %.2f", breakdown.Pos3RewardPool.TotalAmount)
		}
	})

	// =========================================================================
	// TEST CASE 4: 3 Upline Naik (G3 KD, G4 M, G5 ME) - Skenario Maksimal
	// G1=PB (250k), G2=PB (100k), G3=KD (100k), G4=M (100k), G5=ME (100k)
	// Total Ujroh = 650k | Merchandise = 200k | Tabungan = 100k | Reward = 50k
	// TOTAL = Rp 1.000.000 PAS (Zero-Deficit)
	// =========================================================================
	t.Run("Test Case 4: 3 Upline Naik (G3 KD, G4 M, G5 ME, Total Ujroh 650k, Merch 200k)", func(t *testing.T) {
		ranks := [5]string{
			domain.RankPB, // G1
			domain.RankPB, // G2
			domain.RankKD, // G3 (Upgraded! >= KD)
			domain.RankM,  // G4 (Upgraded! >= M)
			domain.RankME, // G5 (Upgraded! >= ME)
		}
		_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "tc4")

		var buyerUser domain.User
		db.First(&buyerUser, "id = ?", buyerAgent.UserID)
		token := getAuthToken(t, router, buyerUser.Email)

		breakdown := executeDPAndSimulate(t, router, token, buyerAgent)

		if !breakdown.IsZeroDeficit {
			t.Errorf("Expected IsZeroDeficit to be true")
		}
		if breakdown.TotalSpent != 1000000.00 {
			t.Errorf("Expected TotalSpent 1000000, got %.2f", breakdown.TotalSpent)
		}
		if breakdown.UpgradeCount != 3 {
			t.Errorf("Expected UpgradeCount 3, got %d", breakdown.UpgradeCount)
		}
		if breakdown.TotalCommission != 650000.00 {
			t.Errorf("Expected TotalCommission 650000, got %.2f", breakdown.TotalCommission)
		}
		if breakdown.Pos2Merchandise.BudgetAllocated != 200000.00 {
			t.Errorf("Expected Merchandise 200000, got %.2f", breakdown.Pos2Merchandise.BudgetAllocated)
		}
		if breakdown.Pos1Savings.Amount != 100000.00 {
			t.Errorf("Expected Savings 100000, got %.2f", breakdown.Pos1Savings.Amount)
		}
		if breakdown.Pos3RewardPool.TotalAmount != 50000.00 {
			t.Errorf("Expected RewardPool 50000, got %.2f", breakdown.Pos3RewardPool.TotalAmount)
		}
	})

	// =========================================================================
	// TEST CASE 5: Live API Simulation & Database ACID Verification
	// Memverifikasi integritas database PostgreSQL secara langsung:
	// - Transactions row: payment_status = 'paid', paid_at != nil
	// - Savings Accounts: user has balance >= 100.000
	// - Merchandise Orders: record exists with status 'processing'
	// - Reward Pool: record exists with 50.000
	// - Commissions: records created and credited
	// - Agents Wallet: balances credited with Row-Level Locking
	// - Idempotency: Second simulate call must NOT credit wallet again
	// =========================================================================
	t.Run("Test Case 5: Live API Simulation & Database ACID Verification", func(t *testing.T) {
		ranks := [5]string{
			domain.RankPB, // G1
			domain.RankPB, // G2
			domain.RankKD, // G3 (+50k)
			domain.RankPB, // G4
			domain.RankPB, // G5
		}
		agents, buyerAgent := seed5LevelUplineChain(t, db, ranks, "tc5")

		// Record initial wallet balances
		initialBalances := make(map[uuid.UUID]float64)
		for _, ag := range agents {
			var curr domain.Agent
			db.First(&curr, "id = ?", ag.ID)
			initialBalances[ag.ID] = curr.WalletBalance
		}

		var buyerUser domain.User
		db.First(&buyerUser, "id = ?", buyerAgent.UserID)
		token := getAuthToken(t, router, buyerUser.Email)

		// 1. Create DP Transaction via HTTP API
		dpPayload := domain.CreateTransactionRequest{
			PackageCode:    "DP-UMROH-1JT",
			PaymentMethod:  domain.PaymentMethodGatewayVA,
			PaymentChannel: "BSI_VA",
		}
		dpBody, _ := json.Marshal(dpPayload)
		dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
		dpReq.Header.Set("Content-Type", "application/json")
		dpReq.Header.Set("Authorization", "Bearer "+token)
		dpW := httptest.NewRecorder()
		router.ServeHTTP(dpW, dpReq)

		if dpW.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created for DP creation, got %d: %s", dpW.Code, dpW.Body.String())
		}

		var dpResp utils.Response
		_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
		dpData := dpResp.Data.(map[string]interface{})
		invoiceNo := dpData["invoice_no"].(string)
		txIDStr := dpData["transaction_id"].(string)
		txID, _ := uuid.Parse(txIDStr)

		// 2. Simulate Payment Success via HTTP API
		simPayload := domain.PaymentSimulationRequest{
			InvoiceNo:  invoiceNo,
			PaidAmount: 1000000.00,
		}
		simBody, _ := json.Marshal(simPayload)
		simReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/simulate-payment", bytes.NewBuffer(simBody))
		simReq.Header.Set("Content-Type", "application/json")
		simReq.Header.Set("Authorization", "Bearer "+token)
		simW := httptest.NewRecorder()
		router.ServeHTTP(simW, simReq)

		if simW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for payment simulation, got %d: %s", simW.Code, simW.Body.String())
		}

		// 3. Verify GET /api/v1/transactions/:id/breakdown
		bdReq, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/transactions/%s/breakdown", txID.String()), nil)
		bdReq.Header.Set("Authorization", "Bearer "+token)
		bdW := httptest.NewRecorder()
		router.ServeHTTP(bdW, bdReq)

		if bdW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for breakdown endpoint, got %d: %s", bdW.Code, bdW.Body.String())
		}

		// 4. ACID VERIFICATION DIRECTLY IN POSTGRESQL DATABASE
		// (A) Check Transaction status
		var dbTx domain.Transaction
		if err := db.First(&dbTx, "id = ?", txID).Error; err != nil {
			t.Fatalf("Failed to fetch transaction from DB: %v", err)
		}
		if dbTx.PaymentStatus != domain.PaymentStatusPaid {
			t.Errorf("Expected db transaction status 'paid', got '%s'", dbTx.PaymentStatus)
		}
		if dbTx.PaidAt == nil {
			t.Errorf("Expected paid_at timestamp to be set")
		}

		// (B) Check Savings Account (Pos 1)
		var dbSavings domain.SavingsAccount
		if err := db.First(&dbSavings, "user_id = ?", buyerAgent.UserID).Error; err != nil {
			t.Fatalf("Failed to fetch savings account for buyer user: %v", err)
		}
		if dbSavings.Balance < 100000.00 {
			t.Errorf("Expected savings balance >= 100000, got %.2f", dbSavings.Balance)
		}

		// (C) Check Merchandise Order (Pos 2)
		var dbMerch domain.MerchandiseOrder
		if err := db.First(&dbMerch, "transaction_id = ?", txID).Error; err != nil {
			t.Fatalf("Failed to fetch merchandise order for transaction: %v", err)
		}
		if dbMerch.BudgetAllocated != 300000.00 {
			t.Errorf("Expected merchandise budget 300000, got %.2f", dbMerch.BudgetAllocated)
		}
		if dbMerch.ShippingStatus != domain.ShippingStatusProcessing {
			t.Errorf("Expected shipping status 'processing', got '%s'", dbMerch.ShippingStatus)
		}

		// (D) Check Reward Pool Ledger (Pos 3)
		var rewardTotal float64
		db.Model(&domain.RewardPoolLedger{}).Where("transaction_id = ?", txID).Select("COALESCE(SUM(amount), 0)").Scan(&rewardTotal)
		if rewardTotal != 50000.00 {
			t.Errorf("Expected reward pool total 50000, got %.2f", rewardTotal)
		}

		// (E) Check Commissions & Agent Wallet Increases (Pos 4 & 5)
		// Expected additions:
		// G1 (Direct): +250.000
		// G2: +100.000
		// G3: +100.000 (KD upgrade)
		// G4: +50.000
		// G5: +50.000
		expectedIncrements := map[int]float64{
			1: 250000.00,
			2: 100000.00,
			3: 100000.00,
			4: 50000.00,
			5: 50000.00,
		}

		for level := 1; level <= 5; level++ {
			// index in agents array:
			// agents[4] = G1, agents[3] = G2, agents[2] = G3, agents[1] = G4, agents[0] = G5
			agentObj := agents[5-level]
			expectedInc := expectedIncrements[level]

			var comm domain.Commission
			if err := db.First(&comm, "transaction_id = ? AND beneficiary_agent_id = ?", txID, agentObj.ID).Error; err != nil {
				t.Fatalf("Failed to find commission record for Level %d agent: %v", level, err)
			}
			if comm.Amount != expectedInc {
				t.Errorf("Level %d commission expected %.2f, got %.2f", level, expectedInc, comm.Amount)
			}

			var freshAgent domain.Agent
			db.First(&freshAgent, "id = ?", agentObj.ID)
			expectedWallet := initialBalances[agentObj.ID] + expectedInc
			if freshAgent.WalletBalance != expectedWallet {
				t.Errorf("Level %d agent wallet balance mismatch: expected %.2f, got %.2f", level, expectedWallet, freshAgent.WalletBalance)
			}
		}

		// (F) IDEMPOTENCY TEST: Call simulate payment again on same invoice with fresh body
		simReq2, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/simulate-payment", bytes.NewBuffer(simBody))
		simReq2.Header.Set("Content-Type", "application/json")
		simReq2.Header.Set("Authorization", "Bearer "+token)
		simW2 := httptest.NewRecorder()
		router.ServeHTTP(simW2, simReq2)
		if simW2.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK on idempotent simulate call, got %d: %s", simW2.Code, simW2.Body.String())
		}

		// Ensure wallet balances did NOT double
		for level := 1; level <= 5; level++ {
			agentObj := agents[5-level]
			var freshAgent domain.Agent
			db.First(&freshAgent, "id = ?", agentObj.ID)
			expectedWallet := initialBalances[agentObj.ID] + expectedIncrements[level]
			if freshAgent.WalletBalance != expectedWallet {
				t.Errorf("Idempotency violation: agent wallet was credited again! Expected %.2f, got %.2f", expectedWallet, freshAgent.WalletBalance)
			}
		}
	})

	// =========================================================================
	// TEST CASE 6: Broken Upline Tree Edge Case
	// Rantai upline hanya ada G1 & G2 (G3, G4, G5 terputus / root mencapai batas).
	// Sisa alokasi ujroh yang tidak terdistribusi (50k + 50k + 50k = 150k)
	// otomatis dialokasikan ke Pos 3: Cadangan Reward Pool.
	// TOTAL = Ujroh G1(250k) + G2(100k) + Merch(350k) + Tabungan(100k) + Reward(50k + 150k = 200k)
	//       = Rp 1.000.000 PAS (Zero-Deficit Terjaga Sempurna)!
	// =========================================================================
	t.Run("Test Case 6: Broken Upline Tree (Undistributed Ujroh Buffer to Reward Pool)", func(t *testing.T) {
		// Buat hanya 2 upline: G2 -> G1 -> Buyer
		g2User := domain.User{
			ID:           uuid.New(),
			Name:         "Agent G2 Solo",
			Email:        fmt.Sprintf("tc6_g2_%s@test.com", uuid.New().String()[:6]),
			Phone:        fmt.Sprintf("0897%s", uuid.New().String()[:7]),
			PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
			Role:         "agent",
			IsActive:     true,
		}
		db.Create(&g2User)
		g2AgentID := uuid.New()
		g2Agent := domain.Agent{
			ID:           g2AgentID,
			UserID:       g2User.ID,
			UplineID:     nil, // G2 is top of this branch! No G3, G4, G5
			ReferralCode: fmt.Sprintf("REF-TC6-G2-%s", uuid.New().String()[:4]),
			RankCode:     domain.RankPB,
			NIK:          fmt.Sprintf("3206%s", g2AgentID.String()[:12]),
			Status:       domain.AgentStatusActive,
		}
		if err := db.Create(&g2Agent).Error; err != nil {
			t.Fatalf("Failed to create g2 agent: %v", err)
		}

		g1User := domain.User{
			ID:           uuid.New(),
			Name:         "Agent G1 Solo",
			Email:        fmt.Sprintf("tc6_g1_%s@test.com", uuid.New().String()[:6]),
			Phone:        fmt.Sprintf("0896%s", uuid.New().String()[:7]),
			PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
			Role:         "agent",
			IsActive:     true,
		}
		db.Create(&g1User)

		g1AgentID := uuid.New()
		g1Agent := domain.Agent{
			ID:           g1AgentID,
			UserID:       g1User.ID,
			UplineID:     &g2Agent.ID,
			ReferralCode: fmt.Sprintf("REF-TC6-G1-%s", uuid.New().String()[:4]),
			RankCode:     domain.RankPB,
			NIK:          fmt.Sprintf("3207%s", g1AgentID.String()[:12]),
			Status:       domain.AgentStatusActive,
		}
		if err := db.Create(&g1Agent).Error; err != nil {
			t.Fatalf("Failed to create g1 agent: %v", err)
		}

		buyerUser := domain.User{
			ID:           uuid.New(),
			Name:         "Buyer Solo",
			Email:        fmt.Sprintf("tc6_buyer_%s@test.com", uuid.New().String()[:6]),
			Phone:        fmt.Sprintf("0895%s", uuid.New().String()[:7]),
			PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
			Role:         "agent",
			IsActive:     true,
		}
		db.Create(&buyerUser)

		buyerAgentID := uuid.New()
		buyerAgent := domain.Agent{
			ID:           buyerAgentID,
			UserID:       buyerUser.ID,
			UplineID:     &g1Agent.ID,
			ReferralCode: fmt.Sprintf("REF-TC6-BUYER-%s", uuid.New().String()[:4]),
			RankCode:     domain.RankCNPB,
			NIK:          fmt.Sprintf("3208%s", buyerAgentID.String()[:12]),
			Status:       domain.AgentStatusActive,
		}
		if err := db.Create(&buyerAgent).Error; err != nil {
			t.Fatalf("Failed to create buyer agent: %v", err)
		}

		token := getAuthToken(t, router, buyerUser.Email)
		breakdown := executeDPAndSimulate(t, router, token, &buyerAgent)

		if !breakdown.IsZeroDeficit {
			t.Errorf("Expected IsZeroDeficit to be true on broken tree")
		}
		if breakdown.TotalSpent != 1000000.00 {
			t.Errorf("Expected TotalSpent exactly 1000000, got %.2f", breakdown.TotalSpent)
		}
		// Ujroh distributed: G1 (250k) + G2 (100k) = 350k
		if breakdown.TotalCommission != 350000.00 {
			t.Errorf("Expected TotalCommission 350000, got %.2f", breakdown.TotalCommission)
		}
		// Undistributed ujroh: G3 (50k) + G4 (50k) + G5 (50k) = 150k
		if breakdown.Pos3RewardPool.UndistributedAmount != 150000.00 {
			t.Errorf("Expected UndistributedAmount 150000, got %.2f", breakdown.Pos3RewardPool.UndistributedAmount)
		}
		// Total Reward Pool: 50k base + 150k undistributed = 200k
		if breakdown.Pos3RewardPool.TotalAmount != 200000.00 {
			t.Errorf("Expected TotalRewardPool 200000, got %.2f", breakdown.Pos3RewardPool.TotalAmount)
		}
		// Pos 2 Merchandise: 350k
		if breakdown.Pos2Merchandise.BudgetAllocated != 350000.00 {
			t.Errorf("Expected Merchandise 350000, got %.2f", breakdown.Pos2Merchandise.BudgetAllocated)
		}
		// Pos 1 Savings: 100k
		if breakdown.Pos1Savings.Amount != 100000.00 {
			t.Errorf("Expected Savings 100000, got %.2f", breakdown.Pos1Savings.Amount)
		}

		// Sum check: 350k + 350k + 200k + 100k = 1.000.000!
		expectedSum := breakdown.TotalCommission + breakdown.Pos2Merchandise.BudgetAllocated + breakdown.Pos3RewardPool.TotalAmount + breakdown.Pos1Savings.Amount
		if expectedSum != 1000000.00 {
			t.Errorf("Sum mismatch: expected 1000000, got %.2f", expectedSum)
		}
	})
}
