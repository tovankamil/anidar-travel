package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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
