package domain

import (
	"time"

	"github.com/google/uuid"
)

// ActivityLog represents an API audit trail entry in activity_logs table
type ActivityLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	Username   string     `gorm:"type:varchar(150)" json:"username"`
	Role       string     `gorm:"type:varchar(30)" json:"role"`
	IPAddress  string     `gorm:"type:varchar(64)" json:"ip_address"`
	UserAgent  string     `gorm:"type:text" json:"user_agent"`
	Method     string     `gorm:"type:varchar(10)" json:"method"`
	Path       string     `gorm:"type:text" json:"path"`
	StatusCode int        `gorm:"type:int" json:"status_code"`
	LatencyMs  float64    `gorm:"type:double precision" json:"latency_ms"`
	Action     string     `gorm:"type:varchar(150)" json:"action"`
	CreatedAt  time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}

// WafEvent represents a security threat or DDoS flood event in waf_events table
type WafEvent struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	IPAddress      string    `gorm:"type:varchar(64)" json:"ip_address"`
	ThreatType     string    `gorm:"type:varchar(50)" json:"threat_type"`
	Severity       string    `gorm:"type:varchar(20)" json:"severity"`
	Method         string    `gorm:"type:varchar(10)" json:"method"`
	Path           string    `gorm:"type:text" json:"path"`
	PayloadSnippet string    `gorm:"type:text" json:"payload_snippet"`
	Blocked        bool      `gorm:"default:false" json:"blocked"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (WafEvent) TableName() string {
	return "waf_events"
}

// BlockedIP represents a blocked IP address in blocked_ips table
type BlockedIP struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	IPAddress string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"ip_address"`
	Reason    string    `gorm:"type:text" json:"reason"`
	BlockedBy string    `gorm:"type:varchar(150)" json:"blocked_by"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (BlockedIP) TableName() string {
	return "blocked_ips"
}

// TrafficPoint represents a 1-second traffic bucket for the telemetry chart
type TrafficPoint struct {
	Timestamp string `json:"timestamp"`
	Requests  int64  `json:"requests"`
	Blocked   int64  `json:"blocked"`
}

// IPTrafficStat represents per-IP request volume and block status
type IPTrafficStat struct {
	IPAddress       string `json:"ip_address"`
	RequestsLast10s int64  `json:"requests_last_10s"`
	RequestsLast60s int64  `json:"requests_last_60s"`
	IsBlocked       bool   `json:"is_blocked"`
}

// ServerTelemetry represents real-time server, database, traffic, and WAF metrics
type ServerTelemetry struct {
	CPUPercent       float64         `json:"cpu_percent"`
	NumCPU           int             `json:"num_cpu"`
	NumGoroutines    int             `json:"num_goroutines"`
	MemoryAllocMB    float64         `json:"memory_alloc_mb"`
	MemorySysMB      float64         `json:"memory_sys_mb"`
	HostMemTotalMB   float64         `json:"host_mem_total_mb"`
	HostMemUsedMB    float64         `json:"host_mem_used_mb"`
	HostMemPercent   float64         `json:"host_mem_percent"`
	UptimeSeconds    float64         `json:"uptime_seconds"`
	RequestsPerSec   float64         `json:"requests_per_sec"`
	TotalRequests    int64           `json:"total_requests"`
	TotalClientErrs  int64           `json:"total_client_errors"`
	TotalServerErrs  int64           `json:"total_server_errors"`
	DDoSAlert        bool            `json:"ddos_alert"`
	ActiveBlockedIPs int64           `json:"active_blocked_ips"`
	TotalWafEvents   int64           `json:"total_waf_events"`
	DBOpenConns      int             `json:"db_open_conns"`
	DBInUseConns     int             `json:"db_in_use_conns"`
	DBIdleConns      int             `json:"db_idle_conns"`
	TrafficHistory   []TrafficPoint  `json:"traffic_history"`
	TopIPs           []IPTrafficStat `json:"top_ips"`
}

// DBTableInfo represents metadata for a public PostgreSQL table
type DBTableInfo struct {
	Name     string `json:"name"`
	RowCount int64  `json:"row_count"`
}

// DBTableRowsResponse represents paginated rows of a database table
type DBTableRowsResponse struct {
	Table   string                   `json:"table"`
	Columns []string                 `json:"columns"`
	Rows    []map[string]interface{} `json:"rows"`
	Total   int64                    `json:"total"`
	Page    int                      `json:"page"`
	Limit   int                      `json:"limit"`
}

// DBRowMutationRequest represents a create or update payload for a database row
type DBRowMutationRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

// BlockIPRequest represents a request to block an IP address
type BlockIPRequest struct {
	IPAddress string `json:"ip_address" binding:"required"`
	Reason    string `json:"reason"`
}

// UnblockIPRequest represents a request to unblock an IP address
type UnblockIPRequest struct {
	IPAddress string `json:"ip_address" binding:"required"`
}
