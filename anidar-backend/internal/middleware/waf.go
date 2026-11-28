package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultDDoSThreshold10s = 120
	trafficHistorySeconds   = 30
	maxInspectBodyBytes     = 64 * 1024
	maxRecentWafEvents      = 100
	bruteForceWindow        = 60 * time.Second
	bruteForceLogThreshold  = 5
	bruteForceBlockThresh   = 10
	ctxWAFEngine            = "wafEngine"
)

type trafficBucket struct {
	sec      int64
	requests int64
	blocked  int64
}

// WAFEngine provides thread-safe IP blocklist, DDoS flood detection,
// payload inspection (SQLi/XSS/Path Traversal/Scanner), brute-force detection,
// GeoIP enrichment, and traffic telemetry.
type WAFEngine struct {
	db             *gorm.DB
	geoResolver    *utils.GeoIPResolver
	blockedMu      sync.RWMutex
	blockedIPs     map[string]bool
	statsMu        sync.Mutex
	ipTimestamps   map[string][]int64
	lastDDoSLog    map[string]time.Time
	trafficBuckets [trafficHistorySeconds]trafficBucket
	ddosThreshold  int
	ddosAlertUntil atomic.Int64
	failedLoginMu  sync.Mutex
	failedLogins   map[string][]int64
	eventsMu       sync.RWMutex
	recentEvents   []domain.WafEvent
}

var (
	wafMu      sync.RWMutex
	DefaultWAF *WAFEngine
)

// SetDefaultWAF sets the active package-level WAFEngine in a thread-safe manner.
func SetDefaultWAF(w *WAFEngine) {
	wafMu.Lock()
	DefaultWAF = w
	wafMu.Unlock()
}

// GetDefaultWAF returns the active package-level WAFEngine in a thread-safe manner.
func GetDefaultWAF() *WAFEngine {
	wafMu.RLock()
	w := DefaultWAF
	wafMu.RUnlock()
	return w
}

// RecordSecurityEvent records a security event on the request's WAFEngine (or DefaultWAF).
func RecordSecurityEvent(c *gin.Context, threatType, severity, snippet string, blocked bool) {
	var w *WAFEngine
	if c != nil {
		if val, ok := c.Get(ctxWAFEngine); ok {
			if engine, ok := val.(*WAFEngine); ok {
				w = engine
			}
		}
	}
	if w == nil {
		w = GetDefaultWAF()
	}
	if w != nil {
		w.RecordSecurityEvent(c, threatType, severity, snippet, blocked)
	}
}

// NewWAFEngine creates a new WAFEngine and loads blocked IPs from DB if provided.
func NewWAFEngine(db *gorm.DB) *WAFEngine {
	w := &WAFEngine{
		db:            db,
		geoResolver:   utils.NewGeoIPResolver(),
		blockedIPs:    make(map[string]bool),
		ipTimestamps:  make(map[string][]int64),
		lastDDoSLog:   make(map[string]time.Time),
		failedLogins:  make(map[string][]int64),
		ddosThreshold: defaultDDoSThreshold10s,
	}
	w.loadBlockedIPs()
	return w
}

// WAFMiddleware initializes DefaultWAF and returns the Gin WAF middleware handler.
func WAFMiddleware(db *gorm.DB) gin.HandlerFunc {
	w := NewWAFEngine(db)
	SetDefaultWAF(w)
	return w.Middleware()
}

// SetGeoResolver overrides the GeoIPResolver (useful for deterministic unit tests).
func (w *WAFEngine) SetGeoResolver(r *utils.GeoIPResolver) {
	if r != nil {
		w.geoResolver = r
	}
}

// GeoResolver returns the WAFEngine's GeoIPResolver.
func (w *WAFEngine) GeoResolver() *utils.GeoIPResolver {
	return w.geoResolver
}

// GetRecentEvents returns a snapshot of recent in-memory WAF events (newest last).
func (w *WAFEngine) GetRecentEvents() []domain.WafEvent {
	w.eventsMu.RLock()
	defer w.eventsMu.RUnlock()
	out := make([]domain.WafEvent, len(w.recentEvents))
	copy(out, w.recentEvents)
	return out
}

func (w *WAFEngine) loadBlockedIPs() {
	if w.db == nil {
		return
	}
	var ips []domain.BlockedIP
	if err := w.db.Select("ip_address").Find(&ips).Error; err == nil {
		w.blockedMu.Lock()
		for _, item := range ips {
			if item.IPAddress != "" {
				w.blockedIPs[item.IPAddress] = true
			}
		}
		w.blockedMu.Unlock()
	}
}

// SetDDoSThreshold overrides the 10-second per-IP request threshold (used in tests).
func (w *WAFEngine) SetDDoSThreshold(limit int) {
	w.statsMu.Lock()
	w.ddosThreshold = limit
	w.statsMu.Unlock()
}

// BlockIP adds an IP address to the in-memory WAF blocklist.
func (w *WAFEngine) BlockIP(ip string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	w.blockedMu.Lock()
	w.blockedIPs[ip] = true
	w.blockedMu.Unlock()
}

// UnblockIP removes an IP address from the in-memory WAF blocklist.
func (w *WAFEngine) UnblockIP(ip string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	w.blockedMu.Lock()
	delete(w.blockedIPs, ip)
	w.blockedMu.Unlock()
}

// IsBlocked returns true if the IP is currently in the WAF blocklist.
func (w *WAFEngine) IsBlocked(ip string) bool {
	w.blockedMu.RLock()
	blocked := w.blockedIPs[ip]
	w.blockedMu.RUnlock()
	return blocked
}

// IsDDoSAlert returns true if a DDoS/flood burst was detected recently.
func (w *WAFEngine) IsDDoSAlert() bool {
	return time.Now().Unix() <= w.ddosAlertUntil.Load()
}

// Middleware returns the Gin middleware function for WAF, DDoS, and blocklist enforcement.
func (w *WAFEngine) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ctxWAFEngine, w)

		ip := c.ClientIP()
		now := time.Now()

		req10s, threshold := w.recordRequest(ip, now)

		// 1. Check explicit IP blocklist
		if w.IsBlocked(ip) {
			w.recordBlocked(now)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Akses diblokir oleh Web Application Firewall (WAF)",
				"error":   "waf_blocked",
			})
			return
		}

		// 2. DDoS / Flood detection for non-loopback IPs
		if !isLoopbackIP(ip) && req10s > threshold {
			w.ddosAlertUntil.Store(now.Add(15 * time.Second).Unix())
			if w.shouldLogDDoS(ip, now) {
				w.persistWafEvent(c, domain.WafEvent{
					IPAddress:      ip,
					ThreatType:     "DDOS_FLOOD",
					Severity:       "critical",
					Method:         c.Request.Method,
					Path:           c.Request.URL.Path,
					PayloadSnippet: "High request burst detected (>120 req/10s)",
					Blocked:        false,
				})
			}
		}

		// 3. Payload inspection (URL path, raw query, RequestURI, and small request bodies)
		bodyText := w.peekAndRestoreBody(c)
		rawQuery := c.Request.URL.RawQuery
		decodedQuery, _ := url.QueryUnescape(rawQuery)
		rawPath := c.Request.URL.Path
		requestURI := c.Request.RequestURI
		decodedURI, _ := url.QueryUnescape(requestURI)

		if threatType, severity, snippet := detectThreat(
			rawPath,
			rawQuery,
			decodedQuery,
			requestURI,
			decodedURI,
			bodyText,
		); threatType != "" {
			w.recordBlocked(now)
			w.persistWafEvent(c, domain.WafEvent{
				IPAddress:      ip,
				ThreatType:     threatType,
				Severity:       severity,
				Method:         c.Request.Method,
				Path:           rawPath,
				PayloadSnippet: truncateString(snippet, 500),
				Blocked:        true,
			})
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Permintaan diblokir oleh Web Application Firewall (WAF)",
				"error":   "waf_blocked",
			})
			return
		}

		c.Next()
	}
}

// RecordSecurityEvent logs a security threat event (e.g. JWT_TAMPER, PRIVILEGE_ESCALATION)
// with user identity, request path, and GeoIP enrichment.
func (w *WAFEngine) RecordSecurityEvent(c *gin.Context, threatType, severity, snippet string, blocked bool) {
	ip := ""
	method := ""
	path := ""
	if c != nil {
		ip = c.ClientIP()
		if c.Request != nil {
			method = c.Request.Method
			path = c.Request.URL.Path
		}
	}
	if blocked {
		w.recordBlocked(time.Now())
	}
	w.persistWafEvent(c, domain.WafEvent{
		IPAddress:      ip,
		ThreatType:     threatType,
		Severity:       severity,
		Method:         method,
		Path:           path,
		PayloadSnippet: truncateString(snippet, 500),
		Blocked:        blocked,
	})
}

// RecordFailedLogin tracks failed login attempts per IP in a 60s sliding window.
// At >= 5 attempts it logs a BRUTE_FORCE_CRACK WafEvent; at >= 10 attempts it blocks the IP.
func (w *WAFEngine) RecordFailedLogin(ip, identifier string, countryHeader ...string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	nowNano := now.UnixNano()
	cutoff := now.Add(-bruteForceWindow).UnixNano()

	w.failedLoginMu.Lock()
	attempts := w.failedLogins[ip]
	pruned := attempts[:0]
	for _, ts := range attempts {
		if ts >= cutoff {
			pruned = append(pruned, ts)
		}
	}
	pruned = append(pruned, nowNano)
	w.failedLogins[ip] = pruned
	count := len(pruned)
	w.failedLoginMu.Unlock()

	if count < bruteForceLogThreshold {
		return
	}

	blocked := false
	if count >= bruteForceBlockThresh {
		w.BlockIP(ip)
		blocked = true
	}

	evt := domain.WafEvent{
		IPAddress:      ip,
		ThreatType:     "BRUTE_FORCE_CRACK",
		Severity:       "high",
		Method:         http.MethodPost,
		Path:           "/api/v1/auth/login",
		Username:       truncateString(strings.TrimSpace(identifier), 150),
		Role:           "suspect",
		PayloadSnippet: truncateString(fmt.Sprintf("Brute-force login detected (%d failed attempts/60s) for %s", count, strings.TrimSpace(identifier)), 500),
		Blocked:        blocked,
	}

	if len(countryHeader) > 0 {
		cc := strings.TrimSpace(countryHeader[0])
		if cc != "" && !strings.EqualFold(cc, "XX") {
			evt.CountryCode = strings.ToUpper(cc)
			evt.Country = cc
		}
	}

	w.persistWafEvent(nil, evt)
}

func (w *WAFEngine) recordRequest(ip string, now time.Time) (int, int) {
	nowNano := now.UnixNano()
	cutoff60s := now.Add(-60 * time.Second).UnixNano()
	cutoff10s := now.Add(-10 * time.Second).UnixNano()
	sec := now.Unix()
	idx := int(sec % trafficHistorySeconds)

	w.statsMu.Lock()
	defer w.statsMu.Unlock()

	if w.trafficBuckets[idx].sec != sec {
		w.trafficBuckets[idx] = trafficBucket{sec: sec, requests: 1}
	} else {
		w.trafficBuckets[idx].requests++
	}

	timestamps := w.ipTimestamps[ip]
	pruned := timestamps[:0]
	req10s := 0
	for _, ts := range timestamps {
		if ts >= cutoff60s {
			pruned = append(pruned, ts)
			if ts >= cutoff10s {
				req10s++
			}
		}
	}
	pruned = append(pruned, nowNano)
	req10s++
	w.ipTimestamps[ip] = pruned

	return req10s, w.ddosThreshold
}

func (w *WAFEngine) recordBlocked(now time.Time) {
	sec := now.Unix()
	idx := int(sec % trafficHistorySeconds)

	w.statsMu.Lock()
	if w.trafficBuckets[idx].sec != sec {
		w.trafficBuckets[idx] = trafficBucket{sec: sec, blocked: 1}
	} else {
		w.trafficBuckets[idx].blocked++
	}
	w.statsMu.Unlock()
}

func (w *WAFEngine) shouldLogDDoS(ip string, now time.Time) bool {
	w.statsMu.Lock()
	defer w.statsMu.Unlock()

	if last, ok := w.lastDDoSLog[ip]; ok && now.Sub(last) < 10*time.Second {
		return false
	}
	w.lastDDoSLog[ip] = now
	return true
}

// GetTrafficSnapshot returns current RPS, 30-second traffic history, and top active IPs.
func (w *WAFEngine) GetTrafficSnapshot() (float64, []domain.TrafficPoint, []domain.IPTrafficStat) {
	now := time.Now()
	nowSec := now.Unix()
	cutoff60s := now.Add(-60 * time.Second).UnixNano()
	cutoff10s := now.Add(-10 * time.Second).UnixNano()

	w.statsMu.Lock()
	// Copy 30-second ring buffer in chronological order
	bucketMap := make(map[int64]trafficBucket, trafficHistorySeconds)
	for _, b := range w.trafficBuckets {
		if b.sec >= nowSec-trafficHistorySeconds+1 {
			bucketMap[b.sec] = b
		}
	}

	history := make([]domain.TrafficPoint, 0, trafficHistorySeconds)
	var totalLast5s int64
	for offset := int64(trafficHistorySeconds - 1); offset >= 0; offset-- {
		s := nowSec - offset
		b := bucketMap[s]
		history = append(history, domain.TrafficPoint{
			Timestamp: time.Unix(s, 0).Format("15:04:05"),
			Requests:  b.requests,
			Blocked:   b.blocked,
		})
		if offset < 5 {
			totalLast5s += b.requests
		}
	}
	rps := float64(totalLast5s) / 5.0

	// Compute per-IP stats
	topIPs := make([]domain.IPTrafficStat, 0, len(w.ipTimestamps))
	for ip, timestamps := range w.ipTimestamps {
		pruned := timestamps[:0]
		var r10, r60 int64
		for _, ts := range timestamps {
			if ts >= cutoff60s {
				pruned = append(pruned, ts)
				r60++
				if ts >= cutoff10s {
					r10++
				}
			}
		}
		if len(pruned) == 0 {
			delete(w.ipTimestamps, ip)
			continue
		}
		w.ipTimestamps[ip] = pruned
		topIPs = append(topIPs, domain.IPTrafficStat{
			IPAddress:       ip,
			RequestsLast10s: r10,
			RequestsLast60s: r60,
			IsBlocked:       w.IsBlocked(ip),
		})
	}
	w.statsMu.Unlock()

	sort.Slice(topIPs, func(i, j int) bool {
		if topIPs[i].RequestsLast60s == topIPs[j].RequestsLast60s {
			return topIPs[i].IPAddress < topIPs[j].IPAddress
		}
		return topIPs[i].RequestsLast60s > topIPs[j].RequestsLast60s
	})
	if len(topIPs) > 10 {
		topIPs = topIPs[:10]
	}

	return rps, history, topIPs
}

func (w *WAFEngine) peekAndRestoreBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}
	ct := strings.ToLower(c.GetHeader("Content-Type"))
	if ct != "" && !strings.Contains(ct, "json") && !strings.Contains(ct, "text") && !strings.Contains(ct, "form") {
		return ""
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, maxInspectBodyBytes))
	if err != nil {
		return ""
	}
	_ = c.Request.Body.Close()
	c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	return string(bodyBytes)
}

func (w *WAFEngine) persistWafEvent(c *gin.Context, evt domain.WafEvent) {
	if evt.CreatedAt.IsZero() {
		evt.CreatedAt = time.Now()
	}

	// Extract user identity from Gin context or unverified JWT Bearer header peek
	if c != nil {
		if evt.UserID == nil {
			if uidVal, exists := c.Get(CtxUserID); exists {
				if uid, ok := uidVal.(uuid.UUID); ok {
					evt.UserID = &uid
				}
			}
		}
		if evt.Role == "" {
			if roleVal, exists := c.Get(CtxRole); exists {
				if r, ok := roleVal.(string); ok {
					evt.Role = r
				}
			}
		}
		if evt.UserID == nil || evt.Role == "" {
			if uid, role := peekJWTIdentity(c); uid != nil || role != "" {
				if evt.UserID == nil && uid != nil {
					evt.UserID = uid
				}
				if evt.Role == "" && role != "" {
					evt.Role = role
				}
			}
		}

		// Extract Cloudflare headers synchronously if present
		if cfLoc, ok := utils.ExtractGeoFromHeaders(c); ok {
			if evt.Country == "" {
				evt.Country = cfLoc.Country
			}
			if evt.CountryCode == "" {
				evt.CountryCode = cfLoc.CountryCode
			}
			if evt.Region == "" {
				evt.Region = cfLoc.Region
			}
			if evt.City == "" {
				evt.City = cfLoc.City
			}
		}
	}

	// Fast synchronous GeoIP check if local/private/cached
	if w.geoResolver != nil && evt.IPAddress != "" {
		if loc, ok := w.geoResolver.ResolveCached(evt.IPAddress); ok {
			mergeGeoIntoEvent(&evt, loc)
		}
	}

	// Store in in-memory ring buffer for telemetry/testing
	w.eventsMu.Lock()
	w.recentEvents = append(w.recentEvents, evt)
	if len(w.recentEvents) > maxRecentWafEvents {
		w.recentEvents = w.recentEvents[len(w.recentEvents)-maxRecentWafEvents:]
	}
	w.eventsMu.Unlock()

	if w.db == nil {
		return
	}

	go func(e domain.WafEvent) {
		// Resolve uncached public GeoIP asynchronously without blocking the request
		if w.geoResolver != nil && e.IPAddress != "" && (e.Country == "" || e.ISP == "") {
			loc := w.geoResolver.Resolve(e.IPAddress)
			mergeGeoIntoEvent(&e, loc)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// Resolve username from users table if userID is known and username is empty
		if e.UserID != nil && e.Username == "" {
			var u struct {
				Name  string
				Email string
			}
			if err := w.db.WithContext(ctx).Table("users").Select("name, email").Where("id = ?", *e.UserID).Take(&u).Error; err == nil {
				if u.Name != "" && u.Email != "" {
					e.Username = truncateString(u.Name+" ("+u.Email+")", 150)
				} else if u.Email != "" {
					e.Username = truncateString(u.Email, 150)
				} else if u.Name != "" {
					e.Username = truncateString(u.Name, 150)
				}
			}
		}

		_ = w.db.WithContext(ctx).Create(&e).Error
	}(evt)
}

func mergeGeoIntoEvent(e *domain.WafEvent, loc utils.GeoLocation) {
	if (e.Country == "" || e.Country == e.CountryCode) && loc.Country != "" {
		e.Country = truncateString(loc.Country, 100)
	}
	if e.CountryCode == "" && loc.CountryCode != "" {
		e.CountryCode = truncateString(loc.CountryCode, 16)
	}
	if e.Region == "" && loc.Region != "" {
		e.Region = truncateString(loc.Region, 100)
	}
	if e.City == "" && loc.City != "" {
		e.City = truncateString(loc.City, 100)
	}
	if e.ISP == "" && loc.ISP != "" {
		e.ISP = truncateString(loc.ISP, 150)
	}
}

func peekJWTIdentity(c *gin.Context) (*uuid.UUID, string) {
	if c == nil || c.Request == nil {
		return nil, ""
	}
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return nil, ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, ""
	}
	tokenStr := strings.TrimSpace(parts[1])
	if tokenStr == "" {
		return nil, ""
	}
	var claims domain.TokenClaims
	_, _, err := jwt.NewParser().ParseUnverified(tokenStr, &claims)
	if err != nil {
		return nil, ""
	}
	var uidPtr *uuid.UUID
	if claims.UserID != uuid.Nil {
		uid := claims.UserID
		uidPtr = &uid
	}
	return uidPtr, claims.Role
}

func isLoopbackIP(ipStr string) bool {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return ipStr == "localhost" || ipStr == "::1" || ipStr == "127.0.0.1"
	}
	return ip.IsLoopback()
}

type threatSignature struct {
	threatType string
	severity   string
	patterns   []string
}

var wafSignatures = []threatSignature{
	{
		threatType: "SCANNER_PROBE",
		severity:   "medium",
		patterns:   []string{"/.env", "/.git/config", "/.git/", "wp-login.php", "wp-admin", "phpmyadmin"},
	},
	{
		threatType: "PATH_TRAVERSAL",
		severity:   "high",
		patterns:   []string{"../", "..\\", "/etc/passwd"},
	},
	{
		threatType: "SQL_INJECTION",
		severity:   "critical",
		patterns:   []string{"union select", "union all select", "or 1=1", "or '1'='1'", "drop table", "xp_cmdshell"},
	},
	{
		threatType: "XSS",
		severity:   "high",
		patterns:   []string{"<script", "onerror=", "onload=", "javascript:"},
	},
}

func detectThreat(inputs ...string) (string, string, string) {
	for _, raw := range inputs {
		if raw == "" {
			continue
		}
		lower := strings.ToLower(raw)
		for _, sig := range wafSignatures {
			for _, pat := range sig.patterns {
				if strings.Contains(lower, pat) {
					return sig.threatType, sig.severity, raw
				}
			}
		}
	}
	return "", "", ""
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
