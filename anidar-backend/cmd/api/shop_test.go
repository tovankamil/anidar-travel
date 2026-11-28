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

func seedShopTestUser(t *testing.T, db *gorm.DB, prefix, role string, walletBalance float64) (*domain.User, *domain.Agent) {
	t.Helper()
	uid := uuid.New()
	user := &domain.User{
		ID:           uid,
		Name:         fmt.Sprintf("Shop %s %s", role, prefix),
		Email:        fmt.Sprintf("shop_%s_%s@anidartest.com", prefix, uid.String()[:8]),
		Phone:        fmt.Sprintf("0813%s", uid.String()[:8]),
		PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
		Role:         role,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("Failed to seed shop test user: %v", err)
	}

	var agent *domain.Agent
	if role == domain.RoleAgent {
		aid := uuid.New()
		agent = &domain.Agent{
			ID:                aid,
			UserID:            uid,
			ReferralCode:      fmt.Sprintf("SHP-%s-%s", prefix, aid.String()[:6]),
			RankCode:          domain.RankPB,
			HasCompletedUmrah: false,
			WalletBalance:     walletBalance,
			NIK:               fmt.Sprintf("3276%s", aid.String()[:12]),
			Status:            domain.AgentStatusActive,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}
		if err := db.Create(agent).Error; err != nil {
			t.Fatalf("Failed to seed shop test agent: %v", err)
		}
	}

	t.Cleanup(func() {
		db.Exec("DELETE FROM shop_orders WHERE user_id = ?", uid)
		if agent != nil {
			db.Exec("DELETE FROM agents WHERE id = ?", agent.ID)
		}
		db.Exec("DELETE FROM users WHERE id = ?", uid)
	})

	return user, agent
}

func seedShopTestProduct(t *testing.T, db *gorm.DB, sku string, price float64, stock int) *domain.ShopProduct {
	t.Helper()
	pid := uuid.New()
	product := &domain.ShopProduct{
		ID:          pid,
		SKU:         fmt.Sprintf("%s-%s", sku, pid.String()[:6]),
		Name:        fmt.Sprintf("Test Product %s", sku),
		Category:    "aksesoris",
		Description: "Produk uji coba toko perlengkapan",
		Price:       price,
		Stock:       stock,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("Failed to seed test product: %v", err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM shop_order_items WHERE product_id = ?", pid)
		db.Exec("DELETE FROM shop_products WHERE id = ?", pid)
	})
	return product
}

// TestShop_1_ListProducts verifies that the 6 seeded Umrah equipment products are returned.
func TestShop_1_ListProducts(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	user, agent := seedShopTestUser(t, db, "list", domain.RoleAgent, 0)

	tokenPair, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/shop/products", nil)
	req.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                 `json:"success"`
		Data    []domain.ShopProduct `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if !resp.Success || len(resp.Data) < 6 {
		t.Fatalf("Expected at least 6 seeded products, got %d", len(resp.Data))
	}

	// Verify expected seed SKUs exist
	skuSet := make(map[string]bool)
	for _, p := range resp.Data {
		skuSet[p.SKU] = true
	}
	expectedSKUs := []string{"PRD-IHRAM-001", "PRD-MUKENA-002", "PRD-KOPER-003", "PRD-SABUK-004", "PRD-BUKU-005", "PRD-PAKET-006"}
	for _, sku := range expectedSKUs {
		if !skuSet[sku] {
			t.Fatalf("Expected seeded SKU %s to be present in product list", sku)
		}
	}
}

// TestShop_2_WalletUjrohCheckout verifies checkout with wallet_ujroh deducts agent balance & product stock accurately and marks payment_status as paid.
func TestShop_2_WalletUjrohCheckout(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	user, agent := seedShopTestUser(t, db, "wallet", domain.RoleAgent, 500000.00)
	product := seedShopTestProduct(t, db, "WALLET-ITEM", 125000.00, 10)

	tokenPair, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	payload := domain.CreateShopOrderRequest{
		Items: []domain.ShopOrderItemInput{
			{ProductID: product.ID, Quantity: 2},
		},
		PaymentMethod:   domain.ShopPaymentWalletUjroh,
		ShippingAddress: "Jl. Masjid Agung No. 12, Jakarta Selatan",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/shop/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool             `json:"success"`
		Data    domain.ShopOrder `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse order response: %v", err)
	}

	if resp.Data.PaymentStatus != domain.ShopPaymentStatusPaid {
		t.Fatalf("Expected payment_status 'paid', got '%s'", resp.Data.PaymentStatus)
	}
	if resp.Data.TotalAmount != 250000.00 {
		t.Fatalf("Expected total_amount 250000.00, got %.2f", resp.Data.TotalAmount)
	}
	if len(resp.Data.Items) != 1 || resp.Data.Items[0].Quantity != 2 {
		t.Fatalf("Expected 1 order item with quantity 2, got %+v", resp.Data.Items)
	}

	// Verify DB agent balance and product stock
	var updatedAgent domain.Agent
	db.First(&updatedAgent, "id = ?", agent.ID)
	if updatedAgent.WalletBalance != 250000.00 {
		t.Fatalf("Expected remaining wallet_balance 250000.00, got %.2f", updatedAgent.WalletBalance)
	}

	var updatedProduct domain.ShopProduct
	db.First(&updatedProduct, "id = ?", product.ID)
	if updatedProduct.Stock != 8 {
		t.Fatalf("Expected remaining stock 8, got %d", updatedProduct.Stock)
	}

	// Verify GET /api/v1/shop/orders/my returns preloaded items
	myReq, _ := http.NewRequest(http.MethodGet, "/api/v1/shop/orders/my", nil)
	myReq.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	myW := httptest.NewRecorder()
	router.ServeHTTP(myW, myReq)

	if myW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK on my orders, got %d: %s", myW.Code, myW.Body.String())
	}
	var myResp struct {
		Success bool               `json:"success"`
		Data    []domain.ShopOrder `json:"data"`
	}
	if err := json.Unmarshal(myW.Body.Bytes(), &myResp); err != nil {
		t.Fatalf("Failed to parse my orders: %v", err)
	}
	if len(myResp.Data) != 1 || len(myResp.Data[0].Items) != 1 {
		t.Fatalf("Expected 1 order with 1 preloaded item, got %+v", myResp.Data)
	}
}

// TestShop_3_ConcurrencyOversellingProtection fires 10 concurrent checkouts for a product with stock=1.
// Exactly 1 must succeed and 9 must fail; stock must never go negative.
func TestShop_3_ConcurrencyOversellingProtection(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	product := seedShopTestProduct(t, db, "RACE-ITEM", 100000.00, 1)

	const workers = 10
	tokens := make([]string, workers)
	for i := 0; i < workers; i++ {
		user, agent := seedShopTestUser(t, db, fmt.Sprintf("race%d", i), domain.RoleAgent, 500000.00)
		tp, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
		if err != nil {
			t.Fatalf("Failed to generate token: %v", err)
		}
		tokens[i] = tp.AccessToken
	}

	var successCount int32
	var failCount int32
	var wg sync.WaitGroup
	startGate := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startGate

			payload := domain.CreateShopOrderRequest{
				Items: []domain.ShopOrderItemInput{
					{ProductID: product.ID, Quantity: 1},
				},
				PaymentMethod:   domain.ShopPaymentWalletUjroh,
				ShippingAddress: fmt.Sprintf("Alamat Uji Race #%d", idx),
			}
			body, _ := json.Marshal(payload)

			req, _ := http.NewRequest(http.MethodPost, "/api/v1/shop/orders", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tokens[idx])
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code == http.StatusCreated {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&failCount, 1)
			}
		}(i)
	}

	close(startGate)
	wg.Wait()

	if successCount != 1 {
		t.Fatalf("Expected EXACTLY 1 successful order under concurrency, got %d (failCount=%d)", successCount, failCount)
	}
	if failCount != workers-1 {
		t.Fatalf("Expected %d failed orders, got %d", workers-1, failCount)
	}

	var finalProduct domain.ShopProduct
	db.First(&finalProduct, "id = ?", product.ID)
	if finalProduct.Stock != 0 {
		t.Fatalf("Expected final stock 0 (never negative), got %d", finalProduct.Stock)
	}
}

// TestShop_4_AdminLogisticsAndRBACGuard verifies RBAC guard blocks regular agents (403) and allows logistics/super_admin to list & update shipping.
func TestShop_4_AdminLogisticsAndRBACGuard(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	agentUser, agent := seedShopTestUser(t, db, "rbac_agent", domain.RoleAgent, 300000.00)
	logisticsUser, _ := seedShopTestUser(t, db, "rbac_log", domain.RoleLogistics, 0)
	product := seedShopTestProduct(t, db, "LOG-ITEM", 75000.00, 5)

	agentToken, err := utils.GenerateTokenPair(agentUser.ID, &agent.ID, agentUser.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate agent token: %v", err)
	}
	logisticsToken, err := utils.GenerateTokenPair(logisticsUser.ID, nil, logisticsUser.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate logistics token: %v", err)
	}

	// 1. Agent places an order via transfer
	orderPayload := domain.CreateShopOrderRequest{
		Items:           []domain.ShopOrderItemInput{{ProductID: product.ID, Quantity: 1}},
		PaymentMethod:   domain.ShopPaymentTransfer,
		ShippingAddress: "Jl. Sudirman Kav 10, Jakarta",
	}
	orderBody, _ := json.Marshal(orderPayload)
	orderReq, _ := http.NewRequest(http.MethodPost, "/api/v1/shop/orders", bytes.NewBuffer(orderBody))
	orderReq.Header.Set("Content-Type", "application/json")
	orderReq.Header.Set("Authorization", "Bearer "+agentToken.AccessToken)
	orderW := httptest.NewRecorder()
	router.ServeHTTP(orderW, orderReq)
	if orderW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for transfer order, got %d: %s", orderW.Code, orderW.Body.String())
	}

	var createdResp struct {
		Data domain.ShopOrder `json:"data"`
	}
	_ = json.Unmarshal(orderW.Body.Bytes(), &createdResp)
	orderID := createdResp.Data.ID

	// 2. Regular agent must be rejected (403 Forbidden) on admin logistics endpoints
	t.Run("Agent rejected on admin shop endpoints", func(t *testing.T) {
		listReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/shop/orders", nil)
		listReq.Header.Set("Authorization", "Bearer "+agentToken.AccessToken)
		listW := httptest.NewRecorder()
		router.ServeHTTP(listW, listReq)
		if listW.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden for agent on GET /admin/shop/orders, got %d", listW.Code)
		}

		shipBody, _ := json.Marshal(domain.UpdateShippingRequest{
			ShippingStatus: domain.ShopShippingShipped,
			CourierName:    "JNE",
			TrackingNumber: "JNE123456",
		})
		shipReq, _ := http.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/admin/shop/orders/%s/shipping", orderID), bytes.NewBuffer(shipBody))
		shipReq.Header.Set("Content-Type", "application/json")
		shipReq.Header.Set("Authorization", "Bearer "+agentToken.AccessToken)
		shipW := httptest.NewRecorder()
		router.ServeHTTP(shipW, shipReq)
		if shipW.Code != http.StatusForbidden {
			t.Fatalf("Expected 403 Forbidden for agent on PATCH /admin/shop/orders/:id/shipping, got %d", shipW.Code)
		}
	})

	// 3. Logistics user can list orders and update shipping
	t.Run("Logistics updates shipping successfully", func(t *testing.T) {
		listReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/shop/orders", nil)
		listReq.Header.Set("Authorization", "Bearer "+logisticsToken.AccessToken)
		listW := httptest.NewRecorder()
		router.ServeHTTP(listW, listReq)
		if listW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for logistics on GET /admin/shop/orders, got %d: %s", listW.Code, listW.Body.String())
		}

		shipBody, _ := json.Marshal(domain.UpdateShippingRequest{
			ShippingStatus: domain.ShopShippingShipped,
			CourierName:    "J&T Express",
			TrackingNumber: "JT9988776655",
		})
		shipReq, _ := http.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/admin/shop/orders/%s/shipping", orderID), bytes.NewBuffer(shipBody))
		shipReq.Header.Set("Content-Type", "application/json")
		shipReq.Header.Set("Authorization", "Bearer "+logisticsToken.AccessToken)
		shipW := httptest.NewRecorder()
		router.ServeHTTP(shipW, shipReq)
		if shipW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for logistics shipping update, got %d: %s", shipW.Code, shipW.Body.String())
		}

		var shipResp struct {
			Success bool             `json:"success"`
			Data    domain.ShopOrder `json:"data"`
		}
		if err := json.Unmarshal(shipW.Body.Bytes(), &shipResp); err != nil {
			t.Fatalf("Failed to parse shipping update response: %v", err)
		}
		if shipResp.Data.ShippingStatus != domain.ShopShippingShipped ||
			shipResp.Data.CourierName != "J&T Express" ||
			shipResp.Data.TrackingNumber != "JT9988776655" {
			t.Fatalf("Unexpected shipping fields after update: %+v", shipResp.Data)
		}
	})
}
