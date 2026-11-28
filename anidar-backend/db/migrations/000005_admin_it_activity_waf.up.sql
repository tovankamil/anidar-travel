-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - ADMIN IT, ACTIVITY LOGS & WAF MIGRATION (UP)
-- Version: 000005
-- ============================================================================

-- 1. Update users role CHECK constraint to include 'admin_it'
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check
    CHECK (role IN ('super_admin', 'finance', 'logistics', 'agent', 'jamaah', 'admin_it'));

-- 2. Activity Logs Table (Audit Trail for /api/v1/*)
CREATE TABLE IF NOT EXISTS activity_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NULL,
    username VARCHAR(150),
    role VARCHAR(30),
    ip_address VARCHAR(64),
    user_agent TEXT,
    method VARCHAR(10),
    path TEXT,
    status_code INT,
    latency_ms DOUBLE PRECISION,
    action VARCHAR(150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at ON activity_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_user_id ON activity_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_ip_address ON activity_logs(ip_address);
CREATE INDEX IF NOT EXISTS idx_activity_logs_status_code ON activity_logs(status_code);

-- 3. WAF Events Table (SQLi, XSS, Path Traversal, Scanner Probes, DDoS Flood)
CREATE TABLE IF NOT EXISTS waf_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ip_address VARCHAR(64),
    threat_type VARCHAR(50),
    severity VARCHAR(20),
    method VARCHAR(10),
    path TEXT,
    payload_snippet TEXT,
    blocked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_waf_events_created_at ON waf_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_waf_events_threat_type ON waf_events(threat_type);
CREATE INDEX IF NOT EXISTS idx_waf_events_ip_address ON waf_events(ip_address);

-- 4. Blocked IPs Table (Manual & WAF IP Blocklist)
CREATE TABLE IF NOT EXISTS blocked_ips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ip_address VARCHAR(64) UNIQUE NOT NULL,
    reason TEXT,
    blocked_by VARCHAR(150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 5. Seed Admin IT User (Default password: Bismillah2026!)
INSERT INTO users (name, email, phone, password_hash, role, is_active)
VALUES (
    'Admin IT Operations',
    'admin.it@anidartravel.com',
    '081100000099',
    '$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK',
    'admin_it',
    TRUE
)
ON CONFLICT (email) DO NOTHING;
