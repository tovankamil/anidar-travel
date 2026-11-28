package middleware

import (
	"bytes"
	"context"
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

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	defaultDDoSThreshold10s = 120
	trafficHistorySeconds   = 30
	maxInspectBodyBytes     = 64 * 1024
)

type trafficBucket struct {
	sec      int64
	requests int64
	blocked  int64
}

// WAFEngine provides thread-safe IP blocklist, DDoS flood detection,
// payload inspection (SQLi/XSS/Path Traversal/Scanner), and traffic telemetry.
type WAFEngine struct {
	db             *gorm.DB
	blockedMu      sync.RWMutex
	blockedIPs     map[string]bool
	statsMu        sync.Mutex
	ipTimestamps   map[string][]int64
	lastDDoSLog    map[string]time.Time
	trafficBuckets [trafficHistorySeconds]trafficBucket
	ddosThreshold  int
	ddosAlertUntil atomic.Int64
}

// DefaultWAF holds the active WAFEngine initialized by WAFMiddleware.
var DefaultWAF *WAFEngine

// NewWAFEngine creates a new WAFEngine and loads blocked IPs from DB if provided.
func NewWAFEngine(db *gorm.DB) *WAFEngine {
	w := &WAFEngine{
		db:            db,
		blockedIPs:    make(map[string]bool),
		ipTimestamps:  make(map[string][]int64),
		lastDDoSLog:   make(map[string]time.Time),
		ddosThreshold: defaultDDoSThreshold10s,
	}
	w.loadBlockedIPs()
	return w
}

// WAFMiddleware initializes DefaultWAF and returns the Gin WAF middleware handler.
func WAFMiddleware(db *gorm.DB) gin.HandlerFunc {
	DefaultWAF = NewWAFEngine(db)
	return DefaultWAF.Middleware()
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
				w.persistWafEvent(domain.WafEvent{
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
			w.persistWafEvent(domain.WafEvent{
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

func (w *WAFEngine) persistWafEvent(evt domain.WafEvent) {
	if w.db == nil {
		return
	}
	go func(e domain.WafEvent) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = w.db.WithContext(ctx).Create(&e).Error
	}(evt)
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
