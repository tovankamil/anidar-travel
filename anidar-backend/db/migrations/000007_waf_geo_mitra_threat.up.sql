-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - WAF GEO & MITRA THREAT DETECTION (UP)
-- Version: 000007
-- ============================================================================

-- 1. Enrich waf_events with user identity & IP geolocation columns
ALTER TABLE waf_events
    ADD COLUMN IF NOT EXISTS user_id UUID NULL,
    ADD COLUMN IF NOT EXISTS username VARCHAR(150) DEFAULT '',
    ADD COLUMN IF NOT EXISTS role VARCHAR(30) DEFAULT '',
    ADD COLUMN IF NOT EXISTS country VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(16) DEFAULT '',
    ADD COLUMN IF NOT EXISTS region VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS city VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS isp VARCHAR(150) DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_waf_events_user_id ON waf_events(user_id);
CREATE INDEX IF NOT EXISTS idx_waf_events_country_code ON waf_events(country_code);

-- 2. Enrich activity_logs with IP geolocation columns
ALTER TABLE activity_logs
    ADD COLUMN IF NOT EXISTS country VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(16) DEFAULT '',
    ADD COLUMN IF NOT EXISTS region VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS city VARCHAR(100) DEFAULT '';
