-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - PASSPORT OCR & FRAUD CONTROL MIGRATION
-- Version: 000002
-- ============================================================================

-- ============================================================================
-- 1. JAMAAH_PASSPORTS TABLE (ICAO 9303 TD3 MRZ & Umrah 6-Month Eligibility)
-- ============================================================================
CREATE TABLE IF NOT EXISTS jamaah_passports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    passport_number VARCHAR(30) NOT NULL UNIQUE,
    full_name VARCHAR(150),
    nationality VARCHAR(10),
    issuing_country VARCHAR(10),
    date_of_birth DATE,
    sex VARCHAR(5),
    expiry_date DATE,
    mrz_line1 VARCHAR(60),
    mrz_line2 VARCHAR(60),
    check_digit_valid BOOLEAN NOT NULL DEFAULT FALSE,
    is_umrah_eligible BOOLEAN NOT NULL DEFAULT FALSE,
    confidence_score NUMERIC(5, 2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_jamaah_passports_user_id ON jamaah_passports(user_id);
CREATE INDEX IF NOT EXISTS idx_jamaah_passports_umrah_eligible ON jamaah_passports(is_umrah_eligible);

-- ============================================================================
-- 2. FRAUD_LOGS TABLE (Anti-Akun Bodong: 1 NIK 1 Akun + Device Fingerprint)
-- ============================================================================
CREATE TABLE IF NOT EXISTS fraud_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    device_fingerprint VARCHAR(128) NOT NULL,
    ip_address VARCHAR(64),
    nik VARCHAR(30),
    event_type VARCHAR(50) NOT NULL,
    risk_score INT NOT NULL DEFAULT 0,
    is_blocked BOOLEAN NOT NULL DEFAULT FALSE,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_fraud_logs_device_fp ON fraud_logs(device_fingerprint);
CREATE INDEX IF NOT EXISTS idx_fraud_logs_nik ON fraud_logs(nik);
CREATE INDEX IF NOT EXISTS idx_fraud_logs_event_type ON fraud_logs(event_type);
CREATE INDEX IF NOT EXISTS idx_fraud_logs_is_blocked ON fraud_logs(is_blocked);
CREATE INDEX IF NOT EXISTS idx_fraud_logs_created_at ON fraud_logs(created_at DESC);
