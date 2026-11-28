package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWAFMiddleware_BlocksSQLiXSSPathTraversalAndScanner(t *testing.T) {
	gin.SetMode(gin.TestMode)

	waf := NewWAFEngine(nil)
	router := gin.New()
	router.Use(waf.Middleware())
	router.GET("/api/v1/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	router.POST("/api/v1/test", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		c.JSON(http.StatusOK, gin.H{"body": string(body)})
	})
	router.GET("/.env", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{
			name:       "Clean GET passes",
			method:     http.MethodGet,
			target:     "/api/v1/test?q=umroh+reguler",
			wantStatus: http.StatusOK,
		},
		{
			name:       "SQLi in query blocked",
			method:     http.MethodGet,
			target:     "/api/v1/test?q=1%27%20OR%201%3D1--",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "SQLi UNION SELECT in JSON body blocked",
			method:     http.MethodPost,
			target:     "/api/v1/test",
			body:       `{"search":"abc UNION SELECT * FROM users"}`,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "XSS script tag blocked",
			method:     http.MethodPost,
			target:     "/api/v1/test",
			body:       `{"name":"<script>alert(1)</script>"}`,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Path traversal blocked",
			method:     http.MethodGet,
			target:     "/api/v1/test?file=../../etc/passwd",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Scanner probe .env blocked",
			method:     http.MethodGet,
			target:     "/.env",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Clean JSON POST passes and body is preserved",
			method:     http.MethodPost,
			target:     "/api/v1/test",
			body:       `{"name":"Ahmad"}`,
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader io.Reader
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			}
			req := httptest.NewRequest(tc.method, tc.target, bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			req.RemoteAddr = "203.0.113.10:12345"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tc.wantStatus, w.Code, w.Body.String())
			}
			if tc.name == "Clean JSON POST passes and body is preserved" && !bytes.Contains(w.Body.Bytes(), []byte("Ahmad")) {
				t.Fatalf("expected downstream handler to read restored body, got %s", w.Body.String())
			}
		})
	}
}

func TestWAFMiddleware_IPBlockAndUnblock(t *testing.T) {
	gin.SetMode(gin.TestMode)

	waf := NewWAFEngine(nil)
	router := gin.New()
	router.Use(waf.Middleware())
	router.GET("/api/v1/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	blockedIP := "198.51.100.77"
	waf.BlockIP(blockedIP)

	// Blocked IP gets 403
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	req1.RemoteAddr = blockedIP + ":4444"
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	if w1.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for blocked IP, got %d", w1.Code)
	}

	// Unblock IP -> passes 200
	waf.UnblockIP(blockedIP)
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	req2.RemoteAddr = blockedIP + ":4444"
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 after unblocking IP, got %d", w2.Code)
	}
}

func TestWAFMiddleware_DDoSAlertNonLoopback(t *testing.T) {
	gin.SetMode(gin.TestMode)

	waf := NewWAFEngine(nil)
	waf.SetDDoSThreshold(5)
	router := gin.New()
	router.Use(waf.Middleware())
	router.GET("/api/v1/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Loopback should NOT trigger DDoS alert
	for i := 0; i < 8; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
		req.RemoteAddr = "127.0.0.1:5000"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
	if waf.IsDDoSAlert() {
		t.Fatalf("did not expect DDoS alert for loopback IP")
	}

	// Non-loopback exceeding threshold triggers DDoS alert
	for i := 0; i < 7; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
		req.RemoteAddr = "203.0.113.55:5000"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
	if !waf.IsDDoSAlert() {
		t.Fatalf("expected DDoS alert for non-loopback IP exceeding threshold")
	}
}

func TestWAF_BruteForceCrackDetection(t *testing.T) {
	waf := NewWAFEngine(nil)
	geo := utils.NewGeoIPResolverWithLookup(func(ip string) (utils.GeoLocation, error) {
		return utils.GeoLocation{
			Country:     "Indonesia",
			CountryCode: "ID",
			Region:      "Jawa Barat",
			City:        "Bandung",
			ISP:         "PT Biznet Networks",
		}, nil
	})
	// Pre-warm cache for deterministic synchronous GeoIP enrichment
	_ = geo.Resolve("103.50.10.20")
	waf.SetGeoResolver(geo)

	attackerIP := "103.50.10.20"
	for i := 0; i < 4; i++ {
		waf.RecordFailedLogin(attackerIP, "mitra.target@anidartravel.com")
	}
	assert.Empty(t, waf.GetRecentEvents(), "fewer than 5 failed attempts should not log BRUTE_FORCE_CRACK")
	assert.False(t, waf.IsBlocked(attackerIP))

	// 5th failed attempt triggers BRUTE_FORCE_CRACK
	waf.RecordFailedLogin(attackerIP, "mitra.target@anidartravel.com")
	events := waf.GetRecentEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "BRUTE_FORCE_CRACK", events[0].ThreatType)
	assert.Equal(t, "high", events[0].Severity)
	assert.Equal(t, "mitra.target@anidartravel.com", events[0].Username)
	assert.Equal(t, "suspect", events[0].Role)
	assert.Equal(t, "Indonesia", events[0].Country)
	assert.Equal(t, "ID", events[0].CountryCode)
	assert.Equal(t, "Bandung", events[0].City)
	assert.False(t, events[0].Blocked)

	// 10th failed attempt auto-blocks the IP
	for i := 0; i < 5; i++ {
		waf.RecordFailedLogin(attackerIP, "mitra.target@anidartravel.com")
	}
	assert.True(t, waf.IsBlocked(attackerIP))
}

func TestWAF_JWTTamperAndPrivilegeEscalation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	waf := NewWAFEngine(nil)
	secret := "test-secret-key-for-waf-jwt-and-rbac-testing"

	router := gin.New()
	router.Use(waf.Middleware())
	adminGroup := router.Group("/api/v1/admin/it")
	adminGroup.Use(JWTAuth(secret))
	adminGroup.Use(RequireRoles(domain.RoleAdminIT, domain.RoleSuperAdmin))
	adminGroup.GET("/telemetry", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 1. Tampered JWT triggers JWT_TAMPER
	reqTamper := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/telemetry", nil)
	reqTamper.RemoteAddr = "127.0.0.1:1234"
	reqTamper.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiJ9.tampered.invalidsig")
	wTamper := httptest.NewRecorder()
	router.ServeHTTP(wTamper, reqTamper)
	assert.Equal(t, http.StatusUnauthorized, wTamper.Code)

	// 2. Valid agent (Mitra) JWT hitting admin endpoint triggers PRIVILEGE_ESCALATION
	agentUserID := uuid.New()
	agentID := uuid.New()
	tokens, err := utils.GenerateTokenPair(agentUserID, &agentID, domain.RoleAgent, false, secret, time.Hour, 24*time.Hour)
	assert.NoError(t, err)

	reqPriv := httptest.NewRequest(http.MethodGet, "/api/v1/admin/it/telemetry", nil)
	reqPriv.RemoteAddr = "127.0.0.1:5678"
	reqPriv.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	wPriv := httptest.NewRecorder()
	router.ServeHTTP(wPriv, reqPriv)
	assert.Equal(t, http.StatusForbidden, wPriv.Code)

	events := waf.GetRecentEvents()
	assert.Len(t, events, 2)

	assert.Equal(t, "JWT_TAMPER", events[0].ThreatType)
	assert.Equal(t, "high", events[0].Severity)
	assert.Equal(t, "Local Network", events[0].Country)

	assert.Equal(t, "PRIVILEGE_ESCALATION", events[1].ThreatType)
	assert.Equal(t, "high", events[1].Severity)
	assert.NotNil(t, events[1].UserID)
	assert.Equal(t, agentUserID, *events[1].UserID)
	assert.Equal(t, domain.RoleAgent, events[1].Role)
	assert.Equal(t, "/api/v1/admin/it/telemetry", events[1].Path)
}
