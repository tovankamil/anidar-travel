package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
)

// Helper to compute HMAC-SHA512 for tests
func computeHMACSHA512(secret, data string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestPayment_VAGeneration_MultiBank(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	// Seed upline chain & buyer
	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "va_test")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	token := getAuthToken(t, router, buyerUser.Email)

	banks := []struct {
		bank           string
		expectedPrefix string
	}{
		{domain.BankBSI, "90088"},
		{domain.BankBCA, "77071"},
		{domain.BankMandiri, "89508"},
		{domain.BankBRI, "12800"},
		{domain.BankBNI, "98888"},
	}

	for _, b := range banks {
		t.Run(fmt.Sprintf("Generate VA for %s", b.bank), func(t *testing.T) {
			payload := domain.GenerateVAPaymentRequest{
				Bank: b.bank,
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/va", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusCreated {
				t.Fatalf("Expected 201 Created for %s VA, got %d: %s", b.bank, w.Code, w.Body.String())
			}

			var resp utils.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			data := resp.Data.(map[string]interface{})

			vaNumber := data["va_number"].(string)
			if !strings.HasPrefix(vaNumber, b.expectedPrefix) {
				t.Errorf("[%s] Expected VA to start with prefix %s, got %s", b.bank, b.expectedPrefix, vaNumber)
			}
			if len(vaNumber) != 16 {
				t.Errorf("[%s] Expected 16-digit official VA number, got %d digits (%s)", b.bank, len(vaNumber), vaNumber)
			}
			if data["bank"].(string) != b.bank {
				t.Errorf("[%s] Expected bank %s, got %s", b.bank, b.bank, data["bank"])
			}
			if data["amount"].(float64) != 1000000.00 {
				t.Errorf("[%s] Expected amount 1000000, got %.2f", b.bank, data["amount"].(float64))
			}
			if data["status"].(string) != domain.PaymentStatusPending {
				t.Errorf("[%s] Expected status pending, got %s", b.bank, data["status"])
			}
		})
	}

	t.Run("Reject unsupported bank", func(t *testing.T) {
		payload := domain.GenerateVAPaymentRequest{
			Bank: "BANK_JAGO",
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/va", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request for unsupported bank, got %d", w.Code)
		}
	})
}

func TestPayment_QRISGeneration_DynamicASPI(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "qris_test")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	token := getAuthToken(t, router, buyerUser.Email)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/qris", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for QRIS, got %d: %s", w.Code, w.Body.String())
	}

	var resp utils.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp.Data.(map[string]interface{})

	qrisString := data["qris_string"].(string)
	if !strings.HasPrefix(qrisString, "000201010212") {
		t.Errorf("Expected QRIS EMVCo dynamic prefix '000201010212', got %s", qrisString)
	}
	if !strings.Contains(qrisString, "52044722") { // MCC travel agencies
		t.Errorf("Expected MCC 4722 in QRIS string")
	}
	if !strings.Contains(qrisString, "5303360") { // IDR Currency
		t.Errorf("Expected Currency IDR (360) in QRIS string")
	}
	if !strings.Contains(qrisString, "54071000000") { // Amount 1000000
		t.Errorf("Expected Amount tag 54 in QRIS string")
	}
	if !strings.Contains(qrisString, "5913ANIDAR TRAVEL") {
		t.Errorf("Expected Merchant Name ANIDAR TRAVEL in QRIS string")
	}
	if data["amount"].(float64) != 1000000.00 {
		t.Errorf("Expected amount 1000000.00, got %.2f", data["amount"].(float64))
	}
}

func TestPayment_Webhook_HMAC_Verification(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "webhook_hmac")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	token := getAuthToken(t, router, buyerUser.Email)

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

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	invoiceNo := dpResp.Data.(map[string]interface{})["invoice_no"].(string)

	// Subtest A: Forged HMAC Signature -> must be rejected 401 Unauthorized
	t.Run("Forged HMAC Signature Rejected 401", func(t *testing.T) {
		webhookPayload := domain.PaymentWebhookPayload{
			InvoiceNo:      invoiceNo,
			PaymentMethod:  domain.PaymentMethodGatewayVA,
			PaymentChannel: "BSI_VA",
			Amount:         1000000.00,
			Status:         "settlement",
			Signature:      "deadbeef1234567890abcdefdeadbeef1234567890abcdef",
			GatewayRef:     "GW-REF-FAKE-123",
		}
		whBody, _ := json.Marshal(webhookPayload)
		whReq, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewBuffer(whBody))
		whReq.Header.Set("Content-Type", "application/json")
		whReq.Header.Set("X-Signature", webhookPayload.Signature)
		whW := httptest.NewRecorder()
		router.ServeHTTP(whW, whReq)

		if whW.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401 Unauthorized for forged signature, got %d: %s", whW.Code, whW.Body.String())
		}

		// Ensure transaction remains pending in DB
		var currentTx domain.Transaction
		db.First(&currentTx, "invoice_no = ?", invoiceNo)
		if currentTx.PaymentStatus != domain.PaymentStatusPending {
			t.Errorf("Expected transaction to remain pending, got %s", currentTx.PaymentStatus)
		}
	})

	// Subtest B: Valid HMAC Signature -> 200 OK & 5 Pos Auto-Split executed
	t.Run("Valid HMAC Signature Processed & 5 Pos Auto-Split Executed", func(t *testing.T) {
		validSig := computeHMACSHA512(cfg.Payment.WebhookSecret, fmt.Sprintf("%s:%.2f:%s", invoiceNo, 1000000.00, "settlement"))

		webhookPayload := domain.PaymentWebhookPayload{
			InvoiceNo:      invoiceNo,
			PaymentMethod:  domain.PaymentMethodGatewayVA,
			PaymentChannel: "BSI_VA",
			Amount:         1000000.00,
			Status:         "settlement",
			Signature:      validSig,
			GatewayRef:     "GW-REF-BSI-OFFICIAL-88",
		}
		whBody, _ := json.Marshal(webhookPayload)
		whReq, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewBuffer(whBody))
		whReq.Header.Set("Content-Type", "application/json")
		whReq.Header.Set("X-Signature", validSig)
		whW := httptest.NewRecorder()
		router.ServeHTTP(whW, whReq)

		if whW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for valid webhook signature, got %d: %s", whW.Code, whW.Body.String())
		}

		// Verify transaction status in database is 'paid'
		var currentTx domain.Transaction
		db.First(&currentTx, "invoice_no = ?", invoiceNo)
		if currentTx.PaymentStatus != domain.PaymentStatusPaid {
			t.Errorf("Expected transaction status 'paid', got %s", currentTx.PaymentStatus)
		}
		if currentTx.PaidAt == nil {
			t.Errorf("Expected paid_at timestamp to be set")
		}

		// Verify 5 pos commissions created
		var commCount int64
		db.Model(&domain.Commission{}).Where("transaction_id = ?", currentTx.ID).Count(&commCount)
		if commCount != 5 {
			t.Errorf("Expected 5 commission records for 5 pos split, got %d", commCount)
		}
	})
}

func TestPayment_Webhook_Idempotency(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "idemp_test")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	token := getAuthToken(t, router, buyerUser.Email)

	// Create DP
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodGatewayVA,
		PaymentChannel: "BCA_VA",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+token)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	invoiceNo := dpResp.Data.(map[string]interface{})["invoice_no"].(string)

	validSig := computeHMACSHA512(cfg.Payment.WebhookSecret, fmt.Sprintf("%s:%.2f:%s", invoiceNo, 1000000.00, "paid"))

	webhookPayload := domain.PaymentWebhookPayload{
		InvoiceNo:      invoiceNo,
		PaymentMethod:  domain.PaymentMethodGatewayVA,
		PaymentChannel: "BCA_VA",
		Amount:         1000000.00,
		Status:         "paid",
		Signature:      validSig,
		GatewayRef:     "GW-BCA-1001",
	}
	whBody, _ := json.Marshal(webhookPayload)

	// First Webhook Call
	whReq1, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewBuffer(whBody))
	whReq1.Header.Set("Content-Type", "application/json")
	whReq1.Header.Set("X-Signature", validSig)
	whW1 := httptest.NewRecorder()
	router.ServeHTTP(whW1, whReq1)

	if whW1.Code != http.StatusOK {
		t.Fatalf("First webhook call failed with %d: %s", whW1.Code, whW1.Body.String())
	}

	var currentTx domain.Transaction
	db.First(&currentTx, "invoice_no = ?", invoiceNo)

	var initialCommCount int64
	db.Model(&domain.Commission{}).Where("transaction_id = ?", currentTx.ID).Count(&initialCommCount)
	if initialCommCount != 5 {
		t.Fatalf("Expected 5 commission records, got %d", initialCommCount)
	}

	// Replay Attack: Send the exact same webhook 3 more times
	for i := 1; i <= 3; i++ {
		whReqReplay, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewBuffer(whBody))
		whReqReplay.Header.Set("Content-Type", "application/json")
		whReqReplay.Header.Set("X-Signature", validSig)
		whWReplay := httptest.NewRecorder()
		router.ServeHTTP(whWReplay, whReqReplay)

		if whWReplay.Code != http.StatusOK {
			t.Errorf("Replay webhook %d expected 200 OK, got %d: %s", i, whWReplay.Code, whWReplay.Body.String())
		}
	}

	// Verify no double commission or double spending occurred
	var finalCommCount int64
	db.Model(&domain.Commission{}).Where("transaction_id = ?", currentTx.ID).Count(&finalCommCount)
	if finalCommCount != initialCommCount {
		t.Errorf("Idempotency violation! Expected %d commissions, but found %d", initialCommCount, finalCommCount)
	}
}

func TestPayment_ManualATM_OCR_DeteksiNominal(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "ocr_manual")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	token := getAuthToken(t, router, buyerUser.Email)

	// Create DP
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodManualATM,
		PaymentChannel: "MANUAL_BSI",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+token)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	invoiceNo := dpResp.Data.(map[string]interface{})["invoice_no"].(string)

	receiptText := `
========================================
       BANK SYARIAH INDONESIA
       BUKTI TRANSFER M-BANKING
========================================
Tanggal     : 24/11/2026 15:30:00
No. Ref     : BSI-TRANSFER-889977
Pengirim    : MUHAMMAD RIZKY
Bank Tujuan : BANK SYARIAH INDONESIA
Nominal     : Rp 1.000.000
Status      : TRANSAKSI BERHASIL
========================================
`

	manualPayload := domain.ManualPaymentConfirmRequest{
		InvoiceNo:         invoiceNo,
		SenderBank:        "BSI",
		SenderAccountName: "MUHAMMAD RIZKY",
		TransferAmount:    1000000.00,
		ReceiptText:       receiptText,
	}
	body, _ := json.Marshal(manualPayload)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/manual-confirm", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for manual payment confirmation, got %d: %s", w.Code, w.Body.String())
	}

	var resp utils.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp.Data.(map[string]interface{})

	if data["status"].(string) != domain.ManualStatusPending {
		t.Errorf("Expected confirmation status 'pending', got %s", data["status"])
	}

	ocrData := data["ocr_extracted_data"].(map[string]interface{})
	if ocrData["detected_amount"].(float64) != 1000000.00 {
		t.Errorf("Expected detected amount 1000000, got %.2f", ocrData["detected_amount"].(float64))
	}
	if !ocrData["amount_matched"].(bool) {
		t.Errorf("Expected amount_matched to be true")
	}
	if ocrData["detected_bank"].(string) != "BSI" {
		t.Errorf("Expected detected bank BSI, got %s", ocrData["detected_bank"])
	}
	if ocrData["confidence_score"].(float64) < 0.80 {
		t.Errorf("Expected confidence_score >= 0.80, got %.2f", ocrData["confidence_score"].(float64))
	}
}

func TestPayment_FinanceAdmin_Approval_Trigger5Pos(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "finance_appr")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	tokenBuyer := getAuthToken(t, router, buyerUser.Email)
	tokenFinance := getAuthToken(t, router, "finance@anidartravel.com")

	// 1. Buyer creates DP & Submits Manual Confirmation
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodManualATM,
		PaymentChannel: "MANUAL_BCA",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+tokenBuyer)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	invoiceNo := dpResp.Data.(map[string]interface{})["invoice_no"].(string)

	manualPayload := domain.ManualPaymentConfirmRequest{
		InvoiceNo:         invoiceNo,
		SenderBank:        "BCA",
		SenderAccountName: "SITI NURHALIZA",
		TransferAmount:    1000000.00,
		ReceiptText:       "ATM BCA TRANSFER Rp 1.000.000 STATUS BERHASIL REF: FT99881122",
	}
	mBody, _ := json.Marshal(manualPayload)
	mReq, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/manual-confirm", bytes.NewBuffer(mBody))
	mReq.Header.Set("Content-Type", "application/json")
	mReq.Header.Set("Authorization", "Bearer "+tokenBuyer)
	mW := httptest.NewRecorder()
	router.ServeHTTP(mW, mReq)

	var mResp utils.Response
	_ = json.Unmarshal(mW.Body.Bytes(), &mResp)
	confID := mResp.Data.(map[string]interface{})["id"].(string)

	// 2. Finance Admin lists pending manual confirmations
	listReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/payments/manual", nil)
	listReq.Header.Set("Authorization", "Bearer "+tokenFinance)
	listW := httptest.NewRecorder()
	router.ServeHTTP(listW, listReq)

	if listW.Code != http.StatusOK {
		t.Fatalf("Finance list pending failed with %d: %s", listW.Code, listW.Body.String())
	}

	// 3. Finance Admin approves manual payment
	apprPayload := domain.ApprovePaymentRequest{
		AdminNotes: "Struk transfer ATM BCA Rp 1.000.000 valid dan mutasi rekening verified",
	}
	apprBody, _ := json.Marshal(apprPayload)
	apprReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/payments/manual/%s/approve", confID), bytes.NewBuffer(apprBody))
	apprReq.Header.Set("Content-Type", "application/json")
	apprReq.Header.Set("Authorization", "Bearer "+tokenFinance)
	apprW := httptest.NewRecorder()
	router.ServeHTTP(apprW, apprReq)

	if apprW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for finance approval, got %d: %s", apprW.Code, apprW.Body.String())
	}

	// 4. Verify manual confirmation status is 'approved'
	var conf domain.ManualPaymentConfirmation
	db.First(&conf, "id = ?", confID)
	if conf.Status != domain.ManualStatusApproved {
		t.Errorf("Expected confirmation status 'approved', got %s", conf.Status)
	}
	if conf.VerifiedBy == nil {
		t.Errorf("Expected verified_by to be set with finance admin ID")
	}

	// 5. Verify transaction is 'paid' and 5 pos commissions distributed
	var tx domain.Transaction
	db.First(&tx, "id = ?", conf.TransactionID)
	if tx.PaymentStatus != domain.PaymentStatusPaid {
		t.Errorf("Expected transaction status 'paid', got %s", tx.PaymentStatus)
	}

	var commCount int64
	db.Model(&domain.Commission{}).Where("transaction_id = ?", tx.ID).Count(&commCount)
	if commCount != 5 {
		t.Errorf("Expected 5 commission records after finance approval, got %d", commCount)
	}
}

func TestPayment_FinanceAdmin_Rejection(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "finance_reject")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	tokenBuyer := getAuthToken(t, router, buyerUser.Email)
	tokenFinance := getAuthToken(t, router, "finance@anidartravel.com")

	// 1. Buyer creates DP & submits manual payment
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodManualATM,
		PaymentChannel: "MANUAL_MANDIRI",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+tokenBuyer)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	invoiceNo := dpResp.Data.(map[string]interface{})["invoice_no"].(string)

	manualPayload := domain.ManualPaymentConfirmRequest{
		InvoiceNo:         invoiceNo,
		SenderBank:        "MANDIRI",
		SenderAccountName: "UNKNOWN SENDER",
		TransferAmount:    1000000.00,
		ReceiptText:       "STRUK PALSU / TIDAK VALID",
	}
	mBody, _ := json.Marshal(manualPayload)
	mReq, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/manual-confirm", bytes.NewBuffer(mBody))
	mReq.Header.Set("Content-Type", "application/json")
	mReq.Header.Set("Authorization", "Bearer "+tokenBuyer)
	mW := httptest.NewRecorder()
	router.ServeHTTP(mW, mReq)

	var mResp utils.Response
	_ = json.Unmarshal(mW.Body.Bytes(), &mResp)
	confID := mResp.Data.(map[string]interface{})["id"].(string)

	// 2. Finance Admin rejects manual payment
	rejectPayload := domain.RejectPaymentRequest{
		Reason: "Bukti transfer tidak terbaca dan tidak ditemukan pada mutasi bank rekening penampung",
	}
	rejBody, _ := json.Marshal(rejectPayload)
	rejReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/payments/manual/%s/reject", confID), bytes.NewBuffer(rejBody))
	rejReq.Header.Set("Content-Type", "application/json")
	rejReq.Header.Set("Authorization", "Bearer "+tokenFinance)
	rejW := httptest.NewRecorder()
	router.ServeHTTP(rejW, rejReq)

	if rejW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for rejection, got %d: %s", rejW.Code, rejW.Body.String())
	}

	// 3. Verify manual confirmation status is 'rejected'
	var conf domain.ManualPaymentConfirmation
	db.First(&conf, "id = ?", confID)
	if conf.Status != domain.ManualStatusRejected {
		t.Errorf("Expected confirmation status 'rejected', got %s", conf.Status)
	}
	if conf.AdminNotes != rejectPayload.Reason {
		t.Errorf("Expected admin notes to equal rejection reason, got %s", conf.AdminNotes)
	}

	// 4. Verify transaction status is 'rejected'
	var tx domain.Transaction
	db.First(&tx, "id = ?", conf.TransactionID)
	if tx.PaymentStatus != domain.PaymentStatusRejected {
		t.Errorf("Expected transaction status 'rejected', got %s", tx.PaymentStatus)
	}

	// 5. Ensure NO commissions were distributed
	var commCount int64
	db.Model(&domain.Commission{}).Where("transaction_id = ?", tx.ID).Count(&commCount)
	if commCount != 0 {
		t.Errorf("Expected 0 commissions for rejected transaction, got %d", commCount)
	}
}

func TestPayment_RBAC_AgentForbiddenToApprove(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	_, buyerAgent := seed5LevelUplineChain(t, db, ranks, "rbac_test")

	var buyerUser domain.User
	db.First(&buyerUser, "id = ?", buyerAgent.UserID)
	tokenAgent := getAuthToken(t, router, buyerUser.Email)

	randomUUID := uuid.New().String()

	// Regular Agent attempts to list pending manual payments
	listReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/payments/manual", nil)
	listReq.Header.Set("Authorization", "Bearer "+tokenAgent)
	listW := httptest.NewRecorder()
	router.ServeHTTP(listW, listReq)

	if listW.Code != http.StatusForbidden {
		t.Errorf("Expected 403 Forbidden for agent accessing /admin/payments/manual, got %d", listW.Code)
	}

	// Regular Agent attempts to approve
	apprReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/payments/manual/%s/approve", randomUUID), bytes.NewBuffer([]byte("{}")))
	apprReq.Header.Set("Authorization", "Bearer "+tokenAgent)
	apprW := httptest.NewRecorder()
	router.ServeHTTP(apprW, apprReq)

	if apprW.Code != http.StatusForbidden {
		t.Errorf("Expected 403 Forbidden for agent approving manual payment, got %d", apprW.Code)
	}

	// Regular Agent attempts to reject
	rejReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/payments/manual/%s/reject", randomUUID), bytes.NewBuffer([]byte(`{"reason":"hacked"}`)))
	rejReq.Header.Set("Authorization", "Bearer "+tokenAgent)
	rejReq.Header.Set("Content-Type", "application/json")
	rejW := httptest.NewRecorder()
	router.ServeHTTP(rejW, rejReq)

	if rejW.Code != http.StatusForbidden {
		t.Errorf("Expected 403 Forbidden for agent rejecting manual payment, got %d", rejW.Code)
	}
}
