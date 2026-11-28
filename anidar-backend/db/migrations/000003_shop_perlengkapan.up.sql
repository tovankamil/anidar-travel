-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - SHOP PERLENGKAPAN IBADAH MIGRATION
-- Version: 000003
-- ============================================================================

-- ============================================================================
-- 1. SHOP_PRODUCTS TABLE
-- ============================================================================
CREATE TABLE IF NOT EXISTS shop_products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sku VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(150) NOT NULL,
    category VARCHAR(50) NOT NULL,
    description TEXT,
    price NUMERIC(15, 2) NOT NULL CHECK (price >= 0),
    stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0),
    image_url VARCHAR(255),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shop_products_category ON shop_products(category);
CREATE INDEX IF NOT EXISTS idx_shop_products_is_active ON shop_products(is_active);

-- ============================================================================
-- 2. SHOP_ORDERS TABLE
-- ============================================================================
CREATE TABLE IF NOT EXISTS shop_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_no VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    total_amount NUMERIC(15, 2) NOT NULL CHECK (total_amount > 0),
    payment_method VARCHAR(30) NOT NULL CHECK (payment_method IN ('wallet_ujroh', 'transfer')),
    payment_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    shipping_status VARCHAR(20) NOT NULL DEFAULT 'processing',
    shipping_address TEXT NOT NULL,
    courier_name VARCHAR(50),
    tracking_number VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_shop_orders_user_id ON shop_orders(user_id);
CREATE INDEX IF NOT EXISTS idx_shop_orders_shipping_status ON shop_orders(shipping_status);
CREATE INDEX IF NOT EXISTS idx_shop_orders_created_at ON shop_orders(created_at DESC);

-- ============================================================================
-- 3. SHOP_ORDER_ITEMS TABLE
-- ============================================================================
CREATE TABLE IF NOT EXISTS shop_order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES shop_orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES shop_products(id),
    product_name VARCHAR(150) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(15, 2) NOT NULL,
    subtotal NUMERIC(15, 2) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_shop_order_items_order_id ON shop_order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_shop_order_items_product_id ON shop_order_items(product_id);

-- ============================================================================
-- 4. SEED 6 AUTHENTIC UMRAH EQUIPMENT PRODUCTS
-- ============================================================================
INSERT INTO shop_products (sku, name, category, description, price, stock, image_url, is_active)
VALUES
    (
        'PRD-IHRAM-001',
        'Kain Ihram Katun Premium',
        'pakaian_ibadah',
        'Kain ihram 100% katun tebal lembut, menyerap keringat dengan baik dan nyaman digunakan untuk ibadah Umroh & Haji.',
        225000.00,
        50,
        '/images/shop/kain-ihram-katun.jpg',
        TRUE
    ),
    (
        'PRD-MUKENA-002',
        'Mukena Syar''i Katun Jepang',
        'pakaian_ibadah',
        'Mukena syar''i berbahan katun Jepang adem, tidak menerawang, dilengkapi tas travel ringkas untuk ibadah di Tanah Suci.',
        285000.00,
        40,
        '/images/shop/mukena-katun-jepang.jpg',
        TRUE
    ),
    (
        'PRD-KOPER-003',
        'Koper Kabin Hardcase Anidar 20"',
        'tas_koper',
        'Koper kabin hardcase ABS+PC 20 inch berlogo resmi Anidar Travel dengan kunci TSA lock dan 4 roda putar 360 derajat.',
        650000.00,
        25,
        '/images/shop/koper-kabin-anidar-20.jpg',
        TRUE
    ),
    (
        'PRD-SABUK-004',
        'Sabuk Ihram & Kantong Batu',
        'aksesoris',
        'Sabuk ihram gesper kokoh dengan saku tersembunyi untuk paspor/uang serta kantong batu kerikil lempar jumrah.',
        75000.00,
        100,
        '/images/shop/sabuk-ihram-kantong-batu.jpg',
        TRUE
    ),
    (
        'PRD-BUKU-005',
        'Buku Panduan Manasik & Doa Saku',
        'buku_panduan',
        'Buku panduan lengkap tata cara manasik Umroh sesuai sunnah disertai doa-doa harian bertali kalung praktis.',
        45000.00,
        150,
        '/images/shop/buku-manasik-saku.jpg',
        TRUE
    ),
    (
        'PRD-PAKET-006',
        'Paket Perlengkapan Umroh Lengkap',
        'paket_lengkap',
        'Paket komplit perlengkapan Umroh Anidar: Koper Kabin 20", Kain Ihram/Mukena, Sabuk Ihram, Buku Manasik, dan Tas Paspor.',
        1150000.00,
        20,
        '/images/shop/paket-umroh-lengkap.jpg',
        TRUE
    )
ON CONFLICT (sku) DO NOTHING;
