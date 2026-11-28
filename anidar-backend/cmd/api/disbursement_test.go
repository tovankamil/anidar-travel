package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func seedDisbursementTestAgent(
	t *testing.T,
	db *gorm.DB,
	prefix string,
	hasCompletedUmrah bool,
	walletBalance float64,
	bankName string,
) (*domain.User, *domain.Agent) {
	t.Helper()
	userID := uuid.New()
	agentID := uuid.New()

	user := domain.User{
		ID:           userID,
		Name:         fmt.Sprintf("Mitra %s", prefix),
		Email:        fmt.Sprintf("%s_%s@anidartest.com", prefix, agentID.String()[:8]),
		Phone:        fmt.Sprintf("0812%s", agentID.String()[:8]),
		PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
		Role:         "agent",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("Failed to seed user: %v", err)
	}

	agent := domain.Agent{
		ID:                agentID,
		UserID:            userID,
		ReferralCode:      fmt.Sprintf("REF-%s-%s", prefix, agentID.String()[:6]),
		RankCode:          domain.RankPB,
		HasCompletedUmrah: hasCompletedUmrah,
		WalletBalance:     walletBalance,
		NIK:               fmt.Sprintf("3275%s", agentID.String()[:12]),
		BankName:          bankName,
		BankAccountNumber: "7001234567",
		BankAccountHolder: user.Name,
		Status:            domain.AgentStatusActive,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if err := db.Create(&agent).Error; err != nil {
		t.Fatalf("Failed to seed agent: %v", err)
	}

	return &user, &agent
}

// TestDisbursement_1_GoldenKabahGate verifies that agents with has_completed_umrah = false
// are strictly blocked (HTTP 403 Forbidden) by both middleware and DB-level check.
func TestDisbursement_1_GoldenKabahGate(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	user, agent := seedDisbursementTestAgent(t, db, "un_umrah", false, 1000000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	t.Run("Middleware blocks un-umrah agent with 403 Forbidden", func(t *testing.T) {
		payload := domain.CreateWithdrawalRequest{
			Amount: 200000.00,
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden for un-umrah agent, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("DB-level Gate blocks even if JWT claim has stale has_completed_umrah=true", func(t *testing.T) {
		// Simulate stale JWT token claiming hasCompletedUmrah=true while DB has has_completed_umrah=false
		tokenPair, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, true, cfg.JWT.Secret, time.Hour, time.Hour)
		if err != nil {
			t.Fatalf("Failed to generate token pair: %v", err)
		}

		payload := domain.CreateWithdrawalRequest{
			Amount: 200000.00,
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden from DB-level gate, got %d: %s", w.Code, w.Body.String())
		}

		var updatedAgent domain.Agent
		db.First(&updatedAgent, "id = ?", agent.ID)
		if updatedAgent.WalletBalance != 1000000.00 {
			t.Fatalf("Expected wallet_balance untouched (1000000.00), got %.2f", updatedAgent.WalletBalance)
		}
	})
}

// TestDisbursement_2_ConvertToUmrahSavings verifies that an un-umrah agent can convert
// Rp 250.000 from wallet_balance into their personal savings_accounts.balance atomically.
func TestDisbursement_2_ConvertToUmrahSavings(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	user, agent := seedDisbursementTestAgent(t, db, "convert_sav", false, 400000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	payload := domain.ConvertToUmrahSavingsRequest{
		Amount: 250000.00,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/convert-to-savings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for convert-to-savings, got %d: %s", w.Code, w.Body.String())
	}

	var updatedAgent domain.Agent
	db.First(&updatedAgent, "id = ?", agent.ID)
	if updatedAgent.WalletBalance != 150000.00 {
		t.Errorf("Expected wallet_balance 150000.00 after 250k conversion, got %.2f", updatedAgent.WalletBalance)
	}

	var savings domain.SavingsAccount
	if err := db.First(&savings, "user_id = ?", user.ID).Error; err != nil {
		t.Fatalf("Expected savings_accounts record to exist: %v", err)
	}
	if savings.Balance != 250000.00 {
		t.Errorf("Expected savings_accounts.balance 250000.00, got %.2f", savings.Balance)
	}
}

// TestDisbursement_3_AlumniUmrah24x7PayoutSuccess verifies successful 24/7 automated payout
// for an Umrah alumni agent, accurate fee & net_amount calculation, history, and admin listing.
func TestDisbursement_3_AlumniUmrah24x7PayoutSuccess(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	user, agent := seedDisbursementTestAgent(t, db, "alumni_ok", true, 500000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	// 1. BSI Payout (Rp 0 fee)
	payloadBSI := domain.CreateWithdrawalRequest{
		Amount:        200000.00,
		BankCode:      "BSI",
		AccountNumber: "7111222333",
		AccountName:   user.Name,
	}
	bodyBSI, _ := json.Marshal(payloadBSI)
	reqBSI, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(bodyBSI))
	reqBSI.Header.Set("Content-Type", "application/json")
	reqBSI.Header.Set("Authorization", "Bearer "+token)
	wBSI := httptest.NewRecorder()
	router.ServeHTTP(wBSI, reqBSI)

	if wBSI.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for BSI payout, got %d: %s", wBSI.Code, wBSI.Body.String())
	}

	var respBSI utils.Response
	_ = json.Unmarshal(wBSI.Body.Bytes(), &respBSI)
	dataBSI := respBSI.Data.(map[string]interface{})
	if dataBSI["disbursement_fee"].(float64) != 0.00 {
		t.Errorf("Expected BSI fee 0.00, got %.2f", dataBSI["disbursement_fee"].(float64))
	}
	if dataBSI["net_amount"].(float64) != 200000.00 {
		t.Errorf("Expected BSI net_amount 200000.00, got %.2f", dataBSI["net_amount"].(float64))
	}

	// 2. Non-BSI Payout (BCA: Rp 6.500 flat fee)
	payloadBCA := domain.CreateWithdrawalRequest{
		Amount:        100000.00,
		BankCode:      "BCA",
		AccountNumber: "8880001112",
		AccountName:   user.Name,
	}
	bodyBCA, _ := json.Marshal(payloadBCA)
	reqBCA, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(bodyBCA))
	reqBCA.Header.Set("Content-Type", "application/json")
	reqBCA.Header.Set("Authorization", "Bearer "+token)
	wBCA := httptest.NewRecorder()
	router.ServeHTTP(wBCA, reqBCA)

	if wBCA.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for BCA payout, got %d: %s", wBCA.Code, wBCA.Body.String())
	}

	var respBCA utils.Response
	_ = json.Unmarshal(wBCA.Body.Bytes(), &respBCA)
	dataBCA := respBCA.Data.(map[string]interface{})
	if dataBCA["disbursement_fee"].(float64) != 6500.00 {
		t.Errorf("Expected BCA fee 6500.00, got %.2f", dataBCA["disbursement_fee"].(float64))
	}
	if dataBCA["net_amount"].(float64) != 93500.00 {
		t.Errorf("Expected BCA net_amount 93500.00, got %.2f", dataBCA["net_amount"].(float64))
	}

	// Verify final wallet_balance = 500k - 200k - 100k = 200k
	var updatedAgent domain.Agent
	db.First(&updatedAgent, "id = ?", agent.ID)
	if updatedAgent.WalletBalance != 200000.00 {
		t.Errorf("Expected final wallet_balance 200000.00, got %.2f", updatedAgent.WalletBalance)
	}

	// 3. Check withdrawal history endpoint
	reqHist, _ := http.NewRequest(http.MethodGet, "/api/v1/disbursements/history", nil)
	reqHist.Header.Set("Authorization", "Bearer "+token)
	wHist := httptest.NewRecorder()
	router.ServeHTTP(wHist, reqHist)
	if wHist.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for history, got %d: %s", wHist.Code, wHist.Body.String())
	}

	// 4. Check RBAC on admin disbursements endpoint (agent denied, finance allowed)
	reqAdminDenied, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/disbursements", nil)
	reqAdminDenied.Header.Set("Authorization", "Bearer "+token)
	wAdminDenied := httptest.NewRecorder()
	router.ServeHTTP(wAdminDenied, reqAdminDenied)
	if wAdminDenied.Code != http.StatusForbidden {
		t.Errorf("Expected 403 Forbidden for agent accessing admin/disbursements, got %d", wAdminDenied.Code)
	}

	financeToken := getAuthToken(t, router, "finance@anidartravel.com")
	reqAdminOK, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/disbursements", nil)
	reqAdminOK.Header.Set("Authorization", "Bearer "+financeToken)
	wAdminOK := httptest.NewRecorder()
	router.ServeHTTP(wAdminOK, reqAdminOK)
	if wAdminOK.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for finance accessing admin/disbursements, got %d: %s", wAdminOK.Code, wAdminOK.Body.String())
	}
}

// TestDisbursement_4_ConcurrencyBlastDoubleSpending launches 15 concurrent withdrawal requests
// of Rp 300.000 each at the exact same microsecond against a Rp 500.000 wallet balance.
// Empirically proves FOR UPDATE row-level lock prevents double-spending:
// Exactly 1 succeeds, 14 fail, and final balance is exactly Rp 200.000.
func TestDisbursement_4_ConcurrencyBlastDoubleSpending(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	user, agent := seedDisbursementTestAgent(t, db, "blast", true, 500000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	const numRequests = 15
	const withdrawAmount = 300000.00

	barrier := make(chan struct{})
	var wg sync.WaitGroup
	var successCount int32
	var rejectedCount int32

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			payload := domain.CreateWithdrawalRequest{
				Amount: withdrawAmount,
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)

			<-barrier // Synchronize all 15 goroutines to fire simultaneously
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code == http.StatusCreated {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&rejectedCount, 1)
			}
		}()
	}

	// Release all 15 concurrent requests at the exact same microsecond
	close(barrier)
	wg.Wait()

	if successCount != 1 {
		t.Fatalf("DOUBLE-SPENDING VULNERABILITY OR LOCK FAILURE: expected exactly 1 success, got %d (rejected: %d)", successCount, rejectedCount)
	}
	if rejectedCount != numRequests-1 {
		t.Fatalf("Expected %d rejected requests, got %d", numRequests-1, rejectedCount)
	}

	var finalAgent domain.Agent
	db.First(&finalAgent, "id = ?", agent.ID)
	if finalAgent.WalletBalance != 200000.00 {
		t.Fatalf("Expected final wallet_balance to be exactly 200000.00, got %.2f", finalAgent.WalletBalance)
	}

	var withdrawalCount int64
	db.Model(&domain.Withdrawal{}).Where("agent_id = ?", agent.ID).Count(&withdrawalCount)
	if withdrawalCount != 1 {
		t.Fatalf("Expected exactly 1 withdrawal record in DB, got %d", withdrawalCount)
	}
}

// TestDisbursement_5_WebhookFailureRefund verifies that a gateway failure callback
// with valid HMAC-SHA512 signature idempotently refunds the agent's wallet_balance.
func TestDisbursement_5_WebhookFailureRefund(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	user, agent := seedDisbursementTestAgent(t, db, "refund", true, 500000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	// 1. Create a withdrawal of Rp 200.000 -> balance becomes Rp 300.000
	wdReqPayload := domain.CreateWithdrawalRequest{
		Amount: 200000.00,
	}
	wdBody, _ := json.Marshal(wdReqPayload)
	wdReq, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(wdBody))
	wdReq.Header.Set("Content-Type", "application/json")
	wdReq.Header.Set("Authorization", "Bearer "+token)
	wdW := httptest.NewRecorder()
	router.ServeHTTP(wdW, wdReq)

	if wdW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created, got %d: %s", wdW.Code, wdW.Body.String())
	}

	var wdResp utils.Response
	_ = json.Unmarshal(wdW.Body.Bytes(), &wdResp)
	wdData := wdResp.Data.(map[string]interface{})
	withdrawalNo := wdData["withdrawal_no"].(string)

	// Confirm balance was deducted to 300.000
	var midAgent domain.Agent
	db.First(&midAgent, "id = ?", agent.ID)
	if midAgent.WalletBalance != 300000.00 {
		t.Fatalf("Expected intermediate wallet_balance 300000.00, got %.2f", midAgent.WalletBalance)
	}

	// 2. Reject invalid HMAC signature
	badWebhook := domain.DisbursementWebhookPayload{
		WithdrawalNo: withdrawalNo,
		Status:       domain.WithdrawalStatusFailed,
		Signature:    "invalid-signature",
	}
	badBody, _ := json.Marshal(badWebhook)
	badReq, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/webhook", bytes.NewBuffer(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badW := httptest.NewRecorder()
	router.ServeHTTP(badW, badReq)
	if badW.Code != http.StatusUnauthorized {
		t.Fatalf("Expected 401 Unauthorized for invalid HMAC signature, got %d", badW.Code)
	}

	// 3. Send valid failed webhook -> should refund Rp 200.000 back to Rp 500.000
	validSig := computeHMACSHA512(cfg.Payment.WebhookSecret, fmt.Sprintf("%s:%s", withdrawalNo, domain.WithdrawalStatusFailed))
	failWebhook := domain.DisbursementWebhookPayload{
		WithdrawalNo:     withdrawalNo,
		Status:           domain.WithdrawalStatusFailed,
		GatewayReference: "GW-FAIL-999",
		FailureReason:    "Invalid beneficiary account",
		Signature:        validSig,
	}
	failBody, _ := json.Marshal(failWebhook)

	for attempt := 1; attempt <= 2; attempt++ {
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/webhook", bytes.NewBuffer(failBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Signature", validSig)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("[Attempt %d] Expected 200 OK for failed webhook refund, got %d: %s", attempt, w.Code, w.Body.String())
		}
	}

	// 4. Verify balance is restored to exactly Rp 500.000 (not 700.000!)
	var finalAgent domain.Agent
	db.First(&finalAgent, "id = ?", agent.ID)
	if finalAgent.WalletBalance != 500000.00 {
		t.Fatalf("Expected idempotent refunded wallet_balance 500000.00, got %.2f", finalAgent.WalletBalance)
	}

	var finalWithdrawal domain.Withdrawal
	db.First(&finalWithdrawal, "withdrawal_no = ?", withdrawalNo)
	if finalWithdrawal.Status != domain.WithdrawalStatusFailed {
		t.Fatalf("Expected withdrawal status 'failed', got '%s'", finalWithdrawal.Status)
	}
}
