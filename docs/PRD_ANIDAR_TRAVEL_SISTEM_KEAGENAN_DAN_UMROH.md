# PRODUCT REQUIREMENT DOCUMENT (PRD)
# ANIDAR TRAVEL SMART ECOSYSTEM
## Sistem Informasi Terpadu Manajemen Travel Umroh, Keagenan Multi-Tier Syariah, & PWA Mobile-First

**Nomor Dokumen:** PRD-001/ANIDAR-TECH/XI/2026  
**Versi Produk:** 1.0.0 (Production Release Target)  
**Tanggal Terbit:** 24 November 2026  
**Status Dokumen:** Approved Technical & Business Architecture  
**Tech Stack Utama:**  
- **Backend:** Golang 1.22+ (Clean Architecture, Gin Web Framework, GORM / pgx driver)  
- **Database:** jigreSQL 16+ (ACID Transactional, Recursive CTE, Row-Level Locking, JSONB)  
- **Frontend:** React 19 (Vite, Tailwind CSS, Zustand State Management, Mobile-First PWA)  
- **Payment & Payout:** Midtrans / Xendit (VA, QRIS, Automated Disbursement API) + Backup Manual ATM Slip  
- **Messaging:** WhatsApp Business Gateway API & Transactional Email SMTP  
- **Offline Engine:** Service Worker (Workbox / Cache API) + Web Speech Recognition  

---

## 1. RINGKASAN EKSEKUTIF & TUJUAN PRODUK

### 1.1 Latar Belakang
Industri biro perjalanan umroh dan haji khusus memiliki karakteristik transaksi bernilai tinggi, perputaran dana jamaah yang sensitif, serta ketergantungan yang kuat pada jaringan kemitraan syiar (*Pensyiar Baitullah / PB*). Sistem konvensional yang mengandalkan spreadsheet manual atau aplikasi generik rentan terhadap kebocoran dana, selisih perhitungan komisi, pembajakan agen antar-jaringan (*poaching*), serta hilangnya koneksi saat jamaah beribadah di Tanah Suci.

### 1.2 Visi & Tujuan Produk
Membangun ekosistem teknologi digital terintegrasi yang amanah, aman, dan scalable untuk **Anidar Travel** yang memberikan:
1. **Zero-Deficit Financial Engine:** Otomasi pembagian dana Down Payment (DP) Rp 1.000.000 ke dalam 5 pos keuangan secara presisi dan matematis tanpa risiko defisit kas.
2. **Blind Tree Privacy Policy:** Melindungi stabilitas jaringan keagenan dengan membatasi visualisasi pohon jaringan hanya di tingkat Super Admin kantor pusat.
3. **Syariat-Compliant Withdrawal Gate:** Membatasi pencairan ujroh tunai hanya bagi mitra yang telah membuktikan otentisitas syiar dengan berstatus **Alumni Umroh (Badge Ka'bah Emas)**.
4. **Offline Holy Land Companion:** Memberikan bimbingan ibadah doa bersuara ustadz asli yang dapat berjalan 100% offline di depan Ka'bah melalui Progressive Web App (PWA).
5. **Hybrid Payment Flexibility:** Menjembatani jamaah modern (Virtual Account & QRIS otomatis) dan jamaah konvensional (transfer ATM fisik dengan audit AI OCR).

---

## 2. PENGGUNA & HAK AKSES (USER PERSONAS & RBAC)

Sistem menerapkan prinsip *Least Privilege* dengan pembagian peran yang ketat:

| Peran (Role) | Hak Akses Utama | Modul yang Dapat Diakses |
|:---|:---|:---|
| **Super Admin** | Manajemen puncak kantor pusat. Memiliki visibilitas penuh terhadap seluruh data, jaringan, dan perputaran uang. | Dashboard Analitik Eksekutif, Visualisasi Pohon Jaringan (Genealogy Tree), Manajemen Akun & Hak Akses, Audit Log Sistem, Approval Status "Pernah Umroh", Manajemen Master Paket. |
| **Finance Admin** | Divisi keuangan kantor pusat. Menangani verifikasi pembayaran dan audit kas. | Verifikasi Bukti Struk ATM Manual (dengan image zoom review), Rekonsiliasi Payment Gateway, Log Penarikan Ujroh (Disbursement), Laporan Arus Kas 5 Pos Keuangan. |
| **Logistics Admin** | Divisi operasional dan perlengkapan. Menangani starter kit dan logistik jamaah. | Pengelolaan Order Merchandise / Starter Kit (Batik, Koper, Syal, Buku Doa), Input Nomor Resi Pengiriman Ekspedisi, Pemantauan Stok Gudang. |
| **Mitra / Pensyiar (PB, KD, M, ME, GM)** | Mitra keagenan syariah yang aktif melakukan syiar pendaftaran jamaah baru. | Dashboard Kemitraan (Saldo Dompet Ujroh, Saldo Tabungan Pribadi, Total Jamaah Terdaftar), Link Referral & Kode QR Syiar, Tombol Tarik Saldo Ujroh (hanya aktif jika berstatus Alumni Umroh), Katalog Paket, AI Syiar Generator. *(DILARANG MELIHAT POHON JARINGAN).* |
| **Jamaah Mandiri** | Jamaah umroh terdaftar yang menabung atau mencicil paket ibadah. | Profil Jamaah, Riwayat Pembayaran & Pelunasan, Buku Tabungan Umroh Digital, Fitur PWA Audio Doa Manasik Offline di Ka'bah. |

---

## 3. ATURAN BISNIS & CORE COMMISSION ENGINE

Sistem komisi Anidar Travel bekerja dengan prinsip **Zero Deficit (Neraca Pas Rp 1.000.000)** yang menggabungkan **Model B (Basis Generasi)** dan **Model A (Peningkatan Jenjang Karir)**.

```
                           [DP PENDAFTARAN Rp 1.000.000]
                                         │
        ┌────────────────────────────────┴────────────────────────────────┐
        ▼                                                                 ▼
[POS OPERASIONAL & PERLENGKAPAN: Rp 500.000]                  [POS UJROH JARINGAN: Rp 500.000]
• Tabungan Umroh Jamaah : Rp 100.000 (Tetap)                  • Generasi 1 (Sponsor) : Rp 250.000
• Merchandise Starter Kit: Rp 350.000 (Dinamis)                • Generasi 2 (Upline 1): Rp 100.000
• Cadangan Reward Pool  : Rp  50.000 (Tetap)                  • Generasi 3 (Upline 2): Rp  50.000 (100k jika KD)
                                                              • Generasi 4 (Upline 3): Rp  50.000 (100k jika M/ME)
                                                              • Generasi 5 (Upline 4): Rp  50.000 (100k jika ME/GM)
```

### 3.1 Model B: Distribusi Dasar 5 Pos Finansial (Kondisi Default)
Setiap pembayaran DP Keagenan Rp 1.000.000 dibagi secara otomatis oleh sistem menjadi:
1. **Tabungan Umroh Jamaah:** Rp 100.000 (Terkunci di rekening virtual jamaah, tidak dapat ditarik tunai, memotong biaya pelunasan).
2. **Merchandise Starter Kit:** Rp 350.000 (Anggaran default pengadaan koper, kain ihram/mukena, batik, syal).
3. **Cadangan Reward Pool:** Rp 50.000 (Akumulasi untuk reward prestasi tahunan seperti tour/hadiah).
4. **Ujroh Sponsor Langsung (Generasi 1):** Rp 250.000 (Diberikan kepada mitra pemilik link referral).
5. **Royalti Upline Generasi 2:** Rp 100.000.
6. **Royalti Upline Generasi 3:** Rp 50.000.
7. **Royalti Upline Generasi 4:** Rp 50.000.
8. **Royalti Upline Generasi 5:** Rp 50.000.
*Total: Rp 100.000 + Rp 350.000 + Rp 50.000 + Rp 250.000 + Rp 100.000 + Rp 50.000 + Rp 50.000 + Rp 50.000 = **Rp 1.000.000 (Pas)**.*

### 3.2 Model A: Jenjang Karir & Kualifikasi Pangkat
- **CNPB (Calon Pensyiar Baitullah):** Telah mendaftar & membayar DP Rp 1.000.000.
- **PB (Pensyiar Baitullah):** CNPB yang datanya telah diverifikasi kantor pusat.
- **KD (Kepala Daerah):** Memiliki minimal **10 PB** aktif langsung.
- **M (Manager):** Memiliki minimal **10 KD** di bawah jaringannya.
- **ME (Manager Executive):** Memiliki minimal **6 M** di bawah jaringannya.
- **GM (General Manager):** Memiliki minimal **2 ME** di bawah jaringannya.

### 3.3 Logika Subsidi Silang Kenaikan Komisi (Model A $\rightarrow$ Model B)
Apabila upline pada posisi **Generasi 3, 4, atau 5** memiliki pangkat $\ge$ KD, hak ujroh upline tersebut **naik dari Rp 50.000 menjadi Rp 100.000**.
Kenaikan ujroh ini diambil dari alokasi pos merchandise melalui rumus:
$$\text{Anggaran Merchandise} = Rp\ 350.000 - (Rp\ 50.000 \times N_{\text{upgrade}})$$
Di mana $N_{\text{upgrade}}$ adalah jumlah upline pada G3, G4, dan G5 yang memenuhi syarat kenaikan pangkat (maksimal 3 upline).
- **Jika 0 upline naik:** Ujroh = Rp 500k | Merchandise = Rp 350k $\rightarrow$ Total: **Rp 1.000.000**
- **Jika 1 upline naik:** Ujroh = Rp 550k | Merchandise = Rp 300k $\rightarrow$ Total: **Rp 1.000.000**
- **Jika 2 upline naik:** Ujroh = Rp 600k | Merchandise = Rp 250k $\rightarrow$ Total: **Rp 1.000.000**
- **Jika 3 upline naik:** Ujroh = Rp 650k | Merchandise = Rp 200k $\rightarrow$ Total: **Rp 1.000.000**
*Sistem dijamin 100% Zero-Deficit dalam seluruh skenario.*

### 3.4 Kebijakan Privasi Pohon Jaringan (Blind Tree Policy)
- Mitra di lapangan **dilarang keras melihat bagan/pohon jaringan downline**.
- Mitra hanya dapat melihat:
  1. Total jamaah yang disponsori langsung.
  2. Total akumulasi saldo ujroh dompet.
  3. Riwayat mutasi kredit/debit pribadi.
- Visualisasi struktur pohon jaringan (Genealogy Tree) **hanya dapat diakses oleh akun Super Admin** kantor pusat.

### 3.5 Syarat Pencairan Dana (Automated Withdrawal Gate)
- Mitra yang **belum pernah umroh**: Saldo ujroh tetap terakumulasi utuh di dompet digital, namun tombol `Tarik Saldo` terkunci secara otomatis. Saldo hanya dapat dialihkan untuk memotong tagihan paket umroh milik mitra sendiri.
- Mitra yang **sudah pernah umroh**: Setelah admin memvalidasi status keberangkatan jamaah, muncul **Badge Ka'bah Emas `[✓ Alumni Umroh]`** pada dashboard, dan tombol `Tarik Saldo Instan` langsung aktif.

---

## 4. SPESIFIKASI FITUR APLIKASI (FUNCTIONAL SPECIFICATIONS)

### 4.1 Modul Pembayaran Hybrid (Dual-Channel Payment)
1. **Jalur 1: Payment Gateway Otomatis (Midtrans / Xendit)**
   - Menghasilkan Virtual Account Bank BSI, BCA, Mandiri, BRI, dan BNI dengan masa aktif 24 jam.
   - Menghasilkan Dynamic QRIS yang dapat dipindai oleh seluruh aplikasi mobile banking dan e-wallet.
   - Penanganan Webhook Callback dengan verifikasi signature HMAC-SHA512 dan idempotency token.
2. **Jalur 2: Cadangan Konfirmasi Struk ATM Manual**
   - Formulir unggah foto bukti transfer mesin ATM/mobile banking manual.
   - AI OCR Struk ATM untuk pra-pengisian nominal transfer, bank asal, dan tanggal transaksi.
   - Modul verifikasi Finance Admin dilengkapi fitur *High-Resolution Zoom Pan* untuk memeriksa keaslian cetakan struk sebelum menekan tombol `Setujui` atau `Tolak`.

### 4.2 Modul Penarikan Ujroh Otomatis (Automated Disbursement)
- Penarikan saldo ujroh terhubung langsung ke API Disbursement Payment Gateway ke lebih dari 140 bank nasional di Indonesia.
- Menggunakan mekanisme **Database Row-Level Lock** (`SELECT balance FROM agents WHERE id = ? FOR UPDATE`) untuk mengeliminasi risiko penarikan ganda (*race condition*).
- Dana masuk ke rekening mitra dalam 5–15 detik, beroperasi 24 jam penuh tanpa intervensi manual staf.

### 4.3 Modul Notifikasi Multi-Channel (Dual-Channel Engine)
- **WhatsApp Gateway:** Mengirim pesan otomatis via WhatsApp resmi untuk:
  - Kode OTP verifikasi pendaftaran & reset password.
  - Notifikasi tagihan invoice pembayaran DP & nomor Virtual Account.
  - Kwitansi digital pembayaran sukses.
  - Real-time alert saat ada komisi ujroh baru yang masuk ke saldo mitra.
  - Konfirmasi dana pencairan telah berhasil ditransfer ke rekening bank.
- **Transactional Email:** Mengirimkan surat formal tanda terima pembayaran dan berkas PDF perjanjian kemitraan.

### 4.4 Modul PWA Pendamping Ibadah Offline di Tanah Suci (Voice Manasik)
- Menggunakan teknologi Progressive Web App (PWA) yang dapat diinstal langsung di layar home HP jamaah (Android & iOS).
- Service Worker melakukan caching otomatis terhadap master file audio MP3 panduan doa manasik rekaman ustadz asli Anidar Travel.
- Mengintegrasikan **Web Speech API** untuk pengenalan suara perintah jamaah:
  - Perintah: *"Doa Thawaf putaran ketiga"* $\rightarrow$ Sistem langsung memutar audio doa putaran 3 beserta teks terjemahan bahasa Indonesia di layar.
  - Aplikasi dapat beroperasi 100% tanpa jaringan internet di area Masjidil Haram dan Masjid Nabawi.

### 4.5 Modul AI OCR Paspor (MRZ Parser)
- Memindai Machine Readable Zone (MRZ 2 baris standar ICAO Doc 9303) dari foto halaman paspor jamaah.
- Mengekstraksi otomatis nomor paspor, nama lengkap, kewarganegaraan, tanggal lahir, jenis kelamin, dan tanggal kedaluwarsa paspor dengan akurasi tinggi tanpa membebani biaya API pihak ketiga (arsitektur offline open-source).

---

## 5. ARSITEKTUR TEKNOLOGI & STRUKTUR FOLDER

### 5.1 Backend: Golang Clean Architecture
```
anidar-backend/
├── cmd/
│   └── api/
│       └── main.go                 # Entry point server Gin & dependency injection
├── internal/
│   ├── config/                     # Konfigurasi ENV, Database pool, & Gateway credentials
│   ├── middleware/                 # JWT Auth, RBAC Guard, Rate Limiter, CORS, Panic Recovery
│   ├── domain/                     # Entity structs, DTO, & Repository interfaces
│   │   ├── user.go
│   │   ├── agent.go
│   │   ├── transaction.go
│   │   ├── commission.go
│   │   └── withdrawal.go
│   ├── repository/postgres/        # Implementasi database queries (GORM / pgx)
│   │   ├── user_repository.go
│   │   ├── agent_repository.go
│   │   ├── commission_repository.go
│   │   └── transaction_repository.go
│   ├── service/                    # Business logic implementation
│   │   ├── auth_service.go
│   │   ├── commission_service.go   # Engine pembagian Model B & Model A
│   │   ├── payment_service.go      # Handler Payment Gateway & Webhook
│   │   ├── withdrawal_service.go   # Handler Disbursement dengan Row Lock
│   │   └── notification_service.go # Pengirim WhatsApp & Email
│   ├── delivery/http/              # HTTP Handlers (Controllers)
│   │   ├── auth_handler.go
│   │   ├── payment_handler.go
│   │   ├── agent_handler.go
│   │   └── admin_handler.go
│   └── integration/
│       ├── payment_gateway/        # Midtrans / Xendit API client
│       ├── whatsapp/               # Fonnte / Wablas API client
│       └── ai_engine/              # MRZ Parser & Receipt Scanner
├── pkg/
│   ├── utils/                      # Helper hashing bcrypt, UUID, token JWT
│   └── response/                   # Standar format JSON response
├── db/
│   └── migrations/                 # DDL SQL Schema Migration files
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

### 5.2 Frontend: React 19 + Tailwind CSS + PWA
```
anidar-frontend/
├── public/
│   ├── audio/doa/                  # Koleksi file MP3 audio doa manasik (Cached PWA)
│   │   ├── thawaf_1.mp3
│   │   ├── thawaf_2.mp3
│   │   ├── sai_1.mp3
│   │   └── talbiyah.mp3
│   ├── manifest.json               # Konfigurasi PWA (Icon, Name, Theme, Orientation)
│   └── sw.js                       # Service Worker (Workbox / Cache API untuk Offline)
├── src/
│   ├── assets/                     # Logo Anidar, Icon Ka'bah Emas, Ilustrasi
│   ├── components/                 # Reusable UI components
│   │   ├── Navbar.jsx
│   │   ├── Sidebar.jsx
│   │   ├── GoldKaabahBadge.jsx     # Badge status pernah umroh
│   │   ├── ImageZoomModal.jsx      # Viewer verifikasi struk ATM resolusi tinggi
│   │   └── StatCard.jsx
│   ├── features/
│   │   ├── auth/                   # Form Login, Registrasi Referral, Lupa Password
│   │   ├── dashboard/              # Mitra Dashboard (Saldo, Syiar, Referral QR)
│   │   ├── admin/                  # Super Admin Dashboard & Genealogy Tree Viewer
│   │   ├── payment/                # Halaman Pembayaran (VA, QRIS, & Upload Struk ATM)
│   │   ├── withdrawal/             # Modal Tarik Saldo Ujroh (Auto Locked/Unlocked)
│   │   ├── manasik/                # Antarmuka Audio Player Doa & Voice Recognition
│   │   └── store/                  # Mini E-Commerce Merchandise
│   ├── hooks/                      # Custom hooks (useVoiceRecognizer, usePWAInstall)
│   ├── store/                      # Zustand global state (authStore, walletStore)
│   ├── services/                   # Axios API client dengan JWT interceptor
│   ├── App.jsx
│   └── main.jsx
├── tailwind.config.js
└── vite.config.js
```

---

## 6. SKEMA BASIS DATA POSTGRESQL 16+ (DDL DEFINITION DENGAN UUID)

> [!IMPORTANT]
> **Standar Arsitektur Identitas (UUID):**  
> Seluruh Primary Key (`id`) dan Foreign Key (`*_id`) di seluruh tabel sistem wajib menggunakan tipe data native **`UUID`** dengan nilai default **`gen_random_uuid()`** (PostgreSQL 16+ native). Penggunaan auto-increment integer / BIGINT identity **dilarang keras** untuk entitas bisnis guna mencegah:
> 1. **ID Enumeration & Scraping Attacks:** Mencegah pihak luar menebak URL atau memanggil endpoint API berurutan (misal: `/api/v1/agents/1`, `/agents/2`).
> 2. **Kebocoran Metrik Bisnis:** Mencegah kompetitor atau mitra luar memperkirakan total volume jamaah terdaftar atau total transaksi harian Anidar Travel.
> 3. **Skalabilitas & Desentralisasi:** UUID dapat digenerate secara aman di sisi aplikasi Golang (`google/uuid`) maupun langsung di database tanpa risiko tabrakan (*collision*) pada sistem terdistribusi.

```sql
-- ====================================================================
-- SKEMA BASIS DATA ANIDAR TRAVEL SMART ECOSYSTEM (POSTGRESQL 16+)
-- STANDAR: UNIVERSALLY UNIQUE IDENTIFIER (UUID) PADA SELURUH ENTITAS
-- ====================================================================

-- Pastikan ekstensi pgcrypto aktif (default di PostgreSQL 16+)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 1. TABEL PENGGUNA & AUTENTIKASI (USERS)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    phone VARCHAR(30) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(30) DEFAULT 'jamaah', -- 'super_admin', 'finance', 'logistics', 'agent', 'jamaah'
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 2. TABEL PROFIL MITRA / AGEN (AGENTS)
CREATE TABLE agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    upline_id UUID REFERENCES agents(id),
    referral_code VARCHAR(30) UNIQUE NOT NULL,
    rank_code VARCHAR(10) DEFAULT 'CNPB', -- 'CNPB', 'PB', 'KD', 'M', 'ME', 'GM'
    has_completed_umrah BOOLEAN DEFAULT FALSE,
    umrah_verified_at TIMESTAMPTZ,
    umrah_verified_by UUID REFERENCES users(id),
    wallet_balance NUMERIC(15,2) DEFAULT 0.00 CHECK (wallet_balance >= 0),
    nik VARCHAR(20) UNIQUE NOT NULL,
    bank_name VARCHAR(50) NOT NULL,
    bank_account_number VARCHAR(50) NOT NULL,
    bank_account_holder VARCHAR(150) NOT NULL,
    id_card_image VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active', -- 'active', 'suspended'
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_agents_upline ON agents(upline_id);
CREATE INDEX idx_agents_referral ON agents(referral_code);

-- 3. TABEL MASTER PAKET UMROH & KEAGENAN (PACKAGES)
CREATE TABLE packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(150) NOT NULL,
    category VARCHAR(50) NOT NULL, -- 'KEAGENAN', 'PROMO', 'REGULER', 'VIP'
    price NUMERIC(15,2) NOT NULL,
    initial_savings NUMERIC(15,2) DEFAULT 100000.00,
    base_merchandise NUMERIC(15,2) DEFAULT 350000.00,
    reward_pool NUMERIC(15,2) DEFAULT 50000.00,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 4. TABEL TRANSAKSI PEMBAYARAN (TRANSACTIONS)
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_no VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID REFERENCES users(id),
    agent_id UUID REFERENCES agents(id),
    package_id UUID REFERENCES packages(id),
    amount NUMERIC(15,2) NOT NULL,
    payment_method VARCHAR(50) NOT NULL, -- 'gateway_va', 'gateway_qris', 'manual_atm'
    payment_channel VARCHAR(50),         -- 'BSI_VA', 'BCA_VA', 'QRIS', 'MANUAL_BSI'
    payment_status VARCHAR(30) DEFAULT 'pending', -- 'pending', 'paid', 'expired', 'rejected'
    gateway_reference VARCHAR(100),
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_transactions_invoice ON transactions(invoice_no);
CREATE INDEX idx_transactions_status ON transactions(payment_status);

-- 5. TABEL KONFIRMASI PEMBAYARAN STRUK ATM MANUAL
CREATE TABLE manual_payment_confirmations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
    sender_bank_name VARCHAR(50) NOT NULL,
    sender_account_name VARCHAR(150) NOT NULL,
    transfer_amount NUMERIC(15,2) NOT NULL,
    transfer_time TIMESTAMPTZ NOT NULL,
    receipt_image_url VARCHAR(255) NOT NULL,
    ocr_extracted_data JSONB,
    admin_notes TEXT,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'approved', 'rejected'
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 6. TABEL DISTRIBUSI KOMISI UJROH (COMMISSIONS)
CREATE TABLE commissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID REFERENCES transactions(id),
    beneficiary_agent_id UUID REFERENCES agents(id),
    generation_level INT NOT NULL, -- 1 s/d 5
    commission_type VARCHAR(30) NOT NULL, -- 'direct_sponsor', 'generation_override'
    amount NUMERIC(15,2) NOT NULL,
    is_rank_upgraded BOOLEAN DEFAULT FALSE,
    status VARCHAR(20) DEFAULT 'credited',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_commissions_agent ON commissions(beneficiary_agent_id);

-- 7. TABEL PENARIKAN SALDO UJROH (WITHDRAWALS)
CREATE TABLE withdrawals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    withdrawal_no VARCHAR(50) UNIQUE NOT NULL,
    agent_id UUID REFERENCES agents(id),
    amount NUMERIC(15,2) NOT NULL,
    disbursement_fee NUMERIC(15,2) DEFAULT 0.00,
    net_amount NUMERIC(15,2) NOT NULL,
    bank_code VARCHAR(30) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    account_name VARCHAR(150) NOT NULL,
    gateway_reference VARCHAR(100),
    status VARCHAR(30) DEFAULT 'processing', -- 'processing', 'success', 'failed'
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 8. TABEL TABUNGAN UMROH JAMAAH (SAVINGS_ACCOUNTS)
CREATE TABLE savings_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE REFERENCES users(id),
    account_number VARCHAR(50) UNIQUE NOT NULL,
    balance NUMERIC(15,2) DEFAULT 100000.00 CHECK (balance >= 0),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 9. TABEL ORDER MERCHANDISE / STARTER KIT
CREATE TABLE merchandise_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID REFERENCES transactions(id),
    user_id UUID REFERENCES users(id),
    budget_allocated NUMERIC(15,2) NOT NULL, -- Rp 200.000 s/d Rp 350.000 dinamis
    package_items TEXT NOT NULL,
    shipping_status VARCHAR(30) DEFAULT 'processing', -- 'processing', 'shipped', 'delivered'
    courier_name VARCHAR(50),
    tracking_number VARCHAR(100),
    shipped_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 10. TABEL CADANGAN REWARD POOL
CREATE TABLE reward_pool_ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID REFERENCES transactions(id),
    amount NUMERIC(15,2) DEFAULT 50000.00,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 11. TABEL LOG NOTIFIKASI
CREATE TABLE notification_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient VARCHAR(150) NOT NULL,
    channel VARCHAR(20) NOT NULL, -- 'whatsapp', 'email'
    event_type VARCHAR(50) NOT NULL,
    payload JSONB,
    status VARCHAR(20) DEFAULT 'sent',
    sent_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
```

---

## 7. SPESIFIKASI KONTRAK RESTFUL API (API SPECIFICATION)

Semua endpoint API menggunakan format standar JSON:
```json
{
  "success": true,
  "message": "Deskripsi respon",
  "data": {}
}
```

### 7.1 Autentikasi & Kemitraan
- `POST /api/v1/auth/register`
  - **Body:** `{ "name", "email", "phone", "password", "referral_code", "nik", "bank_name", "bank_account_number", "bank_account_holder" }`
  - **Logic:** Validasi keunikan NIK, email, nomor HP. Jika `referral_code` valid, simpan `upline_id`. Buat record user dan agent baru status `CNPB`.
- `POST /api/v1/auth/login`
  - **Body:** `{ "identifier", "password" }`
  - **Response:** Token JWT (Expiry 24 jam) dengan payload `{ user_id, agent_id, role, has_completed_umrah }`.

### 7.2 Transaksi & Pembayaran DP Keagenan
- `POST /api/v1/transactions/dp`
  - **Headers:** `Authorization: Bearer <token>`
  - **Body:** `{ "package_code": "DP-UMROH-1JT", "payment_method": "gateway_va", "payment_channel": "BSI_VA" }`
  - **Response:** `{ "invoice_no", "amount": 1000000, "va_number", "expiry_time" }`
- `POST /api/v1/transactions/manual-receipt`
  - **Headers:** `Authorization: Bearer <token>`
  - **Body:** `Multipart Form Data` (foto struk ATM JPG/PNG, bank pengirim, nama rekening, tanggal jam transfer).
- `POST /api/v1/webhooks/payment`
  - **Headers:** `X-Callback-Signature: <hmac_sha512>`
  - **Logic:** Validasi signature key. Jalankan transaksi database ACID:
    1. Update status transaksi menjadi `paid`.
    2. Alokasikan Tabungan Umroh Rp 100.000 ke tabel `savings_accounts`.
    3. Simpan Rp 50.000 ke `reward_pool_ledger`.
    4. Telusuri rantai 5 upline agen. Hitung kualifikasi rank (Model A) untuk menentukan ujroh G1–G5.
    5. Hitung sisa alokasi pos merchandise ($Rp\ 350.000 - \text{selisih upgrade}$) dan buat order merchandise.
    6. Kreditkan saldo ujroh ke masing-masing dompet upline yang berhak.
    7. Kirim pesan WhatsApp otomatis ke jamaah & seluruh sponsor yang menerima ujroh.

### 7.3 Penarikan Dana Ujroh (Disbursement)
- `POST /api/v1/withdrawals/request`
  - **Headers:** `Authorization: Bearer <token>`
  - **Body:** `{ "amount": 500000 }`
  - **Pre-Condition Checks:**
    1. Cek `has_completed_umrah == true`. Jika false, reject HTTP 403 Forbidden: *"Pencairan ujroh uang tunai hanya dapat dilakukan oleh mitra yang telah berstatus Alumni Umroh"*.
    2. Jalankan `SELECT wallet_balance FROM agents WHERE id = ? FOR UPDATE`.
    3. Validasi `wallet_balance >= amount`.
    4. Potong saldo dompet agen dan buat record withdrawal status `processing`.
    5. Panggil API Disbursement Payment Gateway secara asynchronous.

### 7.4 Khusus Super Admin: Genealogy Tree (Blind Tree Access)
- `GET /api/v1/admin/genealogy/tree?agent_id=a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11`
  - **Headers:** `Authorization: Bearer <token>` (Wajib Role `super_admin`)
  - **Parameter:** `agent_id` (Tipe `UUID`)
  - **Query:** Menggunakan **PostgreSQL Recursive CTE** untuk mengambil hierarki pohon jaringan tanpa limit level berdasarkan UUID parent-child.
  - **Response:** Struktur hierarki node JSON untuk dirender ke dalam visualisasi diagram pohon di antarmuka Super Admin.

---

## 8. NON-FUNCTIONAL REQUIREMENTS & STANDAR REKAYASA (ENGINEERING GOVERNANCE)

### 8.1 Standar Rekayasa: Wajib Menggunakan Spesialisasi Subagent & Domain Skills
Seluruh proses perancangan, implementasi kode, pengujian, dan deployment sistem Anidar Travel **diwajibkan secara mutlak untuk selalu memanfaatkan arsitektur Subagent Otonom dan Pedoman Keahlian (Expert Skills)**:
1. **Subagent Specialization:** Setiap domain pekerjaan didelegasikan ke subagent dengan peran spesifik (*Database Architect, Golang Backend Engineer, React PWA Specialist, Security Auditor*) guna menjaga isolasi konteks dan presisi teknis.
2. **Kepatuhan Terhadap Domain Skills:**
   - **`postgresql-expert`:** Penggunaan B-Tree untuk pencarian cepat, GIN untuk JSONB, Partial Index untuk status transaksi, isolasi transaksi ACID, dan Row-Level Lock (`FOR UPDATE`).
   - **`golang-expert`:** Clean Architecture (`cmd/`, `internal/`, `pkg/`), Gin framework, GORM/pgx, safe goroutine synchronization, dan error wrapping.
   - **`rbac-security`:** Penegakan otorisasi role berbasis token JWT dan guard middleware ketat.
   - **`react-expert`:** Mobile-first responsive, Zustand global store, Tailwind CSS, dan Workbox Service Worker caching.

### 8.2 Integritas Finansial & Keamanan Sistem  
   Seluruh operasi penulisan saldo dan pembagian ujroh 5 pos wajib berada di dalam satu transaksi database (`BEGIN TRANSACTION ... COMMIT`). Apabila satu operasi gagal, seluruh transaksi di-rollback otomatis guna mencegah ketidakseimbangan neraca kas.
2. **Perlindungan Concurrency (Anti Double-Spending):**  
   Penggunaan PostgreSQL Row-Level Locking (`FOR UPDATE`) pada dompet agen memastikan tidak ada celah eksploitasi di mana satu saldo ditarik dua kali secara simultan.
3. **Idempotency Webhook:**  
   Setiap payload webhook memiliki nomor referensi transaksi unik yang diverifikasi sebelum diproses. Callback berulang dari payment gateway tidak akan pernah membagi ujroh lebih dari 1 kali.
4. **Keamanan Kredensial & Enkripsi:**  
   - Kata sandi di-hash menggunakan algoritma **Bcrypt** dengan salt work factor 12.
   - Komunikasi data wajib menggunakan protokol **TLS 1.3 / HTTPS** dengan enkripsi 256-bit.
5. **Kinerja & Latensi Rendah:**  
   - Waktu respons API rata-rata $\le$ 50 milidetik untuk operasi baca/tulis normal.
   - PWA Service Worker menyajikan audio doa secara instan dari cache lokal perangkat tanpa latensi jaringan.

---

## 9. ROADMAP IMPLEMENTASI & SPRINT DELIVERABLES

| Tahapan Sprint | Durasi | Sasaran & Deliverables Utama |
|:---|:---:|:---|
| **Sprint 1: Fondasi Arsitektur & RBAC** | 2 Minggu | Inisialisasi Clean Architecture Golang, DDL PostgreSQL 16+, JWT Authentication, Middleware RBAC, Pendaftaran Akun & Validasi NIK Unik. |
| **Sprint 2: Commission Engine (Model B & A)** | 2 Minggu | Implementasi logika matematis Zero Deficit 5 pos, sistem auto-upgrade rank (KD, M, ME, GM), dan subsidi silang pos merchandise. |
| **Sprint 3: Hybrid Payment & AI OCR** | 2 Minggu | Integrasi Payment Gateway (VA & QRIS Dinamis), Webhook Processor, Form Upload Struk ATM Manual + Image Zoom Review di Admin, AI OCR Scanner. |
| **Sprint 4: Umrah Badge & Automated Payout** | 2 Minggu | Implementasi status Alumni Umroh (Badge Ka'bah Emas), Integrasi API Disbursement Payouts 24/7 dengan Row-Level Locking. |
| **Sprint 5: React PWA & Voice Manasik Offline** | 2 Minggu | Antarmuka Mobile-First PWA, Service Worker Cache Audio Doa MP3, Web Speech Recognition suara jamaah, Toko Belanja Perlengkapan. |
| **Sprint 6: UAT, Security Audit, & Go-Live** | 2 Minggu | Stress test 10.000 concurrent requests, UAT audit neraca keuangan, deployment cluster server terpadu satu pintu, dan peluncuran resmi. |

---

## 10. LEMBAR PENGESAHAN DOKUMEN PRD

Dokumen Product Requirement Document ini telah ditinjau dan disetujui sebagai acuan baku spesifikasi teknis dan fungsional pengembangan Anidar Travel Smart Ecosystem.

| Disetujui Oleh,<br>**DIREKSI ANIDAR TRAVEL**<br><br><br><br><br>_______________________________<br>**Direktur Utama / Manajemen** | Disusun & Diajukan Oleh,<br>**TIM ARSITEK SISTEM & TEKNOLOGI**<br><br><br><br><br>_______________________________<br>**Lead Solutions Architect** |
|:---:|:---:|
