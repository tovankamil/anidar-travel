package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIdempotencyKeyMiddleware_ReplaysCachedResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var calls int32
	router := gin.New()
	router.POST("/api/v1/transactions/dp", IdempotencyKeyMiddleware(24*time.Hour), func(c *gin.Context) {
		n := atomic.AddInt32(&calls, 1)
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"call":    n,
		})
	})

	// First request with Idempotency-Key
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/transactions/dp", nil)
	req1.Header.Set("Idempotency-Key", "key-abc-123")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected status 201 on first call, got %d", w1.Code)
	}
	if w1.Header().Get("X-Idempotency-Replayed") != "" {
		t.Fatalf("did not expect X-Idempotency-Replayed header on first call, got %q", w1.Header().Get("X-Idempotency-Replayed"))
	}

	// Second request with the same Idempotency-Key
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/transactions/dp", nil)
	req2.Header.Set("Idempotency-Key", "key-abc-123")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("expected status 201 on replayed call, got %d", w2.Code)
	}
	if w2.Header().Get("X-Idempotency-Replayed") != "true" {
		t.Fatalf("expected X-Idempotency-Replayed: true on second call, got %q", w2.Header().Get("X-Idempotency-Replayed"))
	}
	if w2.Body.String() != w1.Body.String() {
		t.Fatalf("expected replayed body %q to match original %q", w2.Body.String(), w1.Body.String())
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("expected handler to be invoked once, got %d", calls)
	}
}

func TestIdempotencyKeyMiddleware_ConcurrentInFlightReturnsConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)

	started := make(chan struct{})
	release := make(chan struct{})

	router := gin.New()
	router.POST("/api/v1/payments/va", IdempotencyKeyMiddleware(24*time.Hour), func(c *gin.Context) {
		close(started)
		<-release
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	var wg sync.WaitGroup
	wg.Add(1)
	w1 := httptest.NewRecorder()
	go func() {
		defer wg.Done()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/va", nil)
		req.Header.Set("Idempotency-Key", "inflight-key-1")
		router.ServeHTTP(w1, req)
	}()

	<-started

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/payments/va", nil)
	req2.Header.Set("Idempotency-Key", "inflight-key-1")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	close(release)
	wg.Wait()

	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for concurrent in-flight request, got %d", w2.Code)
	}
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for first request, got %d", w1.Code)
	}
}
