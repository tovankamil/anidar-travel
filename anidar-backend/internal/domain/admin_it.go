package domain

import (
	"time"

	"github.com/google/uuid"
)

// ActivityLog represents an API audit trail entry in activity_logs table
type ActivityLog struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	Username    string     `gorm:"type:varchar(150)" json:"username"`
	Role        string     `gorm:"type:varchar(30)" json:"role"`
	IPAddress   string     `gorm:"type:varchar(64)" json:"ip_address"`
	Country     string     `gorm:"type:varchar(100);default:''" json:"country"`
	CountryCode string     `gorm:"type:varchar(16);default:''" json:"country_code"`
	Region      string     `gorm:"type:varchar(100);default:''" json:"region"`
	City        string     `gorm:"type:varchar(100);default:''" json:"city"`
	UserAgent   string     `gorm:"type:text" json:"user_agent"`
	Method      string     `gorm:"type:varchar(10)" json:"method"`
	Path        string     `gorm:"type:text" json:"path"`
	StatusCode  int        `gorm:"type:int" json:"status_code"`
	LatencyMs   float64    `gorm:"type:double precision" json:"latency_ms"`
	Action      string     `gorm:"type:varchar(150)" json:"action"`
	CreatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}

// WafEvent represents a security threat or DDoS flood event in waf_events table
type WafEvent struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	Username       string     `gorm:"type:varchar(150);default:''" json:"username"`
	Role           string     `gorm:"type:varchar(30);default:''" json:"role"`
	IPAddress      string     `gorm:"type:varchar(64)" json:"ip_address"`
	Country        string     `gorm:"type:varchar(100);default:''" json:"country"`
	CountryCode    string     `gorm:"type:varchar(16);default:''" json:"country_code"`
	Region         string     `gorm:"type:varchar(100);default:''" json:"region"`
	City           string     `gorm:"type:varchar(100);default:''" json:"city"`
	ISP            string     `gorm:"type:varchar(150);default:''" json:"isp"`
	ThreatType     string     `gorm:"type:varchar(50)" json:"threat_type"`
	Severity       string     `gorm:"type:varchar(20)" json:"severity"`
	Method         string     `gorm:"type:varchar(10)" json:"method"`
	Path           string     `gorm:"type:text" json:"path"`
	PayloadSnippet string     `gorm:"type:text" json:"payload_snippet"`
	Blocked        bool       `gorm:"default:false" json:"blocked"`
	CreatedAt      time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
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
	Country         string `json:"country"`
	CountryCode     string `json:"country_code"`
	Region          string `json:"region"`
	City            string `json:"city"`
	ISP             string `json:"isp"`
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

// SuspendUserRequest represents a request to suspend or unsuspend a user account
type SuspendUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Reason string `json:"reason"`
}

// PublicLocaleResponse represents the detected client geolocation and default UI locale
type PublicLocaleResponse struct {
	IP            string `json:"ip"`
	Country       string `json:"country"`
	CountryCode   string `json:"country_code"`
	Region        string `json:"region"`
	City          string `json:"city"`
	DefaultLocale string `json:"default_locale"`
}

// RoleMenuPermission represents a dynamic RBAC menu permission entry in role_menu_permissions table
type RoleMenuPermission struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Role      string    `gorm:"type:varchar(30);not null;uniqueIndex:idx_role_menu_key" json:"role"`
	MenuKey   string    `gorm:"type:varchar(64);not null;uniqueIndex:idx_role_menu_key" json:"menu_key"`
	IsAllowed bool      `gorm:"not null" json:"is_allowed"`
	UpdatedBy string    `gorm:"type:varchar(150)" json:"updated_by"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (RoleMenuPermission) TableName() string {
	return "role_menu_permissions"
}

// RBACMyMenusResponse represents the allowed menu keys for the authenticated user's role
type RBACMyMenusResponse struct {
	Role         string   `json:"role"`
	AllowedMenus []string `json:"allowed_menus"`
}

// RBACRoleDefinition describes a role in the RBAC matrix UI
type RBACRoleDefinition struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	LabelEn string `json:"label_en"`
}

// RBACMenuDefinition describes a menu/route in the RBAC matrix UI
type RBACMenuDefinition struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	LabelEn string `json:"label_en"`
	Group   string `json:"group"`
}

// RBACMatrixResponse represents the full role-to-menu permission matrix
type RBACMatrixResponse struct {
	Roles       []RBACRoleDefinition       `json:"roles"`
	Menus       []RBACMenuDefinition       `json:"menus"`
	Permissions map[string]map[string]bool `json:"permissions"`
}

// UpdateRBACMatrixRequest represents a request to update the RBAC permission matrix
type UpdateRBACMatrixRequest struct {
	Permissions map[string]map[string]bool `json:"permissions" binding:"required"`
}

// RBACRoles defines the canonical ordered list of RBAC-managed roles
var RBACRoles = []string{
	RoleAgent,
	RoleJamaah,
	RoleSuperAdmin,
	RoleFinance,
	RoleLogistics,
	RoleAdminIT,
}

// RBACRoleDefinitions defines the canonical ordered list of RBAC-managed roles with labels
var RBACRoleDefinitions = []RBACRoleDefinition{
	{Key: RoleAgent, Label: "Mitra Syiar", LabelEn: "Partner"},
	{Key: RoleJamaah, Label: "Jamaah", LabelEn: "Pilgrim"},
	{Key: RoleSuperAdmin, Label: "Super Admin", LabelEn: "Super Admin"},
	{Key: RoleFinance, Label: "Finance", LabelEn: "Finance"},
	{Key: RoleLogistics, Label: "Logistik", LabelEn: "Logistics"},
	{Key: RoleAdminIT, Label: "Admin IT", LabelEn: "Admin IT"},
}

// RBACMenuDefinitions defines the canonical ordered list of RBAC-managed menus with labels & groups
var RBACMenuDefinitions = []RBACMenuDefinition{
	{Key: "dashboard", Label: "Ringkasan", LabelEn: "Overview", Group: "general"},
	{Key: "packages", Label: "Paket Umroh", LabelEn: "Umrah Packages", Group: "mitra"},
	{Key: "payment", Label: "Pembayaran DP", LabelEn: "DP Payment", Group: "mitra"},
	{Key: "disbursement", Label: "Pencairan & Tabungan", LabelEn: "Disbursement & Savings", Group: "mitra"},
	{Key: "voice_doa", Label: "Voice Doa Ka'bah", LabelEn: "Ka'bah Voice Dua", Group: "mitra"},
	{Key: "shop", Label: "Toko Ibadah", LabelEn: "Worship Shop", Group: "mitra"},
	{Key: "passport_ocr", Label: "AI OCR Paspor", LabelEn: "AI Passport OCR", Group: "admin"},
	{Key: "profile", Label: "Profil & Keamanan", LabelEn: "Profile & Security", Group: "general"},
	{Key: "admin_finance", Label: "Approval Finance", LabelEn: "Finance Approval", Group: "admin"},
	{Key: "admin_logistics", Label: "Logistik Pengiriman", LabelEn: "Shipping Logistics", Group: "admin"},
	{Key: "admin_genealogy", Label: "Genealogi & Ka'bah", LabelEn: "Genealogy & Ka'bah", Group: "admin"},
	{Key: "admin_fraud", Label: "Fraud Control", LabelEn: "Fraud Control", Group: "admin"},
	{Key: "admin_it", Label: "IT, WAF & Database", LabelEn: "IT, WAF & Database", Group: "admin"},
	{Key: "admin_notifications", Label: "Log Notifikasi", LabelEn: "Notification Logs", Group: "admin"},
}

// RBACMenuKeys defines the canonical ordered list of RBAC-managed menu/feature keys
var RBACMenuKeys = []string{
	"dashboard",
	"packages",
	"payment",
	"disbursement",
	"voice_doa",
	"passport_ocr",
	"shop",
	"profile",
	"admin_finance",
	"admin_logistics",
	"admin_genealogy",
	"admin_fraud",
	"admin_it",
	"admin_notifications",
}

// DefaultRBACMatrix returns a fresh copy of the default role-to-menu permissions matrix.
func DefaultRBACMatrix() map[string]map[string]bool {
	defaults := map[string][]string{
		RoleAgent: {"dashboard", "packages", "payment", "disbursement", "voice_doa", "shop", "profile"},
		RoleJamaah: {
			"dashboard", "packages", "payment", "disbursement", "voice_doa", "shop", "profile",
		},
		RoleSuperAdmin: {
			"dashboard", "admin_finance", "admin_logistics", "admin_genealogy",
			"admin_fraud", "admin_notifications", "passport_ocr", "profile",
		},
		RoleFinance:   {"dashboard", "admin_finance", "admin_notifications", "profile"},
		RoleLogistics: {"dashboard", "admin_logistics", "passport_ocr", "profile"},
		RoleAdminIT:   {"admin_it", "profile"},
	}

	matrix := make(map[string]map[string]bool, len(RBACRoles))
	for _, role := range RBACRoles {
		row := make(map[string]bool, len(RBACMenuKeys))
		for _, menu := range RBACMenuKeys {
			row[menu] = false
		}
		for _, allowed := range defaults[role] {
			row[allowed] = true
		}
		matrix[role] = row
	}
	return matrix
}
