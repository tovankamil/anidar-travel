-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - INITIAL SCHEMA MIGRATION (UP)
-- PostgreSQL 16+ ACID Database Schema
-- 100% Native UUID Primary Keys (gen_random_uuid()) & Zero-Deficit Double Entry
-- ============================================================================

-- 0. Enable pgcrypto extension for cryptographic functions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Helper trigger function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- 1. USERS TABLE (Central Identity & Authentication)
-- ============================================================================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    phone VARCHAR(30) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(30) NOT NULL CHECK (role IN ('super_admin', 'finance', 'logistics', 'agent', 'jamaah')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 2. AGENTS TABLE (Partnership Profiles & Multi-Tier Genealogy Tree)
-- ============================================================================
CREATE TABLE IF NOT EXISTS agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    upline_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    referral_code VARCHAR(30) NOT NULL UNIQUE,
    rank_code VARCHAR(10) NOT NULL DEFAULT 'CNPB' CHECK (rank_code IN ('CNPB', 'PB', 'KD', 'M', 'ME', 'GM')),
    has_completed_umrah BOOLEAN NOT NULL DEFAULT FALSE,
    umrah_verified_at TIMESTAMPTZ,
    umrah_verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    wallet_balance NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (wallet_balance >= 0),
    nik VARCHAR(30) UNIQUE,
    bank_name VARCHAR(50),
    bank_account_number VARCHAR(50),
    bank_account_holder VARCHAR(150),
    id_card_image VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_agents_updated_at
    BEFORE UPDATE ON agents
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- B-Tree indices for Agent hierarchy, fast referral validation, and row-level locking
CREATE INDEX idx_agents_upline ON agents(upline_id);
CREATE INDEX idx_agents_referral ON agents(referral_code);
CREATE INDEX idx_agents_wallet_lock ON agents(id, wallet_balance);
CREATE INDEX idx_agents_user_id ON agents(user_id);

-- ============================================================================
-- 3. PACKAGES TABLE (Master Catalog of Agency & Umroh Travel Packages)
-- ============================================================================
CREATE TABLE IF NOT EXISTS packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    category VARCHAR(30) NOT NULL CHECK (category IN ('KEAGENAN', 'REGULER', 'VIP')),
    price NUMERIC(15, 2) NOT NULL CHECK (price >= 0),
    initial_savings NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (initial_savings >= 0),
    base_merchandise NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (base_merchandise >= 0),
    reward_pool NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (reward_pool >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_packages_updated_at
    BEFORE UPDATE ON packages
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE INDEX idx_packages_category ON packages(category);

-- ============================================================================
-- 4. TRANSACTIONS TABLE (Hybrid Invoices & Payment Ledger)
-- ============================================================================
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_no VARCHAR(50) NOT NULL UNIQUE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    package_id UUID NOT NULL REFERENCES packages(id) ON DELETE RESTRICT,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount > 0),
    payment_method VARCHAR(50) NOT NULL,
    payment_channel VARCHAR(50),
    payment_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'expired', 'rejected')),
    gateway_reference VARCHAR(100),
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_transactions_updated_at
    BEFORE UPDATE ON transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- B-Tree indices on transactions
CREATE INDEX idx_transactions_user ON transactions(user_id);
CREATE INDEX idx_transactions_agent ON transactions(agent_id);
CREATE INDEX idx_transactions_package ON transactions(package_id);
CREATE INDEX idx_transactions_invoice ON transactions(invoice_no);

-- Partial index on pending transactions for optimized cron sweeps and expiry checks
CREATE INDEX idx_transactions_pending ON transactions(payment_status) WHERE payment_status = 'pending';

-- ============================================================================
-- 5. MANUAL PAYMENT CONFIRMATIONS TABLE (ATM Slip Verification & AI OCR)
-- ============================================================================
CREATE TABLE IF NOT EXISTS manual_payment_confirmations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
    sender_bank_name VARCHAR(50) NOT NULL,
    sender_account_name VARCHAR(150) NOT NULL,
    transfer_amount NUMERIC(15, 2) NOT NULL CHECK (transfer_amount > 0),
    transfer_time TIMESTAMPTZ NOT NULL,
    receipt_image_url VARCHAR(255) NOT NULL,
    ocr_extracted_data JSONB DEFAULT '{}'::jsonb,
    admin_notes TEXT,
    verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    verified_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_manual_payment_confirmations_updated_at
    BEFORE UPDATE ON manual_payment_confirmations
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- GIN index on OCR extracted JSONB using jsonb_path_ops for fast containment queries
CREATE INDEX idx_manual_payment_ocr_gin ON manual_payment_confirmations USING gin (ocr_extracted_data jsonb_path_ops);
CREATE INDEX idx_manual_payment_status ON manual_payment_confirmations(status);

-- ============================================================================
-- 6. COMMISSIONS TABLE (5-Level Multi-Tier Ujroh Engine)
-- ============================================================================
CREATE TABLE IF NOT EXISTS commissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    beneficiary_agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE RESTRICT,
    generation_level INT NOT NULL CHECK (generation_level BETWEEN 1 AND 5),
    commission_type VARCHAR(50) NOT NULL CHECK (commission_type IN ('direct_sponsor', 'generation_override')),
    amount NUMERIC(15, 2) NOT NULL CHECK (amount > 0),
    is_rank_upgraded BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'credited' CHECK (status IN ('credited', 'reversed', 'pending')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- B-Tree indices on commissions
CREATE INDEX idx_commissions_agent ON commissions(beneficiary_agent_id);
CREATE INDEX idx_commissions_transaction ON commissions(transaction_id);
CREATE INDEX idx_commissions_level ON commissions(generation_level);

-- ============================================================================
-- 7. WITHDRAWALS TABLE (Automated Bank Disbursement Ledger)
-- ============================================================================
CREATE TABLE IF NOT EXISTS withdrawals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    withdrawal_no VARCHAR(50) NOT NULL UNIQUE,
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE RESTRICT,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount > 0),
    disbursement_fee NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (disbursement_fee >= 0),
    net_amount NUMERIC(15, 2) NOT NULL CHECK (net_amount > 0),
    bank_code VARCHAR(30) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    account_name VARCHAR(150) NOT NULL,
    gateway_reference VARCHAR(100),
    status VARCHAR(20) NOT NULL DEFAULT 'processing' CHECK (status IN ('processing', 'success', 'failed', 'rejected')),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_withdrawals_updated_at
    BEFORE UPDATE ON withdrawals
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE INDEX idx_withdrawals_agent ON withdrawals(agent_id);
CREATE INDEX idx_withdrawals_status ON withdrawals(status);

-- ============================================================================
-- 8. SAVINGS_ACCOUNTS TABLE (Pos 1: Rp 100.000 Digital Umroh Savings Ledger)
-- ============================================================================
CREATE TABLE IF NOT EXISTS savings_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    account_number VARCHAR(50) NOT NULL UNIQUE,
    balance NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (balance >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed', 'suspended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_savings_accounts_updated_at
    BEFORE UPDATE ON savings_accounts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE INDEX idx_savings_user ON savings_accounts(user_id);

-- ============================================================================
-- 9. MERCHANDISE_ORDERS TABLE (Pos 2: Starter Kit Logistics & Dynamic Allocation)
-- ============================================================================
CREATE TABLE IF NOT EXISTS merchandise_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    budget_allocated NUMERIC(15, 2) NOT NULL CHECK (budget_allocated >= 0),
    package_items TEXT NOT NULL,
    shipping_status VARCHAR(20) NOT NULL DEFAULT 'processing' CHECK (shipping_status IN ('processing', 'shipped', 'delivered', 'cancelled')),
    courier_name VARCHAR(50),
    tracking_number VARCHAR(100),
    shipped_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER trg_merchandise_orders_updated_at
    BEFORE UPDATE ON merchandise_orders
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE INDEX idx_merchandise_orders_user ON merchandise_orders(user_id);
CREATE INDEX idx_merchandise_shipping_status ON merchandise_orders(shipping_status);

-- ============================================================================
-- 10. REWARD_POOL_LEDGER TABLE (Pos 3: Rp 50.000 Annual Reward Reserve)
-- ============================================================================
CREATE TABLE IF NOT EXISTS reward_pool_ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount > 0),
    description VARCHAR(255) DEFAULT 'Alokasi Reward Pool DP Keagenan',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_reward_pool_tx ON reward_pool_ledger(transaction_id);

-- ============================================================================
-- 11. NOTIFICATION_LOGS TABLE (WhatsApp & Email Multi-Channel Dispatch)
-- ============================================================================
CREATE TABLE IF NOT EXISTS notification_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient VARCHAR(150) NOT NULL,
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('whatsapp', 'email', 'push')),
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'sent' CHECK (status IN ('pending', 'sent', 'failed')),
    sent_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- GIN index on notification payload JSONB using jsonb_path_ops
CREATE INDEX idx_notification_logs_payload_gin ON notification_logs USING gin (payload jsonb_path_ops);
CREATE INDEX idx_notification_logs_recipient ON notification_logs(recipient);
CREATE INDEX idx_notification_logs_event ON notification_logs(event_type);
