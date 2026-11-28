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

	// Ensure migration 000005 is applied idempotently on the test DB
	if sqlBytes, err := os.ReadFile("db/migrations/000005_admin_it_activity_waf.up.sql"); err == nil {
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

	_ = db // keep db reference used
}
