-- ============================================================================
-- ROLLBACK: UMROH PACKAGES & BOOKINGS MIGRATION
-- Version: 000004
-- ============================================================================

DROP TRIGGER IF EXISTS trg_umroh_bookings_updated_at ON umroh_bookings;
DROP TABLE IF EXISTS umroh_bookings;

DELETE FROM packages WHERE code = 'UMROH-TURKI-12D';

ALTER TABLE packages
    DROP COLUMN IF EXISTS departure_date,
    DROP COLUMN IF EXISTS duration_days,
    DROP COLUMN IF EXISTS hotel_makkah,
    DROP COLUMN IF EXISTS hotel_madinah,
    DROP COLUMN IF EXISTS airline,
    DROP COLUMN IF EXISTS quota,
    DROP COLUMN IF EXISTS available_seats,
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS image_url;
