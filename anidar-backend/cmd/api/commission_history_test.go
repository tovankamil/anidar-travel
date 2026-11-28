package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"
)

func TestCommissionHistory_AutoAndManualAndRBAC(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	// 1. Seed 5-level upline chain (all PB) + Buyer 1 (for Auto VA) and Buyer 2 (for Manual ATM)
	ranks := [5]string{domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB, domain.RankPB}
	agents, buyer1 := seed5LevelUplineChain(t, db, ranks, "hist_auto")
	g1Agent := agents[4] // Direct Sponsor (G1)

	var buyer1User, g1User domain.User
	db.First(&buyer1User, "id = ?", buyer1.UserID)
	db.First(&g1User, "id = ?", g1Agent.UserID)

	buyer1Token := getAuthToken(t, router, buyer1User.Email)
	g1Token := getAuthToken(t, router, g1User.Email)
	adminToken := getAuthToken(t, router, "superadmin@anidartravel.com")
	financeToken := getAuthToken(t, router, "finance@anidartravel.com")

	// 2. Execute Automatic Payment (gateway_va + simulate-payment)
	autoBreakdown := executeDPAndSimulate(t, router, buyer1Token, buyer1)
	if autoBreakdown.InvoiceNo == "" {
		t.Fatalf("Expected non-empty invoice_no from auto simulation")
	}

	// 3. Execute Manual Payment (CreateDP manual_atm -> SubmitManualConfirm -> ApproveManualPayment by Finance)
	dpPayload := domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodManualATM,
		PaymentChannel: "MANUAL_BSI",
	}
	dpBody, _ := json.Marshal(dpPayload)
	dpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpBody))
	dpReq.Header.Set("Content-Type", "application/json")
	dpReq.Header.Set("Authorization", "Bearer "+buyer1Token)
	dpW := httptest.NewRecorder()
	router.ServeHTTP(dpW, dpReq)
	if dpW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for manual DP, got %d: %s", dpW.Code, dpW.Body.String())
	}

	var dpResp utils.Response
	_ = json.Unmarshal(dpW.Body.Bytes(), &dpResp)
	dpData := dpResp.Data.(map[string]interface{})
	manualTxID := dpData["transaction_id"].(string)
	manualInvoiceNo := dpData["invoice_no"].(string)

	confirmPayload := domain.ManualPaymentConfirmRequest{
		TransactionID:     manualTxID,
		InvoiceNo:         manualInvoiceNo,
		SenderBank:        "BSI",
		SenderAccountName: buyer1User.Name,
		TransferAmount:    1000000.00,
		TransferTime:      time.Now(),
		ReceiptText:       "TRANSFER BERHASIL BSI RP 1.000.000",
	}
	confBody, _ := json.Marshal(confirmPayload)
	confReq, _ := http.NewRequest(http.MethodPost, "/api/v1/payments/manual-confirm", bytes.NewBuffer(confBody))
	confReq.Header.Set("Content-Type", "application/json")
	confReq.Header.Set("Authorization", "Bearer "+buyer1Token)
	confW := httptest.NewRecorder()
	router.ServeHTTP(confW, confReq)
	if confW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for manual-confirm, got %d: %s", confW.Code, confW.Body.String())
	}

	var confResp utils.Response
	_ = json.Unmarshal(confW.Body.Bytes(), &confResp)
	confData := confResp.Data.(map[string]interface{})
	confID := confData["id"].(string)

	approveBody, _ := json.Marshal(domain.ApprovePaymentRequest{AdminNotes: "Mutasi BSI cocok"})
	appReq, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/payments/manual/"+confID+"/approve", bytes.NewBuffer(approveBody))
	appReq.Header.Set("Content-Type", "application/json")
	appReq.Header.Set("Authorization", "Bearer "+financeToken)
	appW := httptest.NewRecorder()
	router.ServeHTTP(appW, appReq)
	if appW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for manual approve, got %d: %s", appW.Code, appW.Body.String())
	}

	// 4. Test RBAC: regular agent MUST get 403 Forbidden on /api/v1/admin/commissions/history
	t.Run("RBAC: Agent rejected 403 on admin commission history", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/commissions/history", nil)
		req.Header.Set("Authorization", "Bearer "+g1Token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Expected 403 Forbidden for agent, got %d: %s", w.Code, w.Body.String())
		}
	})

	// 5. Test Admin/Finance History Endpoint
	t.Run("Admin & Finance see both Auto and Manual DP bonus history", func(t *testing.T) {
		for _, tok := range []string{adminToken, financeToken} {
			req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/commissions/history?page=1&limit=20&search="+buyer1User.Email, nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK, got %d: %s", w.Code, w.Body.String())
			}

			var resp struct {
				Success bool                               `json:"success"`
				Data    domain.AdminDPBonusHistoryResponse `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("Failed to unmarshal admin history response: %v", err)
			}

			if resp.Data.Total < 2 || len(resp.Data.Items) < 2 {
				t.Fatalf("Expected at least 2 items for buyer1, got total=%d len=%d", resp.Data.Total, len(resp.Data.Items))
			}

			if resp.Data.Summary.TotalPaidDPCount < 2 {
				t.Errorf("Expected summary total_paid_dp_count >= 2, got %d", resp.Data.Summary.TotalPaidDPCount)
			}

			var foundAuto, foundManual bool
			for _, item := range resp.Data.Items {
				if item.PayerName != buyer1User.Name {
					t.Errorf("Expected payer_name %q, got %q", buyer1User.Name, item.PayerName)
				}
				if item.Pos1Savings != 100000 || item.Pos2Merchandise != 350000 || item.Pos3RewardPool != 50000 || item.TotalCommissions != 500000 {
					t.Errorf("Unexpected 5-pos split for %s: pos1=%.0f pos2=%.0f pos3=%.0f comm=%.0f",
						item.InvoiceNo, item.Pos1Savings, item.Pos2Merchandise, item.Pos3RewardPool, item.TotalCommissions)
				}
				if len(item.Commissions) != 5 {
					t.Errorf("Expected 5 G1-G5 beneficiaries for %s, got %d", item.InvoiceNo, len(item.Commissions))
				}

				if item.InvoiceNo == autoBreakdown.InvoiceNo {
					foundAuto = true
					if item.PaymentSourceLabel != "Otomatis Sistem (VA/QRIS)" {
						t.Errorf("Expected auto payment_source_label, got %q", item.PaymentSourceLabel)
					}
				}
				if item.InvoiceNo == manualInvoiceNo {
					foundManual = true
					if !strings.HasPrefix(item.PaymentSourceLabel, "Manual (Approval Finance") {
						t.Errorf("Expected manual payment_source_label, got %q", item.PaymentSourceLabel)
					}
				}
			}

			if !foundAuto || !foundManual {
				t.Errorf("Missing expected invoices in admin history: foundAuto=%v foundManual=%v", foundAuto, foundManual)
			}
		}
	})

	// 6. Test Agent Bonus History Endpoint (G1 Direct Sponsor)
	t.Run("Agent sees personal G1 bonus history with invoice, payer, and source", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/agents/commissions/history?page=1&limit=20", nil)
		req.Header.Set("Authorization", "Bearer "+g1Token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for agent commission history, got %d: %s", w.Code, w.Body.String())
		}

		var resp struct {
			Success bool                             `json:"success"`
			Data    domain.AgentBonusHistoryResponse `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("Failed to unmarshal agent history response: %v", err)
		}

		if resp.Data.Total < 2 || len(resp.Data.Items) < 2 {
			t.Fatalf("Expected at least 2 agent bonus items, got total=%d len=%d", resp.Data.Total, len(resp.Data.Items))
		}

		var foundAuto, foundManual bool
		for _, item := range resp.Data.Items {
			if item.GenerationLevel != 1 || item.Amount != 250000 {
				t.Errorf("Expected G1 bonus Rp 250.000, got G%d Rp %.0f", item.GenerationLevel, item.Amount)
			}
			if item.PayerName != buyer1User.Name {
				t.Errorf("Expected payer_name %q, got %q", buyer1User.Name, item.PayerName)
			}
			if item.InvoiceNo == autoBreakdown.InvoiceNo {
				foundAuto = true
				if item.PaymentSourceLabel != "Otomatis Sistem" {
					t.Errorf("Expected 'Otomatis Sistem', got %q", item.PaymentSourceLabel)
				}
			}
			if item.InvoiceNo == manualInvoiceNo {
				foundManual = true
				if item.PaymentSourceLabel != "Manual Transfer" {
					t.Errorf("Expected 'Manual Transfer', got %q", item.PaymentSourceLabel)
				}
			}
		}

		if !foundAuto || !foundManual {
			t.Errorf("Missing expected invoices in agent history: foundAuto=%v foundManual=%v", foundAuto, foundManual)
		}
	})
}
