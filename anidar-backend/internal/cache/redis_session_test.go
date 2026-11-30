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

func TestSessionStore_OnlinePresence(t *testing.T) {
	ctx := context.Background()
	store := NewInMemorySessionStore()

	_ = store.TouchOnlinePresence(ctx, OnlineUserSession{
		UserID:     "u-mitra-1",
		Name:       "Budi Syiar",
		Email:      "budi@anidar.id",
		Role:       "agent",
		IPAddress:  "103.121.17.24",
		LastPath:   "/api/v1/agents/dashboard",
		LastSeenAt: time.Now().UTC(),
	}, 5*time.Minute)

	_ = store.TouchOnlinePresence(ctx, OnlineUserSession{
		UserID:     "u-admin-1",
		Name:       "Admin IT",
		Email:      "it@anidar.id",
		Role:       "admin_it",
		IPAddress:  "127.0.0.1",
		LastPath:   "/api/v1/admin/it/telemetry",
		LastSeenAt: time.Now().UTC().Add(-1 * time.Minute),
	}, 5*time.Minute)

	all := store.ListOnlineUsers(ctx, "")
	if len(all) != 2 {
		t.Fatalf("expected 2 online users, got %d", len(all))
	}
	mitraOnly := store.ListOnlineUsers(ctx, "agent")
	if len(mitraOnly) != 1 || mitraOnly[0].Email != "budi@anidar.id" {
		t.Fatalf("expected 1 online agent budi@anidar.id, got %+v", mitraOnly)
	}

	_ = store.RemoveOnlinePresence(ctx, "u-mitra-1")
	if got := store.ListOnlineUsers(ctx, "agent"); len(got) != 0 {
		t.Fatalf("expected 0 online agents after logout removal, got %d", len(got))
	}
}
