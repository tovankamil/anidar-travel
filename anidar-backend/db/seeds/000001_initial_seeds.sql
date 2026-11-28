-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - INITIAL SEED DATA
-- Seeds: Super Admin, Finance Admin, Logistics Admin, Master Packages, Root Agent
-- Default Password for all seeded users: "Bismillah2026!"
-- Bcrypt Hash ($2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK)
-- ============================================================================

-- 1. SEED SYSTEM ADMIN USERS
INSERT INTO users (id, name, email, phone, password_hash, role, is_active)
VALUES
    (
        'a0000000-0000-0000-0000-000000000001',
        'Super Administrator Anidar',
        'superadmin@anidartravel.com',
        '081100000001',
        '$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK',
        'super_admin',
        TRUE
    ),
    (
        'a0000000-0000-0000-0000-000000000002',
        'Finance Administrator',
        'finance@anidartravel.com',
        '081100000002',
        '$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK',
        'finance',
        TRUE
    ),
    (
        'a0000000-0000-0000-0000-000000000003',
        'Logistics Administrator',
        'logistics@anidartravel.com',
        '081100000003',
        '$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK',
        'logistics',
        TRUE
    )
ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash;

-- 2. SEED ROOT AGENT USER & AGENT PROFILE (Pusat Anidar Travel)
INSERT INTO users (id, name, email, phone, password_hash, role, is_active)
VALUES
    (
        'b0000000-0000-0000-0000-000000000001',
        'Anidar Travel Pusat (Root)',
        'pusat@anidartravel.com',
        '081100000009',
        '$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK',
        'agent',
        TRUE
    )
ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash;

INSERT INTO agents (
    id,
    user_id,
    upline_id,
    referral_code,
    rank_code,
    has_completed_umrah,
    umrah_verified_at,
    umrah_verified_by,
    wallet_balance,
    nik,
    bank_name,
    bank_account_number,
    bank_account_holder,
    status
)
VALUES
    (
        'c0000000-0000-0000-0000-000000000001',
        'b0000000-0000-0000-0000-000000000001',
        NULL,
        'ANIDAR-PUSAT',
        'GM',
        TRUE,
        CURRENT_TIMESTAMP,
        'a0000000-0000-0000-0000-000000000001',
        0.00,
        '3171000000000001',
        'Bank Syariah Indonesia (BSI)',
        '7001234567',
        'PT ANIDAR TRAVEL UTAMA',
        'active'
    )
ON CONFLICT (referral_code) DO NOTHING;

-- 3. SEED MASTER PACKAGES
INSERT INTO packages (
    id,
    code,
    name,
    category,
    price,
    initial_savings,
    base_merchandise,
    reward_pool,
    is_active
)
VALUES
    (
        'd0000000-0000-0000-0000-000000000001',
        'DP-UMROH-1JT',
        'Paket DP Keagenan & Kemitraan Pensyiar Baitullah',
        'KEAGENAN',
        1000000.00,
        100000.00,
        350000.00,
        50000.00,
        TRUE
    ),
    (
        'd0000000-0000-0000-0000-000000000002',
        'REG-9D',
        'Paket Umroh Reguler Syawal 9 Hari (Bintang 4)',
        'REGULER',
        28500000.00,
        0.00,
        0.00,
        0.00,
        TRUE
    ),
    (
        'd0000000-0000-0000-0000-000000000003',
        'VIP-RAMADHAN',
        'Paket Umroh VIP Ramadhan Lailatul Qadar 16 Hari (Bintang 5 Depan Pelataran Haram)',
        'VIP',
        45000000.00,
        0.00,
        0.00,
        0.00,
        TRUE
    )
ON CONFLICT (code) DO NOTHING;
