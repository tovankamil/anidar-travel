package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/database"
	httpDelivery "anidar-backend/internal/delivery/http"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/ocr"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func setupPassportFraudTestEngine(t *testing.T) (*gin.Engine, *config.Config, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	if _, err := os.Stat(".env"); err != nil {
		if _, err := os.Stat("anidar-backend/.env"); err == nil {
			_ = os.Chdir("anidar-backend")
		} else {
			_ = os.Chdir("../../")
		}
	}
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	dbInstance, err := database.Connect(&cfg.Database)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	validHash := "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK"
	dbInstance.DB.Exec("UPDATE users SET password_hash = ? WHERE email IN ('superadmin@anidartravel.com', 'finance@anidartravel.com', 'logistics@anidartravel.com', 'pusat@anidartravel.com')", validHash)

	userRepo := postgres.NewUserRepository(dbInstance.DB)
	agentRepo := postgres.NewAgentRepository(dbInstance.DB)
	passportFraudRepo := postgres.NewPassportFraudRepository(dbInstance.DB)

	passportFraudService := service.NewPassportFraudService(passportFraudRepo)
	authService := service.NewAuthService(cfg, userRepo, agentRepo, dbInstance.DB)
	authService.SetPassportFraudService(passportFraudService)

	authHandler := httpDelivery.NewAuthHandler(authService)
	passportFraudHandler := httpDelivery.NewPassportFraudHandler(passportFraudService)

	router := gin.New()
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	apiV1 := router.Group("/api/v1")
	{
		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		protected := apiV1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			passportGroup := protected.Group("/passports")
			{
				passportGroup.POST("/parse-mrz", passportFraudHandler.ParseMRZ)
				passportGroup.GET("/my", passportFraudHandler.GetMyPassports)
			}

			adminGroup := protected.Group("/admin")
			adminGroup.Use(middleware.RequireRoles("super_admin"))
			{
				adminGroup.GET("/fraud-logs", passportFraudHandler.ListFraudLogs)
				adminGroup.POST("/fraud-logs/:id/unblock", passportFraudHandler.UnblockDevice)
			}
		}
	}

	return router, cfg, dbInstance.DB
}

func buildValidTD3MRZ(passportNo, surname, givenNames, dobYYMMDD, expiryYYMMDD string) string {
	pad := func(s string, length int) string {
		if len(s) >= length {
			return s[:length]
		}
		for len(s) < length {
			s += "<"
		}
		return s
	}

	line1 := "P<IDN" + pad(surname+"<<"+givenNames, 39)
	pField := pad(passportNo, 9)
	pCD, _ := ocr.ComputeICAO9303CheckDigit(pField)
	dCD, _ := ocr.ComputeICAO9303CheckDigit(dobYYMMDD)
	eCD, _ := ocr.ComputeICAO9303CheckDigit(expiryYYMMDD)
	persField := pad("", 14)
	persCD, _ := ocr.ComputeICAO9303CheckDigit(persField)
	compInput := fmt.Sprintf("%s%d%s%d%s%d%s%d", pField, pCD, dobYYMMDD, dCD, expiryYYMMDD, eCD, persField, persCD)
	compCD, _ := ocr.ComputeICAO9303CheckDigit(compInput)

	line2 := fmt.Sprintf("%s%dIDN%s%dM%s%d%s%d%d",
		pField, pCD, dobYYMMDD, dCD, expiryYYMMDD, eCD, persField, persCD, compCD)
	return line1 + "\n" + line2
}

func registerTestAgentWithDevice(t *testing.T, router *gin.Engine, suffix, nik, deviceFP string) *httptest.ResponseRecorder {
	t.Helper()
	payload := map[string]interface{}{
		"name":                "Mitra Fraud Test " + suffix,
		"email":               fmt.Sprintf("fraud_%s@anidartravel.com", suffix),
		"phone":               fmt.Sprintf("0813%s", suffix[:8]),
		"password":            "SecretPass123!",
		"nik":                 nik,
		"bank_name":           "BSI",
		"bank_account_number": "7001234567",
		"bank_account_holder": "Mitra Fraud Test",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if deviceFP != "" {
		req.Header.Set("X-Device-Fingerprint", deviceFP)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestPassport_ParseMRZ_EligibleAndIneligible(t *testing.T) {
	router, _, db := setupPassportFraudTestEngine(t)

	suffix := fmt.Sprintf("%08d", time.Now().UnixNano()%100000000)
	nik := fmt.Sprintf("320101%s01", suffix)

	regW := registerTestAgentWithDevice(t, router, "p"+suffix, nik, "")
	if regW.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", regW.Code, regW.Body.String())
	}

	var regResp struct {
		Data domain.LoginResponse `json:"data"`
	}
	_ = json.Unmarshal(regW.Body.Bytes(), &regResp)
	token := regResp.Data.AccessToken
	userID := regResp.Data.User.ID

	t.Cleanup(func() {
		db.Exec("DELETE FROM jamaah_passports WHERE user_id = ?", userID)
		db.Exec("DELETE FROM agents WHERE user_id = ?", userID)
		db.Exec("DELETE FROM users WHERE id = ?", userID)
	})

	// 1. Valid passport (> 6 months from today -> eligible)
	eligibleExpiry := time.Now().AddDate(2, 0, 0).Format("060102")
	passportNo1 := "E" + suffix[:7]
	mrzEligible := buildValidTD3MRZ(passportNo1, "HIDAYAT", "TAUFIK", "880510", eligibleExpiry)

	body1, _ := json.Marshal(domain.ParsePassportMRZRequest{MRZText: mrzEligible})
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/passports/parse-mrz", bytes.NewReader(body1))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+token)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for eligible MRZ, got %d: %s", w1.Code, w1.Body.String())
	}

	var resp1 struct {
		Data domain.JamaahPassport `json:"data"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if !resp1.Data.CheckDigitValid {
		t.Errorf("expected CheckDigitValid=true")
	}
	if !resp1.Data.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=true for expiry %s", eligibleExpiry)
	}

	// 2. Passport with < 6 months remaining -> ineligible
	ineligibleExpiry := time.Now().AddDate(0, 3, 0).Format("060102")
	passportNo2 := "N" + suffix[:7]
	mrzIneligible := buildValidTD3MRZ(passportNo2, "HIDAYAT", "TAUFIK", "880510", ineligibleExpiry)

	body2, _ := json.Marshal(domain.ParsePassportMRZRequest{MRZText: mrzIneligible})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/passports/parse-mrz", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for ineligible MRZ, got %d: %s", w2.Code, w2.Body.String())
	}

	var resp2 struct {
		Data domain.JamaahPassport `json:"data"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp2.Data.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=false for expiry %s (< 6 months)", ineligibleExpiry)
	}

	// 3. Verify GET /api/v1/passports/my returns both passports
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/passports/my", nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	wGet := httptest.NewRecorder()
	router.ServeHTTP(wGet, reqGet)

	if wGet.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET /passports/my, got %d: %s", wGet.Code, wGet.Body.String())
	}
	var getResp struct {
		Data struct {
			Count int `json:"count"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wGet.Body.Bytes(), &getResp)
	if getResp.Data.Count != 2 {
		t.Errorf("expected 2 passports in /passports/my, got %d", getResp.Data.Count)
	}
}

func TestFraud_DeviceFingerprintBlocking_And_AdminUnblock(t *testing.T) {
	router, _, db := setupPassportFraudTestEngine(t)

	ts := time.Now().UnixNano() % 10000000
	deviceFP := fmt.Sprintf("fp-test-%d", ts)

	var createdUserIDs []uuid.UUID
	t.Cleanup(func() {
		for _, uid := range createdUserIDs {
			db.Exec("DELETE FROM agents WHERE user_id = ?", uid)
			db.Exec("DELETE FROM users WHERE id = ?", uid)
		}
		db.Exec("DELETE FROM fraud_logs WHERE device_fingerprint = ?", deviceFP)
	})

	// Attempt 1 -> 201 Created
	s1 := fmt.Sprintf("1%07d", ts)
	w1 := registerTestAgentWithDevice(t, router, s1, "320102"+s1+"01", deviceFP)
	if w1.Code != http.StatusCreated {
		t.Fatalf("attempt 1 expected 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var r1 struct{ Data domain.LoginResponse `json:"data"` }
	_ = json.Unmarshal(w1.Body.Bytes(), &r1)
	createdUserIDs = append(createdUserIDs, r1.Data.User.ID)
	agentToken := r1.Data.AccessToken

	// Attempt 2 -> 201 Created
	s2 := fmt.Sprintf("2%07d", ts)
	w2 := registerTestAgentWithDevice(t, router, s2, "320102"+s2+"01", deviceFP)
	if w2.Code != http.StatusCreated {
		t.Fatalf("attempt 2 expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
	var r2 struct{ Data domain.LoginResponse `json:"data"` }
	_ = json.Unmarshal(w2.Body.Bytes(), &r2)
	createdUserIDs = append(createdUserIDs, r2.Data.User.ID)

	// Attempt 3 -> 403 Forbidden (Device Fraud Blocked)
	s3 := fmt.Sprintf("3%07d", ts)
	w3 := registerTestAgentWithDevice(t, router, s3, "320102"+s3+"01", deviceFP)
	if w3.Code != http.StatusForbidden {
		t.Fatalf("attempt 3 expected 403 Forbidden, got %d: %s", w3.Code, w3.Body.String())
	}

	// Verify fraud_logs recorded device_limit_exceeded with is_blocked=true
	var blockedLog domain.FraudLog
	if err := db.Where("device_fingerprint = ? AND event_type = ? AND is_blocked = ?", deviceFP, "device_limit_exceeded", true).First(&blockedLog).Error; err != nil {
		t.Fatalf("expected device_limit_exceeded fraud log in DB, got error: %v", err)
	}

	// RBAC check: agent cannot access /admin/fraud-logs
	reqAgentList := httptest.NewRequest(http.MethodGet, "/api/v1/admin/fraud-logs", nil)
	reqAgentList.Header.Set("Authorization", "Bearer "+agentToken)
	wAgentList := httptest.NewRecorder()
	router.ServeHTTP(wAgentList, reqAgentList)
	if wAgentList.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for agent on /admin/fraud-logs, got %d", wAgentList.Code)
	}

	// Login as super_admin
	loginBody, _ := json.Marshal(domain.LoginRequest{
		Identifier: "superadmin@anidartravel.com",
		Password:   "Bismillah2026!",
	})
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	router.ServeHTTP(wLogin, reqLogin)
	if wLogin.Code != http.StatusOK {
		t.Fatalf("super_admin login failed (%d): %s", wLogin.Code, wLogin.Body.String())
	}
	var adminLoginResp struct{ Data domain.LoginResponse `json:"data"` }
	_ = json.Unmarshal(wLogin.Body.Bytes(), &adminLoginResp)
	adminToken := adminLoginResp.Data.AccessToken

	// super_admin lists fraud logs -> 200 OK
	reqAdminList := httptest.NewRequest(http.MethodGet, "/api/v1/admin/fraud-logs?limit=20", nil)
	reqAdminList.Header.Set("Authorization", "Bearer "+adminToken)
	wAdminList := httptest.NewRecorder()
	router.ServeHTTP(wAdminList, reqAdminList)
	if wAdminList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for super_admin on /admin/fraud-logs, got %d: %s", wAdminList.Code, wAdminList.Body.String())
	}

	// super_admin unblocks device -> 200 OK
	reqUnblock := httptest.NewRequest(http.MethodPost, "/api/v1/admin/fraud-logs/"+blockedLog.ID.String()+"/unblock", nil)
	reqUnblock.Header.Set("Authorization", "Bearer "+adminToken)
	wUnblock := httptest.NewRecorder()
	router.ServeHTTP(wUnblock, reqUnblock)
	if wUnblock.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on unblock, got %d: %s", wUnblock.Code, wUnblock.Body.String())
	}

	// After unblock, attempt 4 from same device succeeds (201 Created)
	s4 := fmt.Sprintf("4%07d", ts)
	w4 := registerTestAgentWithDevice(t, router, s4, "320102"+s4+"01", deviceFP)
	if w4.Code != http.StatusCreated {
		t.Fatalf("attempt 4 after unblock expected 201 Created, got %d: %s", w4.Code, w4.Body.String())
	}
	var r4 struct{ Data domain.LoginResponse `json:"data"` }
	_ = json.Unmarshal(w4.Body.Bytes(), &r4)
	createdUserIDs = append(createdUserIDs, r4.Data.User.ID)
}

func TestFraud_OneNIKOneAccount_DuplicateLogged(t *testing.T) {
	router, _, db := setupPassportFraudTestEngine(t)

	ts := time.Now().UnixNano() % 10000000
	sharedNIK := fmt.Sprintf("320109%07d001", ts)
	deviceFP := fmt.Sprintf("fp-nik-%d", ts)

	var createdUserID uuid.UUID
	t.Cleanup(func() {
		if createdUserID != uuid.Nil {
			db.Exec("DELETE FROM agents WHERE user_id = ?", createdUserID)
			db.Exec("DELETE FROM users WHERE id = ?", createdUserID)
		}
		db.Exec("DELETE FROM fraud_logs WHERE nik = ?", sharedNIK)
	})

	// First registration with NIK -> 201 Created
	s1 := fmt.Sprintf("5%07d", ts)
	w1 := registerTestAgentWithDevice(t, router, s1, sharedNIK, deviceFP)
	if w1.Code != http.StatusCreated {
		t.Fatalf("first registration expected 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var r1 struct{ Data domain.LoginResponse `json:"data"` }
	_ = json.Unmarshal(w1.Body.Bytes(), &r1)
	createdUserID = r1.Data.User.ID

	// Second registration with same NIK -> 409 Conflict
	s2 := fmt.Sprintf("6%07d", ts)
	w2 := registerTestAgentWithDevice(t, router, s2, sharedNIK, deviceFP)
	if w2.Code != http.StatusConflict {
		t.Fatalf("duplicate NIK expected 409 Conflict, got %d: %s", w2.Code, w2.Body.String())
	}

	// Verify duplicate_nik_attempt is logged in fraud_logs
	var dupLog domain.FraudLog
	if err := db.Where("nik = ? AND event_type = ?", sharedNIK, "duplicate_nik_attempt").First(&dupLog).Error; err != nil {
		t.Fatalf("expected duplicate_nik_attempt in fraud_logs, got error: %v", err)
	}
}
