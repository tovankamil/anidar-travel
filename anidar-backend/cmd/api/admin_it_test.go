package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
)

func TestAdminIT_RBACAndEndpoints(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	// Ensure migrations 000005 and 000007 are applied idempotently on the test DB
	if sqlBytes, err := os.ReadFile("db/migrations/000005_admin_it_activity_waf.up.sql"); err == nil {
		_ = db.Exec(string(sqlBytes)).Error
	}
	if sqlBytes, err := os.ReadFile("db/migrations/000007_waf_geo_mitra_threat.up.sql"); err == nil {
		_ = db.Exec(string(sqlBytes)).Error
	}

	// Ensure admin_it test user exists or generate token directly for RBAC verification
	adminITID := uuid.New()
	agentID := uuid.New()

	adminTokens, err := utils.GenerateTokenPair(adminITID, nil, domain.RoleAdminIT, false, cfg.JWT.Secret, time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("failed to generate admin_it token: %v", err)
	}
	agentTokens, err := utils.GenerateTokenPair(uuid.New(), &agentID, domain.RoleAgent, false, cfg.JWT.Secret, time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("failed to generate agent token: %v", err)
	}

	// 1. Agent role must get 403 Forbidden on /api/v1/admin/it/telemetry
	reqForbidden := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/telemetry", nil)
	reqForbidden.Header.Set("Authorization", "Bearer "+agentTokens.AccessToken)
	wForbidden := httptest.NewRecorder()
	router.ServeHTTP(wForbidden, reqForbidden)
	if wForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for agent role on admin_it telemetry, got %d (%s)", wForbidden.Code, wForbidden.Body.String())
	}

	// 2. admin_it role gets 200 OK on /api/v1/admin/it/telemetry
	reqTelemetry := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/telemetry", nil)
	reqTelemetry.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
	wTelemetry := httptest.NewRecorder()
	router.ServeHTTP(wTelemetry, reqTelemetry)
	if wTelemetry.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin_it telemetry, got %d (%s)", wTelemetry.Code, wTelemetry.Body.String())
	}

	// 3. admin_it role can list DB tables
	reqTables := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/db/tables", nil)
	reqTables.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
	wTables := httptest.NewRecorder()
	router.ServeHTTP(wTables, reqTables)
	if wTables.Code != http.StatusOK {
		t.Fatalf("expected 200 for db tables, got %d (%s)", wTables.Code, wTables.Body.String())
	}

	// 4. SQL injection on table name returns 404 (rejected by information_schema check)
	reqBadTable := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/db/tables/users;DROP%20TABLE%20users", nil)
	reqBadTable.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
	wBadTable := httptest.NewRecorder()
	router.ServeHTTP(wBadTable, reqBadTable)
	if wBadTable.Code != http.StatusForbidden && wBadTable.Code != http.StatusNotFound {
		t.Fatalf("expected 403 or 404 for invalid table name, got %d", wBadTable.Code)
	}

	// 5. Block & Unblock IP via Admin IT API
	testIP := "198.51.100.200"
	blockBody, _ := json.Marshal(domain.BlockIPRequest{IPAddress: testIP, Reason: "test block"})
	reqBlock := httptest.NewRequest(http.MethodPost, "/api/v1/admin/it/waf/block-ip", bytes.NewReader(blockBody))
	reqBlock.Header.Set("Content-Type", "application/json")
	reqBlock.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
	wBlock := httptest.NewRecorder()
	router.ServeHTTP(wBlock, reqBlock)
	if wBlock.Code != http.StatusOK {
		t.Fatalf("expected 200 on block-ip, got %d (%s)", wBlock.Code, wBlock.Body.String())
	}

	// Verify blocked IP is rejected by WAF
	reqFromBlocked := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	reqFromBlocked.RemoteAddr = testIP + ":9000"
	wFromBlocked := httptest.NewRecorder()
	router.ServeHTTP(wFromBlocked, reqFromBlocked)
	if wFromBlocked.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from WAF for blocked IP, got %d", wFromBlocked.Code)
	}

	// Unblock IP
	unblockBody, _ := json.Marshal(domain.UnblockIPRequest{IPAddress: testIP})
	reqUnblock := httptest.NewRequest(http.MethodPost, "/api/v1/admin/it/waf/unblock-ip", bytes.NewReader(unblockBody))
	reqUnblock.Header.Set("Content-Type", "application/json")
	reqUnblock.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
	wUnblock := httptest.NewRecorder()
	router.ServeHTTP(wUnblock, reqUnblock)
	if wUnblock.Code != http.StatusOK {
		t.Fatalf("expected 200 on unblock-ip, got %d (%s)", wUnblock.Code, wUnblock.Body.String())
	}

	// 6. Verify PRIVILEGE_ESCALATION was recorded in waf_events for the agent's forbidden telemetry attempt
	var privEscCount int64
	for i := 0; i < 10; i++ {
		_ = db.Model(&domain.WafEvent{}).
			Where("threat_type = ? AND role = ? AND path = ?", "PRIVILEGE_ESCALATION", domain.RoleAgent, "/api/v1/admin/it/telemetry").
			Count(&privEscCount).Error
		if privEscCount > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if privEscCount == 0 {
		t.Fatalf("expected PRIVILEGE_ESCALATION WafEvent to be recorded for agent accessing /api/v1/admin/it/telemetry")
	}

	// 7. Suspend & Unsuspend Mitra/User via Admin IT Security API
	var targetUser domain.User
	if err := db.Where("role = ?", domain.RoleAgent).First(&targetUser).Error; err == nil {
		suspendBody, _ := json.Marshal(domain.SuspendUserRequest{UserID: targetUser.ID.String(), Reason: "Suspected cracking"})
		reqSuspend := httptest.NewRequest(http.MethodPost, "/api/v1/admin/it/security/suspend-user", bytes.NewReader(suspendBody))
		reqSuspend.Header.Set("Content-Type", "application/json")
		reqSuspend.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
		wSuspend := httptest.NewRecorder()
		router.ServeHTTP(wSuspend, reqSuspend)
		if wSuspend.Code != http.StatusOK {
			t.Fatalf("expected 200 on suspend-user, got %d (%s)", wSuspend.Code, wSuspend.Body.String())
		}

		var updated domain.User
		_ = db.Where("id = ?", targetUser.ID).First(&updated).Error
		if updated.IsActive {
			t.Fatalf("expected user %s to be inactive after suspend-user", targetUser.ID)
		}

		unsuspendBody, _ := json.Marshal(domain.SuspendUserRequest{UserID: targetUser.ID.String()})
		reqUnsuspend := httptest.NewRequest(http.MethodPost, "/api/v1/admin/it/security/unsuspend-user", bytes.NewReader(unsuspendBody))
		reqUnsuspend.Header.Set("Content-Type", "application/json")
		reqUnsuspend.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)
		wUnsuspend := httptest.NewRecorder()
		router.ServeHTTP(wUnsuspend, reqUnsuspend)
		if wUnsuspend.Code != http.StatusOK {
			t.Fatalf("expected 200 on unsuspend-user, got %d (%s)", wUnsuspend.Code, wUnsuspend.Body.String())
		}

		_ = db.Where("id = ?", targetUser.ID).First(&updated).Error
		if !updated.IsActive {
			t.Fatalf("expected user %s to be active after unsuspend-user", targetUser.ID)
		}
	}
}

func TestPublicLocaleEndpoint(t *testing.T) {
	router, _ := setupTestEngine(t)

	tests := []struct {
		name       string
		headers    map[string]string
		wantLocale string
		wantCode   string
		wantCity   string
	}{
		{
			name: "Indonesia CF header",
			headers: map[string]string{
				"CF-IPCountry": "ID",
				"CF-IPCity":    "Jakarta",
			},
			wantLocale: "id",
			wantCode:   "ID",
			wantCity:   "Jakarta",
		},
		{
			name: "Saudi Arabia Madinah CF header",
			headers: map[string]string{
				"CF-IPCountry": "SA",
				"CF-IPCity":    "Madinah",
			},
			wantLocale: "ar",
			wantCode:   "SA",
			wantCity:   "Madinah",
		},
		{
			name: "United States CF header",
			headers: map[string]string{
				"CF-IPCountry": "US",
				"CF-IPCity":    "New York",
			},
			wantLocale: "en",
			wantCode:   "US",
			wantCity:   "New York",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/public/locale", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
			}

			var resp struct {
				Success bool                        `json:"success"`
				Data    domain.PublicLocaleResponse `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}
			if !resp.Success {
				t.Fatalf("expected success=true, got false")
			}
			if resp.Data.DefaultLocale != tc.wantLocale {
				t.Fatalf("expected default_locale=%q, got %q", tc.wantLocale, resp.Data.DefaultLocale)
			}
			if resp.Data.CountryCode != tc.wantCode {
				t.Fatalf("expected country_code=%q, got %q", tc.wantCode, resp.Data.CountryCode)
			}
			if resp.Data.City != tc.wantCity {
				t.Fatalf("expected city=%q, got %q", tc.wantCity, resp.Data.City)
			}
		})
	}
}
