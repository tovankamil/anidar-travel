package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// UserSession represents an active authenticated user session stored in Redis (or fallback memory).
type UserSession struct {
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	LoginAt   time.Time `json:"login_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type memoryEntry struct {
	value     string
	expiresAt time.Time
}

// SessionStore manages user sessions, token revocations, and decoupled RAG catalog cache in Redis
// with automatic in-memory fallback when Redis is unreachable.
type SessionStore struct {
	client *redis.Client
	useMem bool

	mu       sync.RWMutex
	memStore map[string]memoryEntry
}

// NewSessionStore connects to Redis if addr is reachable; otherwise falls back cleanly to in-memory TTL cache.
func NewSessionStore(addr, password string, db int) *SessionStore {
	s := &SessionStore{
		memStore: make(map[string]memoryEntry),
	}

	addr = strings.TrimSpace(addr)
	if addr == "" {
		addr = "127.0.0.1:6379"
	}

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  1500 * time.Millisecond,
		ReadTimeout:  1500 * time.Millisecond,
		WriteTimeout: 1500 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("[REDIS] Redis unavailable at %s (%v) — using in-memory session/cache fallback", addr, err)
		_ = client.Close()
		s.useMem = true
		return s
	}

	log.Printf("[REDIS] Connected to Redis session & cache store at %s (DB %d)", addr, db)
	s.client = client
	return s
}

// NewInMemorySessionStore creates an in-memory SessionStore (useful for deterministic unit tests).
func NewInMemorySessionStore() *SessionStore {
	return &SessionStore{
		useMem:   true,
		memStore: make(map[string]memoryEntry),
	}
}

// IsRedisActive returns true when backed by a live Redis connection.
func (s *SessionStore) IsRedisActive() bool {
	return s != nil && !s.useMem && s.client != nil
}

// Close closes the underlying Redis client if connected.
func (s *SessionStore) Close() error {
	if s != nil && s.client != nil {
		return s.client.Close()
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:16])
}

func sessionKey(userID, token string) string {
	return "anidar:session:" + userID + ":" + hashToken(token)
}

func revokedTokenKey(token string) string {
	return "anidar:revoked:token:" + hashToken(token)
}

func userRevokedBeforeKey(userID string) string {
	return "anidar:revoked:user_before:" + userID
}

func (s *SessionStore) setRaw(ctx context.Context, key, val string, ttl time.Duration) error {
	if s.IsRedisActive() {
		return s.client.Set(ctx, key, val, ttl).Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	exp := time.Time{}
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	s.memStore[key] = memoryEntry{value: val, expiresAt: exp}
	return nil
}

func (s *SessionStore) getRaw(ctx context.Context, key string) (string, bool) {
	if s.IsRedisActive() {
		val, err := s.client.Get(ctx, key).Result()
		if err != nil {
			return "", false
		}
		return val, true
	}
	s.mu.RLock()
	entry, ok := s.memStore[key]
	s.mu.RUnlock()
	if !ok {
		return "", false
	}
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		s.mu.Lock()
		delete(s.memStore, key)
		s.mu.Unlock()
		return "", false
	}
	return entry.value, true
}

func (s *SessionStore) delRaw(ctx context.Context, key string) error {
	if s.IsRedisActive() {
		return s.client.Del(ctx, key).Err()
	}
	s.mu.Lock()
	delete(s.memStore, key)
	s.mu.Unlock()
	return nil
}

// SetUserSession records an active authenticated session in Redis with TTL.
func (s *SessionStore) SetUserSession(ctx context.Context, userID, role, token, ip, userAgent string, ttl time.Duration) error {
	if s == nil || userID == "" || token == "" {
		return nil
	}
	now := time.Now()
	sess := UserSession{
		UserID:    userID,
		Role:      role,
		IPAddress: ip,
		UserAgent: userAgent,
		LoginAt:   now,
		ExpiresAt: now.Add(ttl),
	}
	b, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return s.setRaw(ctx, sessionKey(userID, token), string(b), ttl)
}

// RevokeToken invalidates a single JWT access token on logout.
func (s *SessionStore) RevokeToken(ctx context.Context, userID, token string, ttl time.Duration) error {
	if s == nil || token == "" {
		return nil
	}
	if userID != "" {
		_ = s.delRaw(ctx, sessionKey(userID, token))
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return s.setRaw(ctx, revokedTokenKey(token), "1", ttl)
}

// RevokeAllUserSessions invalidates all tokens issued before now for a suspended/reset user.
func (s *SessionStore) RevokeAllUserSessions(ctx context.Context, userID string, ttl time.Duration) error {
	if s == nil || userID == "" {
		return nil
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return s.setRaw(ctx, userRevokedBeforeKey(userID), time.Now().UTC().Format(time.RFC3339Nano), ttl)
}

// IsTokenRevoked returns true if the token was logged out or issued before user-wide revocation.
func (s *SessionStore) IsTokenRevoked(ctx context.Context, userID, token string, issuedAt time.Time) bool {
	if s == nil || token == "" {
		return false
	}
	if _, found := s.getRaw(ctx, revokedTokenKey(token)); found {
		return true
	}
	if userID != "" && !issuedAt.IsZero() {
		if tsStr, found := s.getRaw(ctx, userRevokedBeforeKey(userID)); found {
			if revokedAt, err := time.Parse(time.RFC3339Nano, tsStr); err == nil {
				if !issuedAt.After(revokedAt) {
					return true
				}
			}
		}
	}
	return false
}

// SetRAGCatalog stores a serialized RAG knowledge catalog in Redis (decoupled from primary PostgreSQL).
func (s *SessionStore) SetRAGCatalog(ctx context.Context, payload string, ttl time.Duration) error {
	if s == nil {
		return nil
	}
	return s.setRaw(ctx, "anidar:rag:catalog", payload, ttl)
}

// GetRAGCatalog retrieves the cached RAG catalog from Redis if present.
func (s *SessionStore) GetRAGCatalog(ctx context.Context) (string, bool) {
	if s == nil {
		return "", false
	}
	return s.getRaw(ctx, "anidar:rag:catalog")
}
