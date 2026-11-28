package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
)

type rbacMyMenusAPIResponse struct {
	Success bool                       `json:"success"`
	Message string                     `json:"message"`
	Data    domain.RBACMyMenusResponse `json:"data"`
}

type rbacMatrixAPIResponse struct {
	Success bool                      `json:"success"`
	Message string                    `json:"message"`
	Data    domain.RBACMatrixResponse `json:"data"`
}

func TestDynamicRBAC_MenuPermissionsAndStrictAdminIT(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	// Ensure migration 000006 is applied idempotently on the test DB
	if sqlBytes, err := os.ReadFile("db/migrations/000006_rbac_menu_permissions.up.sql"); err == nil {
		_ = db.Exec(string(sqlBytes)).Error
	}
	// Reset DB table to clean defaults for deterministic test assertions
	_ = db.Exec("DELETE FROM role_menu_permissions").Error
	if sqlBytes, err := os.ReadFile("db/migrations/000006_rbac_menu_permissions.up.sql"); err == nil {
		_ = db.Exec(string(sqlBytes)).Error
	}

	makeToken := func(role string) string {
		var agentID *uuid.UUID
		if role == domain.RoleAgent {
			id := uuid.New()
			agentID = &id
		}
		pair, err := utils.GenerateTokenPair(uuid.New(), agentID, role, false, cfg.JWT.Secret, time.Hour, 24*time.Hour)
		if err != nil {
			t.Fatalf("failed to generate token for %s: %v", role, err)
		}
		return pair.AccessToken
	}

	agentToken := makeToken(domain.RoleAgent)
	superAdminToken := makeToken(domain.RoleSuperAdmin)
	financeToken := makeToken(domain.RoleFinance)
	logisticsToken := makeToken(domain.RoleLogistics)
	adminITToken := makeToken(domain.RoleAdminIT)

	fetchMyMenus := func(token string) domain.RBACMyMenusResponse {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rbac/my-menus", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 on GET /api/v1/rbac/my-menus, got %d (%s)", w.Code, w.Body.String())
		}

		var resp rbacMyMenusAPIResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal my-menus response: %v", err)
		}
		return resp.Data
	}

	assertContainsAll := func(role string, got []string, expected []string) {
		t.Helper()
		for _, item := range expected {
			if !slices.Contains(got, item) {
				t.Fatalf("role %s: expected menu %q in %v", role, item, got)
			}
		}
	}

	assertExcludesAll := func(role string, got []string, forbidden []string) {
		t.Helper()
		for _, item := range forbidden {
			if slices.Contains(got, item) {
				t.Fatalf("role %s: expected menu %q to be excluded from %v", role, item, got)
			}
		}
	}

	// 1. Verify GET /api/v1/rbac/my-menus for each role
	agentMenus := fetchMyMenus(agentToken)
	if agentMenus.Role != domain.RoleAgent {
		t.Fatalf("expected role agent, got %s", agentMenus.Role)
	}
	assertContainsAll(domain.RoleAgent, agentMenus.AllowedMenus, []string{"dashboard", "packages", "payment", "disbursement", "voice_doa", "shop", "profile"})
	assertExcludesAll(domain.RoleAgent, agentMenus.AllowedMenus, []string{"admin_it", "admin_finance", "admin_logistics"})

	superAdminMenus := fetchMyMenus(superAdminToken)
	if superAdminMenus.Role != domain.RoleSuperAdmin {
		t.Fatalf("expected role super_admin, got %s", superAdminMenus.Role)
	}
	assertExcludesAll(domain.RoleSuperAdmin, superAdminMenus.AllowedMenus, []string{"packages", "payment", "disbursement", "voice_doa", "shop", "admin_it"})
	assertContainsAll(domain.RoleSuperAdmin, superAdminMenus.AllowedMenus, []string{"dashboard", "admin_finance", "admin_logistics", "admin_genealogy", "admin_fraud", "admin_notifications", "passport_ocr", "profile"})

	financeMenus := fetchMyMenus(financeToken)
	assertContainsAll(domain.RoleFinance, financeMenus.AllowedMenus, []string{"dashboard", "admin_finance", "admin_notifications", "profile"})
	assertExcludesAll(domain.RoleFinance, financeMenus.AllowedMenus, []string{"packages", "admin_it", "admin_logistics"})

	logisticsMenus := fetchMyMenus(logisticsToken)
	assertContainsAll(domain.RoleLogistics, logisticsMenus.AllowedMenus, []string{"dashboard", "admin_logistics", "passport_ocr", "profile"})
	assertExcludesAll(domain.RoleLogistics, logisticsMenus.AllowedMenus, []string{"packages", "admin_it", "admin_finance"})

	adminITMenus := fetchMyMenus(adminITToken)
	assertContainsAll(domain.RoleAdminIT, adminITMenus.AllowedMenus, []string{"admin_it", "profile"})
	assertExcludesAll(domain.RoleAdminIT, adminITMenus.AllowedMenus, []string{"packages", "admin_finance"})

	// 2. Verify strict RBAC on GET & PUT /api/v1/admin/it/rbac (ONLY admin_it allowed, NO super_admin bypass)
	for _, tc := range []struct {
		name  string
		token string
	}{
		{name: "super_admin", token: superAdminToken},
		{name: "agent", token: agentToken},
		{name: "finance", token: financeToken},
	} {
		reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/rbac", nil)
		reqGet.Header.Set("Authorization", "Bearer "+tc.token)
		wGet := httptest.NewRecorder()
		router.ServeHTTP(wGet, reqGet)
		if wGet.Code != http.StatusForbidden {
			t.Fatalf("GET /admin/it/rbac should be 403 for %s, got %d (%s)", tc.name, wGet.Code, wGet.Body.String())
		}

		putBody, _ := json.Marshal(domain.UpdateRBACMatrixRequest{Permissions: domain.DefaultRBACMatrix()})
		reqPut := httptest.NewRequest(http.MethodPut, "/api/v1/admin/it/rbac", bytes.NewReader(putBody))
		reqPut.Header.Set("Content-Type", "application/json")
		reqPut.Header.Set("Authorization", "Bearer "+tc.token)
		wPut := httptest.NewRecorder()
		router.ServeHTTP(wPut, reqPut)
		if wPut.Code != http.StatusForbidden {
			t.Fatalf("PUT /admin/it/rbac should be 403 for %s, got %d (%s)", tc.name, wPut.Code, wPut.Body.String())
		}
	}

	// 3. admin_it gets 200 OK on GET /api/v1/admin/it/rbac
	reqGetIT := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/rbac", nil)
	reqGetIT.Header.Set("Authorization", "Bearer "+adminITToken)
	wGetIT := httptest.NewRecorder()
	router.ServeHTTP(wGetIT, reqGetIT)
	if wGetIT.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /admin/it/rbac for admin_it, got %d (%s)", wGetIT.Code, wGetIT.Body.String())
	}

	var matrixResp rbacMatrixAPIResponse
	if err := json.Unmarshal(wGetIT.Body.Bytes(), &matrixResp); err != nil {
		t.Fatalf("failed to unmarshal matrix response: %v", err)
	}
	if len(matrixResp.Data.Roles) != len(domain.RBACRoles) || len(matrixResp.Data.Menus) != len(domain.RBACMenuKeys) {
		t.Fatalf("unexpected roles/menus length: roles=%d menus=%d", len(matrixResp.Data.Roles), len(matrixResp.Data.Menus))
	}

	// 4. admin_it toggles a menu for logistics and tries to disable admin_it for admin_it
	updatedPerms := matrixResp.Data.Permissions
	updatedPerms[domain.RoleLogistics]["admin_notifications"] = true
	updatedPerms[domain.RoleAdminIT]["admin_it"] = false // must be forced back to true

	putPayload, _ := json.Marshal(domain.UpdateRBACMatrixRequest{Permissions: updatedPerms})
	reqPutIT := httptest.NewRequest(http.MethodPut, "/api/v1/admin/it/rbac", bytes.NewReader(putPayload))
	reqPutIT.Header.Set("Content-Type", "application/json")
	reqPutIT.Header.Set("Authorization", "Bearer "+adminITToken)
	wPutIT := httptest.NewRecorder()
	router.ServeHTTP(wPutIT, reqPutIT)
	if wPutIT.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT /admin/it/rbac for admin_it, got %d (%s)", wPutIT.Code, wPutIT.Body.String())
	}

	var updatedResp rbacMatrixAPIResponse
	if err := json.Unmarshal(wPutIT.Body.Bytes(), &updatedResp); err != nil {
		t.Fatalf("failed to unmarshal updated matrix response: %v", err)
	}
	if !updatedResp.Data.Permissions[domain.RoleLogistics]["admin_notifications"] {
		t.Fatalf("expected logistics.admin_notifications to be true after update")
	}
	if !updatedResp.Data.Permissions[domain.RoleAdminIT]["admin_it"] {
		t.Fatalf("expected admin_it.admin_it to remain true")
	}

	// 5. GET /api/v1/rbac/my-menus for logistics reflects the updated permission
	logisticsUpdated := fetchMyMenus(logisticsToken)
	assertContainsAll(domain.RoleLogistics, logisticsUpdated.AllowedMenus, []string{"admin_notifications"})

	// 6. Restore default matrix so test DB stays in clean seeded state
	restorePayload, _ := json.Marshal(domain.UpdateRBACMatrixRequest{Permissions: domain.DefaultRBACMatrix()})
	reqRestore := httptest.NewRequest(http.MethodPut, "/api/v1/admin/it/rbac", bytes.NewReader(restorePayload))
	reqRestore.Header.Set("Content-Type", "application/json")
	reqRestore.Header.Set("Authorization", "Bearer "+adminITToken)
	wRestore := httptest.NewRecorder()
	router.ServeHTTP(wRestore, reqRestore)
	if wRestore.Code != http.StatusOK {
		t.Fatalf("expected 200 on restoring default RBAC matrix, got %d (%s)", wRestore.Code, wRestore.Body.String())
	}
}
