-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - ADMIN IT, ACTIVITY LOGS & WAF MIGRATION (DOWN)
-- Version: 000005
-- ============================================================================

DELETE FROM users WHERE email = 'admin.it@anidartravel.com';

DROP TABLE IF EXISTS blocked_ips;
DROP TABLE IF EXISTS waf_events;
DROP TABLE IF EXISTS activity_logs;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check
    CHECK (role IN ('super_admin', 'finance', 'logistics', 'agent', 'jamaah'));
