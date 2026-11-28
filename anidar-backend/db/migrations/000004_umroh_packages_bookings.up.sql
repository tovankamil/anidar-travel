-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - UMROH PACKAGES & BOOKINGS MIGRATION
-- Version: 000004
-- ============================================================================

-- ============================================================================
-- 1. EXTEND PACKAGES TABLE WITH TRAVEL DETAILS
-- ============================================================================
ALTER TABLE packages ADD COLUMN IF NOT EXISTS departure_date DATE;
ALTER TABLE packages ADD COLUMN IF NOT EXISTS duration_days INT NOT NULL DEFAULT 9;
ALTER TABLE packages ADD COLUMN IF NOT EXISTS hotel_makkah VARCHAR(150) DEFAULT '';
ALTER TABLE packages ADD COLUMN IF NOT EXISTS hotel_madinah VARCHAR(150) DEFAULT '';
ALTER TABLE packages ADD COLUMN IF NOT EXISTS airline VARCHAR(100) DEFAULT '';
ALTER TABLE packages ADD COLUMN IF NOT EXISTS quota INT NOT NULL DEFAULT 45;
ALTER TABLE packages ADD COLUMN IF NOT EXISTS available_seats INT NOT NULL DEFAULT 45;
ALTER TABLE packages ADD COLUMN IF NOT EXISTS description TEXT DEFAULT '';
ALTER TABLE packages ADD COLUMN IF NOT EXISTS image_url VARCHAR(255) DEFAULT '';

-- ============================================================================
-- 2. UPDATE EXISTING SEED PACKAGES & INSERT UMROH-TURKI-12D
-- ============================================================================
UPDATE packages
SET
    duration_days = 0,
    hotel_makkah = '-',
    hotel_madinah = '-',
    airline = '-',
    quota = 999,
    available_seats = 999,
    description = 'Paket DP pendaftaran kemitraan & keagenan Pensyiar Baitullah termasuk tabungan awal Rp 100.000 dan starter kit.',
    image_url = '/images/packages/dp-keagenan.jpg'
WHERE code = 'DP-UMROH-1JT';

UPDATE packages
SET
    departure_date = '2026-08-15',
    duration_days = 9,
    hotel_makkah = 'Pullman Zamzam Makkah (Bintang 4)',
    hotel_madinah = 'Anwar Al Madinah Movenpick (Bintang 4)',
    airline = 'Saudi Arabian Airlines (Direct)',
    quota = 45,
    available_seats = 45,
    description = 'Paket Umroh Reguler 9 Hari penerbangan direct dengan akomodasi hotel bintang 4 nyaman dan pembimbing manasik bersertifikat.',
    image_url = '/images/packages/umroh-reguler-9d.jpg'
WHERE code = 'REG-9D';

UPDATE packages
SET
    departure_date = '2026-09-20',
    duration_days = 16,
    hotel_makkah = 'Swissotel Al Maqam Makkah (Bintang 5)',
    hotel_madinah = 'The Oberoi Madinah (Bintang 5)',
    airline = 'Garuda Indonesia (Direct)',
    quota = 30,
    available_seats = 30,
    description = 'Paket Umroh VIP Ramadhan Lailatul Qadar 16 Hari dengan hotel bintang 5 tepat di depan pelataran Masjidil Haram dan Masjid Nabawi.',
    image_url = '/images/packages/umroh-vip-ramadhan.jpg'
WHERE code = 'VIP-RAMADHAN';

INSERT INTO packages (
    id,
    code,
    name,
    category,
    price,
    initial_savings,
    base_merchandise,
    reward_pool,
    is_active,
    departure_date,
    duration_days,
    hotel_makkah,
    hotel_madinah,
    airline,
    quota,
    available_seats,
    description,
    image_url
)
VALUES (
    'd0000000-0000-0000-0000-000000000004',
    'UMROH-TURKI-12D',
    'Paket Umroh Plus Turki Cappadocia 12 Hari',
    'VIP',
    36500000.00,
    0.00,
    0.00,
    0.00,
    TRUE,
    '2026-10-10',
    12,
    'Hilton Suites Jabal Omar (Bintang 5)',
    'Crowne Plaza Madinah (Bintang 5)',
    'Turkish Airlines',
    35,
    35,
    'Perjalanan spiritual Umroh di Tanah Suci dilanjutkan wisata religi bersejarah ke Istanbul dan Cappadocia Turki.',
    '/images/packages/umroh-turki-12d.jpg'
)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    category = EXCLUDED.category,
    price = EXCLUDED.price,
    departure_date = EXCLUDED.departure_date,
    duration_days = EXCLUDED.duration_days,
    hotel_makkah = EXCLUDED.hotel_makkah,
    hotel_madinah = EXCLUDED.hotel_madinah,
    airline = EXCLUDED.airline,
    quota = EXCLUDED.quota,
    available_seats = EXCLUDED.available_seats,
    description = EXCLUDED.description,
    image_url = EXCLUDED.image_url,
    is_active = EXCLUDED.is_active;

-- ============================================================================
-- 3. CREATE UMROH_BOOKINGS TABLE
-- ============================================================================
CREATE TABLE IF NOT EXISTS umroh_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_no VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    package_id UUID NOT NULL REFERENCES packages(id),
    agent_id UUID NULL REFERENCES agents(id),
    pax_count INT NOT NULL CHECK (pax_count > 0),
    total_price NUMERIC(15, 2) NOT NULL,
    savings_used NUMERIC(15, 2) NOT NULL DEFAULT 0,
    wallet_used NUMERIC(15, 2) NOT NULL DEFAULT 0,
    remaining_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    payment_method VARCHAR(30) NOT NULL DEFAULT 'transfer',
    status VARCHAR(20) NOT NULL DEFAULT 'pending_dp' CHECK (status IN ('pending_dp', 'dp_paid', 'paid_in_full', 'departed', 'cancelled')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

DROP TRIGGER IF EXISTS trg_umroh_bookings_updated_at ON umroh_bookings;
CREATE TRIGGER trg_umroh_bookings_updated_at
    BEFORE UPDATE ON umroh_bookings
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE INDEX IF NOT EXISTS idx_umroh_bookings_user_id ON umroh_bookings(user_id);
CREATE INDEX IF NOT EXISTS idx_umroh_bookings_package_id ON umroh_bookings(package_id);
CREATE INDEX IF NOT EXISTS idx_umroh_bookings_status ON umroh_bookings(status);
CREATE INDEX IF NOT EXISTS idx_umroh_bookings_created_at ON umroh_bookings(created_at DESC);
