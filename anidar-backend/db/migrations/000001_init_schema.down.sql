-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - ROLLBACK SCHEMA MIGRATION (DOWN)
-- Reverses 000001_init_schema.up.sql in strict reverse dependency order
-- ============================================================================

DROP TABLE IF EXISTS notification_logs CASCADE;
DROP TABLE IF EXISTS reward_pool_ledger CASCADE;
DROP TABLE IF EXISTS merchandise_orders CASCADE;
DROP TABLE IF EXISTS savings_accounts CASCADE;
DROP TABLE IF EXISTS withdrawals CASCADE;
DROP TABLE IF EXISTS commissions CASCADE;
DROP TABLE IF EXISTS manual_payment_confirmations CASCADE;
DROP TABLE IF EXISTS transactions CASCADE;
DROP TABLE IF EXISTS packages CASCADE;
DROP TABLE IF EXISTS agents CASCADE;
DROP TABLE IF EXISTS users CASCADE;

DROP FUNCTION IF EXISTS update_updated_at_column CASCADE;
