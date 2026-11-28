-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - WAF GEO & MITRA THREAT DETECTION (DOWN)
-- Version: 000007
-- ============================================================================

DROP INDEX IF EXISTS idx_waf_events_country_code;
DROP INDEX IF EXISTS idx_waf_events_user_id;

ALTER TABLE waf_events
    DROP COLUMN IF EXISTS isp,
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS region,
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS role,
    DROP COLUMN IF EXISTS username,
    DROP COLUMN IF EXISTS user_id;

ALTER TABLE activity_logs
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS region,
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS country;
