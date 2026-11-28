-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - DYNAMIC RBAC MENU PERMISSIONS (UP)
-- Version: 000006
-- ============================================================================

CREATE TABLE IF NOT EXISTS role_menu_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role VARCHAR(30) NOT NULL,
    menu_key VARCHAR(64) NOT NULL,
    is_allowed BOOLEAN NOT NULL DEFAULT true,
    updated_by VARCHAR(150),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(role, menu_key)
);

CREATE INDEX IF NOT EXISTS idx_role_menu_permissions_role ON role_menu_permissions(role);

-- Seed default permissions across all roles and menu keys
INSERT INTO role_menu_permissions (role, menu_key, is_allowed, updated_by)
VALUES
    -- agent (Mitra)
    ('agent', 'dashboard', true, 'system_seed'),
    ('agent', 'packages', true, 'system_seed'),
    ('agent', 'payment', true, 'system_seed'),
    ('agent', 'disbursement', true, 'system_seed'),
    ('agent', 'voice_doa', true, 'system_seed'),
    ('agent', 'passport_ocr', false, 'system_seed'),
    ('agent', 'shop', true, 'system_seed'),
    ('agent', 'profile', true, 'system_seed'),
    ('agent', 'admin_finance', false, 'system_seed'),
    ('agent', 'admin_logistics', false, 'system_seed'),
    ('agent', 'admin_genealogy', false, 'system_seed'),
    ('agent', 'admin_fraud', false, 'system_seed'),
    ('agent', 'admin_it', false, 'system_seed'),
    ('agent', 'admin_notifications', false, 'system_seed'),

    -- jamaah
    ('jamaah', 'dashboard', true, 'system_seed'),
    ('jamaah', 'packages', true, 'system_seed'),
    ('jamaah', 'payment', true, 'system_seed'),
    ('jamaah', 'disbursement', true, 'system_seed'),
    ('jamaah', 'voice_doa', true, 'system_seed'),
    ('jamaah', 'passport_ocr', false, 'system_seed'),
    ('jamaah', 'shop', true, 'system_seed'),
    ('jamaah', 'profile', true, 'system_seed'),
    ('jamaah', 'admin_finance', false, 'system_seed'),
    ('jamaah', 'admin_logistics', false, 'system_seed'),
    ('jamaah', 'admin_genealogy', false, 'system_seed'),
    ('jamaah', 'admin_fraud', false, 'system_seed'),
    ('jamaah', 'admin_it', false, 'system_seed'),
    ('jamaah', 'admin_notifications', false, 'system_seed'),

    -- super_admin (5 mitra menus MUST be false; admin_it is false)
    ('super_admin', 'dashboard', true, 'system_seed'),
    ('super_admin', 'packages', false, 'system_seed'),
    ('super_admin', 'payment', false, 'system_seed'),
    ('super_admin', 'disbursement', false, 'system_seed'),
    ('super_admin', 'voice_doa', false, 'system_seed'),
    ('super_admin', 'passport_ocr', true, 'system_seed'),
    ('super_admin', 'shop', false, 'system_seed'),
    ('super_admin', 'profile', true, 'system_seed'),
    ('super_admin', 'admin_finance', true, 'system_seed'),
    ('super_admin', 'admin_logistics', true, 'system_seed'),
    ('super_admin', 'admin_genealogy', true, 'system_seed'),
    ('super_admin', 'admin_fraud', true, 'system_seed'),
    ('super_admin', 'admin_it', false, 'system_seed'),
    ('super_admin', 'admin_notifications', true, 'system_seed'),

    -- finance
    ('finance', 'dashboard', true, 'system_seed'),
    ('finance', 'packages', false, 'system_seed'),
    ('finance', 'payment', false, 'system_seed'),
    ('finance', 'disbursement', false, 'system_seed'),
    ('finance', 'voice_doa', false, 'system_seed'),
    ('finance', 'passport_ocr', false, 'system_seed'),
    ('finance', 'shop', false, 'system_seed'),
    ('finance', 'profile', true, 'system_seed'),
    ('finance', 'admin_finance', true, 'system_seed'),
    ('finance', 'admin_logistics', false, 'system_seed'),
    ('finance', 'admin_genealogy', false, 'system_seed'),
    ('finance', 'admin_fraud', false, 'system_seed'),
    ('finance', 'admin_it', false, 'system_seed'),
    ('finance', 'admin_notifications', true, 'system_seed'),

    -- logistics
    ('logistics', 'dashboard', true, 'system_seed'),
    ('logistics', 'packages', false, 'system_seed'),
    ('logistics', 'payment', false, 'system_seed'),
    ('logistics', 'disbursement', false, 'system_seed'),
    ('logistics', 'voice_doa', false, 'system_seed'),
    ('logistics', 'passport_ocr', true, 'system_seed'),
    ('logistics', 'shop', false, 'system_seed'),
    ('logistics', 'profile', true, 'system_seed'),
    ('logistics', 'admin_finance', false, 'system_seed'),
    ('logistics', 'admin_logistics', true, 'system_seed'),
    ('logistics', 'admin_genealogy', false, 'system_seed'),
    ('logistics', 'admin_fraud', false, 'system_seed'),
    ('logistics', 'admin_it', false, 'system_seed'),
    ('logistics', 'admin_notifications', false, 'system_seed'),

    -- admin_it
    ('admin_it', 'dashboard', false, 'system_seed'),
    ('admin_it', 'packages', false, 'system_seed'),
    ('admin_it', 'payment', false, 'system_seed'),
    ('admin_it', 'disbursement', false, 'system_seed'),
    ('admin_it', 'voice_doa', false, 'system_seed'),
    ('admin_it', 'passport_ocr', false, 'system_seed'),
    ('admin_it', 'shop', false, 'system_seed'),
    ('admin_it', 'profile', true, 'system_seed'),
    ('admin_it', 'admin_finance', false, 'system_seed'),
    ('admin_it', 'admin_logistics', false, 'system_seed'),
    ('admin_it', 'admin_genealogy', false, 'system_seed'),
    ('admin_it', 'admin_fraud', false, 'system_seed'),
    ('admin_it', 'admin_it', true, 'system_seed'),
    ('admin_it', 'admin_notifications', false, 'system_seed')
ON CONFLICT (role, menu_key) DO NOTHING;
