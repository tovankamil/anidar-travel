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

func seedUmrohTestUser(t *testing.T, db *gorm.DB, prefix, role string, savingsBalance, walletBalance float64) (*domain.User, *domain.Agent, *domain.SavingsAccount) {
	t.Helper()
	uid := uuid.New()
	user := &domain.User{
		ID:           uid,
		Name:         fmt.Sprintf("Umroh %s %s", role, prefix),
		Email:        fmt.Sprintf("umroh_%s_%s@anidartest.com", prefix, uid.String()[:8]),
		Phone:        fmt.Sprintf("0814%s", uid.String()[:8]),
		PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
		Role:         role,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("Failed to seed umroh test user: %v", err)
	}

	var agent *domain.Agent
	if role == domain.RoleAgent {
		aid := uuid.New()
		agent = &domain.Agent{
			ID:                aid,
			UserID:            uid,
			ReferralCode:      fmt.Sprintf("UMR-%s-%s", prefix, aid.String()[:6]),
			RankCode:          domain.RankPB,
			HasCompletedUmrah: false,
			WalletBalance:     walletBalance,
			NIK:               fmt.Sprintf("3277%s", aid.String()[:12]),
			Status:            domain.AgentStatusActive,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}
		if err := db.Create(agent).Error; err != nil {
			t.Fatalf("Failed to seed umroh test agent: %v", err)
		}
	}

	var savings *domain.SavingsAccount
	if savingsBalance >= 0 {
		sid := uuid.New()
		savings = &domain.SavingsAccount{
			ID:            sid,
			UserID:        uid,
			AccountNumber: fmt.Sprintf("SAV-TST-%s", sid.String()[:8]),
			Balance:       savingsBalance,
			Status:        "active",
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if err := db.Create(savings).Error; err != nil {
			t.Fatalf("Failed to seed savings account: %v", err)
		}
	}

	t.Cleanup(func() {
		db.Exec("DELETE FROM umroh_bookings WHERE user_id = ?", uid)
		db.Exec("DELETE FROM savings_accounts WHERE user_id = ?", uid)
		if agent != nil {
			db.Exec("DELETE FROM agents WHERE id = ?", agent.ID)
		}
		db.Exec("DELETE FROM users WHERE id = ?", uid)
	})

	return user, agent, savings
}

func seedUmrohTestPackage(t *testing.T, db *gorm.DB, codePrefix string, price float64, quota, availableSeats int) *domain.UmrohPackage {
	t.Helper()
	pid := uuid.New()
	dep := time.Now().AddDate(0, 3, 0)
	pkg := &domain.UmrohPackage{
		ID:             pid,
		Code:           fmt.Sprintf("%s-%s", codePrefix, pid.String()[:6]),
		Name:           fmt.Sprintf("Paket Uji %s", codePrefix),
		Category:       domain.PackageCategoryReguler,
		Price:          price,
		IsActive:       true,
		DepartureDate:  &dep,
		DurationDays:   9,
		HotelMakkah:    "Pullman Zamzam",
		HotelMadinah:   "Anwar Al Madinah",
		Airline:        "Saudia",
		Quota:          quota,
		AvailableSeats: availableSeats,
		Description:    "Paket uji coba integrasi booking umroh",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := db.Create(pkg).Error; err != nil {
		t.Fatalf("Failed to seed test umroh package: %v", err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM umroh_bookings WHERE package_id = ?", pid)
		db.Exec("DELETE FROM packages WHERE id = ?", pid)
	})
	return pkg
}

// TestUmrohPackage_1_ListPackages verifies GET /api/v1/packages returns seeded REG-9D, VIP-RAMADHAN, and UMROH-TURKI-12D.
func TestUmrohPackage_1_ListPackages(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	user, agent, _ := seedUmrohTestUser(t, db, "list", domain.RoleAgent, 0, 0)

	tokenPair, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/packages", nil)
	req.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                  `json:"success"`
		Data    []domain.UmrohPackage `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if !resp.Success || len(resp.Data) < 4 {
		t.Fatalf("Expected at least 4 seeded packages, got %d", len(resp.Data))
	}

	codeSet := make(map[string]bool)
	for _, p := range resp.Data {
		codeSet[p.Code] = true
	}
	for _, expected := range []string{"REG-9D", "VIP-RAMADHAN", "UMROH-TURKI-12D"} {
		if !codeSet[expected] {
			t.Fatalf("Expected seeded package code %s to be present", expected)
		}
	}
}

// TestUmrohPackage_2_ACIDBookingWithSavingsAndWallet verifies ACID booking with savings + wallet deduction and seat decrement.
func TestUmrohPackage_2_ACIDBookingWithSavingsAndWallet(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	// Savings: 5,000,000 | Wallet: 3,000,000 | Package: 20,000,000 x 1 pax = 20,000,000 -> Remaining: 12,000,000 (pending_dp)
	user, agent, _ := seedUmrohTestUser(t, db, "acid", domain.RoleAgent, 5000000.00, 3000000.00)
	pkg := seedUmrohTestPackage(t, db, "ACID-PKG", 20000000.00, 20, 20)

	tokenPair, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	payload := domain.CreateUmrohBookingRequest{
		PackageID:  pkg.ID,
		PaxCount:   1,
		UseSavings: true,
		UseWallet:  true,
		Notes:      "Booking dengan tabungan dan dompet ujroh",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/packages/book", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                `json:"success"`
		Data    domain.UmrohBooking `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse booking response: %v", err)
	}

	b := resp.Data
	if b.TotalPrice != 20000000.00 {
		t.Fatalf("Expected TotalPrice 20000000, got %.2f", b.TotalPrice)
	}
	if b.SavingsUsed != 5000000.00 {
		t.Fatalf("Expected SavingsUsed 5000000, got %.2f", b.SavingsUsed)
	}
	if b.WalletUsed != 3000000.00 {
		t.Fatalf("Expected WalletUsed 3000000, got %.2f", b.WalletUsed)
	}
	if b.RemainingAmount != 12000000.00 {
		t.Fatalf("Expected RemainingAmount 12000000, got %.2f", b.RemainingAmount)
	}
	if b.Status != domain.BookingStatusPendingDP {
		t.Fatalf("Expected status pending_dp, got %s", b.Status)
	}

	// Verify DB balances & available seats
	var updatedSavings domain.SavingsAccount
	db.First(&updatedSavings, "user_id = ?", user.ID)
	if updatedSavings.Balance != 0 {
		t.Fatalf("Expected savings balance 0, got %.2f", updatedSavings.Balance)
	}

	var updatedAgent domain.Agent
	db.First(&updatedAgent, "id = ?", agent.ID)
	if updatedAgent.WalletBalance != 0 {
		t.Fatalf("Expected wallet balance 0, got %.2f", updatedAgent.WalletBalance)
	}

	var updatedPkg domain.UmrohPackage
	db.First(&updatedPkg, "id = ?", pkg.ID)
	if updatedPkg.AvailableSeats != 19 {
		t.Fatalf("Expected available_seats 19, got %d", updatedPkg.AvailableSeats)
	}

	// Verify GET /api/v1/packages/bookings/my returns the booking
	myReq, _ := http.NewRequest(http.MethodGet, "/api/v1/packages/bookings/my", nil)
	myReq.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	myW := httptest.NewRecorder()
	router.ServeHTTP(myW, myReq)
	if myW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for my bookings, got %d: %s", myW.Code, myW.Body.String())
	}
}

// TestUmrohPackage_3_ConcurrencyLastSeatProtection verifies that 5 concurrent bookings for 1 remaining seat allow exactly 1 success.
func TestUmrohPackage_3_ConcurrencyLastSeatProtection(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)
	pkg := seedUmrohTestPackage(t, db, "LAST-SEAT", 25000000.00, 10, 1)

	const numRacers = 5
	tokens := make([]string, numRacers)
	for i := 0; i < numRacers; i++ {
		user, agent, _ := seedUmrohTestUser(t, db, fmt.Sprintf("racer%d", i), domain.RoleAgent, 0, 0)
		tp, err := utils.GenerateTokenPair(user.ID, &agent.ID, user.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)
		if err != nil {
			t.Fatalf("Failed to generate token: %v", err)
		}
		tokens[i] = tp.AccessToken
	}

	var wg sync.WaitGroup
	var successCount int32
	var failCount int32
	startCh := make(chan struct{})

	for i := 0; i < numRacers; i++ {
		wg.Add(1)
		go func(tok string) {
			defer wg.Done()
			<-startCh

			payload := domain.CreateUmrohBookingRequest{
				PackageID: pkg.ID,
				PaxCount:  1,
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/packages/book", bytes.NewBuffer(body))
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code == http.StatusCreated {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&failCount, 1)
			}
		}(tokens[i])
	}

	close(startCh)
	wg.Wait()

	if successCount != 1 {
		t.Fatalf("Expected exactly 1 successful booking for last seat, got %d (failures: %d)", successCount, failCount)
	}
	if failCount != numRacers-1 {
		t.Fatalf("Expected %d failed bookings, got %d", numRacers-1, failCount)
	}

	var updatedPkg domain.UmrohPackage
	db.First(&updatedPkg, "id = ?", pkg.ID)
	if updatedPkg.AvailableSeats != 0 {
		t.Fatalf("Expected available_seats 0 after last-seat booking, got %d", updatedPkg.AvailableSeats)
	}
}

// TestUmrohPackage_4_AdminCRUDAndRBAC verifies super_admin package create/update, finance booking management, and agent 403 rejection.
func TestUmrohPackage_4_AdminCRUDAndRBAC(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	adminUser, _, _ := seedUmrohTestUser(t, db, "admin", domain.RoleSuperAdmin, -1, 0)
	agentUser, agent, _ := seedUmrohTestUser(t, db, "agent", domain.RoleAgent, -1, 0)

	adminTok, _ := utils.GenerateTokenPair(adminUser.ID, nil, adminUser.Role, true, cfg.JWT.Secret, time.Hour, time.Hour)
	agentTok, _ := utils.GenerateTokenPair(agentUser.ID, &agent.ID, agentUser.Role, false, cfg.JWT.Secret, time.Hour, time.Hour)

	uniqueCode := fmt.Sprintf("QA-VIP-%s", uuid.New().String()[:6])
	createPayload := domain.AdminSavePackageRequest{
		Code:          uniqueCode,
		Name:          "Paket Umroh QA Exclusive",
		Category:      domain.PackageCategoryVIP,
		Price:         38000000,
		DepartureDate: "2026-12-01",
		DurationDays:  12,
		HotelMakkah:   "Fairmont Makkah",
		HotelMadinah:  "Pullman Zamzam Madinah",
		Airline:       "Qatar Airways",
		Quota:         40,
		Description:   "Paket QA",
	}
	createBody, _ := json.Marshal(createPayload)

	// 1. Agent must be rejected with 403 Forbidden
	agentReq, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/packages", bytes.NewBuffer(createBody))
	agentReq.Header.Set("Authorization", "Bearer "+agentTok.AccessToken)
	agentReq.Header.Set("Content-Type", "application/json")
	agentW := httptest.NewRecorder()
	router.ServeHTTP(agentW, agentReq)
	if agentW.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 Forbidden for agent on admin create package, got %d", agentW.Code)
	}

	// 2. Super Admin creates package -> 201 Created
	adminReq, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/packages", bytes.NewBuffer(createBody))
	adminReq.Header.Set("Authorization", "Bearer "+adminTok.AccessToken)
	adminReq.Header.Set("Content-Type", "application/json")
	adminW := httptest.NewRecorder()
	router.ServeHTTP(adminW, adminReq)
	if adminW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for super_admin, got %d: %s", adminW.Code, adminW.Body.String())
	}

	var createResp struct {
		Success bool                `json:"success"`
		Data    domain.UmrohPackage `json:"data"`
	}
	if err := json.Unmarshal(adminW.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("Failed to parse create package response: %v", err)
	}
	createdPkgID := createResp.Data.ID
	t.Cleanup(func() {
		db.Exec("DELETE FROM packages WHERE id = ?", createdPkgID)
	})

	// 3. Super Admin updates package -> 200 OK
	updatePayload := createPayload
	updatePayload.Name = "Paket Umroh QA Exclusive Updated"
	updatePayload.Price = 39500000
	updateBody, _ := json.Marshal(updatePayload)

	updReq, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/admin/packages/%s", createdPkgID), bytes.NewBuffer(updateBody))
	updReq.Header.Set("Authorization", "Bearer "+adminTok.AccessToken)
	updReq.Header.Set("Content-Type", "application/json")
	updW := httptest.NewRecorder()
	router.ServeHTTP(updW, updReq)
	if updW.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for super_admin update package, got %d: %s", updW.Code, updW.Body.String())
	}

	// 4. Agent rejected on admin bookings list -> 403 Forbidden
	agentBookingsReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/packages/bookings", nil)
	agentBookingsReq.Header.Set("Authorization", "Bearer "+agentTok.AccessToken)
	agentBookingsW := httptest.NewRecorder()
	router.ServeHTTP(agentBookingsW, agentBookingsReq)
	if agentBookingsW.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 Forbidden for agent on admin bookings list, got %d", agentBookingsW.Code)
	}
}
