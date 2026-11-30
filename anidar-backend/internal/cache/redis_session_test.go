package cache

import (
	"context"
	"testing"
	"time"
)

func TestSessionStore_LifecycleAndRevocation(t *testing.T) {
	ctx := context.Background()
	store := NewInMemorySessionStore()
	defer store.Close()

	userID := "user-123"
	token := "jwt.sample.token"
	issuedAt := time.Now().UTC()

	if err := store.SetUserSession(ctx, userID, "agent", token, "103.121.17.24", "Chrome", time.Hour); err != nil {
		t.Fatalf("SetUserSession failed: %v", err)
	}
	if store.IsTokenRevoked(ctx, userID, token, issuedAt) {
		t.Fatalf("expected fresh token not to be revoked")
	}

	// Logout single token
	if err := store.RevokeToken(ctx, userID, token, time.Hour); err != nil {
		t.Fatalf("RevokeToken failed: %v", err)
	}
	if !store.IsTokenRevoked(ctx, userID, token, issuedAt) {
		t.Fatalf("expected logged-out token to be revoked")
	}

	// User-wide revocation (e.g., Admin IT suspends account)
	token2 := "jwt.sample.token.2"
	oldIssued := time.Now().UTC().Add(-10 * time.Second)
	if err := store.RevokeAllUserSessions(ctx, userID, time.Hour); err != nil {
		t.Fatalf("RevokeAllUserSessions failed: %v", err)
	}
	if !store.IsTokenRevoked(ctx, userID, token2, oldIssued) {
		t.Fatalf("expected older token to be revoked after RevokeAllUserSessions")
	}

	// Token issued after revocation remains valid
	newIssued := time.Now().UTC().Add(2 * time.Second)
	if store.IsTokenRevoked(ctx, userID, "jwt.new.token", newIssued) {
		t.Fatalf("expected newly issued token after revocation timestamp to be valid")
	}
}

func TestSessionStore_RAGCatalogCache(t *testing.T) {
	ctx := context.Background()
	store := NewInMemorySessionStore()

	if err := store.SetRAGCatalog(ctx, `{"packages":["VIP-RAMADHAN"]}`, time.Minute); err != nil {
		t.Fatalf("SetRAGCatalog failed: %v", err)
	}
	val, ok := store.GetRAGCatalog(ctx)
	if !ok || val != `{"packages":["VIP-RAMADHAN"]}` {
		t.Fatalf("unexpected RAG catalog cache value: ok=%v val=%s", ok, val)
	}
}
