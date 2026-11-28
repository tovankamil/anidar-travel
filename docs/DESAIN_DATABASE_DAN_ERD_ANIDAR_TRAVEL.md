# DESAIN ARSITEKTUR DATABASE & ENTITY-RELATIONSHIP DIAGRAM (ERD)
## ANIDAR TRAVEL SMART ECOSYSTEM (POSTGRESQL 16+)
**Standar Arsitektur: 100% Universally Unique Identifier (UUID) & Zero-Deficit Double Entry Ledger**

**Nomor Dokumen:** ERD-001/ANIDAR-DB/XI/2026  
**Tanggal:** 24 November 2026  
**Database Engine:** PostgreSQL 16+  
**Format Kunci Utama (PK):** `UUID PRIMARY KEY DEFAULT gen_random_uuid()`  

---

## 1. DIAGRAM RELASI ENTITAS (MERMAID ER-DIAGRAM)

```mermaid
erDiagram
    USERS ||--o| AGENTS : "has profile (1:1)"
    USERS ||--o{ TRANSACTIONS : "creates (1:N)"
    USERS ||--o| SAVINGS_ACCOUNTS : "owns (1:1)"
    USERS ||--o{ MANUAL_PAYMENT_CONFIRMATIONS : "verifies (1:N)"
    USERS ||--o{ MERCHANDISE_ORDERS : "receives (1:N)"

    AGENTS ||--o{ AGENTS : "upline_to_downlines (1:N)"
    AGENTS ||--o{ TRANSACTIONS : "sponsors (1:N)"
    AGENTS ||--o{ COMMISSIONS : "earns_ujroh (1:N)"
    AGENTS ||--o{ WITHDRAWALS : "requests_payout (1:N)"

    PACKAGES ||--o{ TRANSACTIONS : "ordered_in (1:N)"

    TRANSACTIONS ||--o| MANUAL_PAYMENT_CONFIRMATIONS : "has_receipt_proof (1:1)"
    TRANSACTIONS ||--o{ COMMISSIONS : "splits_into (1:N)"
    TRANSACTIONS ||--o| MERCHANDISE_ORDERS : "allocates_kit (1:1)"
    TRANSACTIONS ||--o| REWARD_POOL_LEDGER : "funds_reward (1:1)"

    USERS {
        uuid id PK "gen_random_uuid()"
        varchar name "Nama Lengkap"
        varchar email UK "Email Login"
        varchar phone UK "No WhatsApp"
        varchar password_hash "Argon2id / Bcrypt"
        varchar role "super_admin/finance/logistics/agent/jamaah"
        boolean is_active "Status Akun Aktif"
        timestamptz created_at
        timestamptz updated_at
    }

    AGENTS {
        uuid id PK "gen_random_uuid()"
        uuid user_id FK "Users(id) ON DELETE CASCADE"
        uuid upline_id FK "Agents(id) Self-Ref Tree"
        varchar referral_code UK "Kode Unik Syiar"
        varchar rank_code "CNPB/PB/KD/M/ME/GM"
        boolean has_completed_umrah "Syarat Pencairan Ujroh"
        timestamptz umrah_verified_at "Waktu Validasi Alumni"
        uuid umrah_verified_by FK "Users(id) Super Admin"
        numeric wallet_balance "Saldo Ujroh (CHECK >= 0)"
        varchar nik UK "Nomor KTP (1 NIK 1 Akun)"
        varchar bank_name "Bank Tujuan Pencairan"
        varchar bank_account_number "Nomor Rekening"
        varchar bank_account_holder "Nama Pemilik Rekening"
        varchar id_card_image "URL Foto KTP di Cloud S3"
        varchar status "active / suspended"
        timestamptz created_at
    }

    PACKAGES {
        uuid id PK "gen_random_uuid()"
        varchar code UK "DP-UMROH-1JT / REGULER"
        varchar name "Nama Paket Umroh/Keagenan"
        varchar category "KEAGENAN / REGULER / VIP"
        numeric price "Harga (misal 1.000.000)"
        numeric initial_savings "Tabungan Awal (100.000)"
        numeric base_merchandise "Plafon Merchandise (350.000)"
        numeric reward_pool "Alokasi Reward (50.000)"
        boolean is_active "Status Aktif"
        timestamptz created_at
    }

    TRANSACTIONS {
        uuid id PK "gen_random_uuid()"
        varchar invoice_no UK "INV-202611-XXXX"
        uuid user_id FK "Users(id) Pembayar"
        uuid agent_id FK "Agents(id) Sponsor"
        uuid package_id FK "Packages(id)"
        numeric amount "Total Bayar Rp 1.000.000"
        varchar payment_method "gateway_va / gateway_qris / manual_atm"
        varchar payment_channel "BSI_VA / BCA_VA / QRIS / MANUAL_BSI"
        varchar payment_status "pending / paid / expired / rejected"
        varchar gateway_reference "ID Transaksi Midtrans/Xendit"
        timestamptz paid_at "Waktu Pelunasan"
        timestamptz created_at
    }

    MANUAL_PAYMENT_CONFIRMATIONS {
        uuid id PK "gen_random_uuid()"
        uuid transaction_id FK "Transactions(id) ON DELETE CASCADE"
        varchar sender_bank_name "Nama Bank Pengirim"
        varchar sender_account_name "Nama Pemilik Rekening"
        numeric transfer_amount "Nominal Transfer"
        timestamptz transfer_time "Waktu Transfer di Struk"
        varchar receipt_image_url "URL Foto Struk di S3"
        jsonb ocr_extracted_data "Hasil AI OCR Struk"
        text admin_notes "Catatan Verifikator"
        uuid verified_by FK "Users(id) Finance Admin"
        timestamptz verified_at
        varchar status "pending / approved / rejected"
        timestamptz created_at
    }

    COMMISSIONS {
        uuid id PK "gen_random_uuid()"
        uuid transaction_id FK "Transactions(id)"
        uuid beneficiary_agent_id FK "Agents(id) Penerima Komisi"
        integer generation_level "1=Sponsor, 2=Upline1, ..., 5=Upline4"
        varchar commission_type "direct_sponsor / generation_override"
        numeric amount "Nominal (250k / 100k / 50k)"
        boolean is_rank_upgraded "Apakah Naik Pangkat Model A"
        varchar status "credited / reversed"
        timestamptz created_at
    }

    WITHDRAWALS {
        uuid id PK "gen_random_uuid()"
        varchar withdrawal_no UK "WD-202611-XXXX"
        uuid agent_id FK "Agents(id)"
        numeric amount "Nominal Penarikan"
        numeric disbursement_fee "Biaya Admin Bank"
        numeric net_amount "Nominal Bersih yang Ditransfer"
        varchar bank_code "Kode Bank Kliring"
        varchar account_number "Nomor Rekening Tujuan"
        varchar account_name "Nama Pemilik Rekening"
        varchar gateway_reference "Ref ID Payout Gateway"
        varchar status "processing / success / failed"
        timestamptz completed_at
        timestamptz created_at
    }

    SAVINGS_ACCOUNTS {
        uuid id PK "gen_random_uuid()"
        uuid user_id FK "Users(id) Jamaah"
        varchar account_number UK "SAV-UMR-XXXX"
        numeric balance "Saldo Tabungan (CHECK >= 0)"
        varchar status "active / closed"
        timestamptz created_at
    }

    MERCHANDISE_ORDERS {
        uuid id PK "gen_random_uuid()"
        uuid transaction_id FK "Transactions(id)"
        uuid user_id FK "Users(id) Jamaah Penerima"
        numeric budget_allocated "Anggaran Dinamis (200k - 350k)"
        text package_items "Item: Koper, Batik, Kain Ihram"
        varchar shipping_status "processing / shipped / delivered"
        varchar courier_name "JNE / J&T / SiCepat"
        varchar tracking_number "Nomor Resi Ekspedisi"
        timestamptz shipped_at
        timestamptz created_at
    }

    REWARD_POOL_LEDGER {
        uuid id PK "gen_random_uuid()"
        uuid transaction_id FK "Transactions(id)"
        numeric amount "50.000 per transaksi"
        timestamptz created_at
    }

    NOTIFICATION_LOGS {
        uuid id PK "gen_random_uuid()"
        varchar recipient "No WA / Email"
        varchar channel "whatsapp / email"
        varchar event_type "otp / invoice / ujroh_in / payout_success"
        jsonb payload "Data Pesan JSON"
        varchar status "sent / failed"
        timestamptz sent_at
    }
```

---

## 2. PETA ALIRAN DATA FINANSIAL (ZERO-DEFICIT COMMISSION SPLIT)

Setiap satu record di tabel `transactions` yang berstatus `paid` (Down Payment Rp 1.000.000) secara otomatis dan instan memicu pemecahan data ke dalam 5 tabel relasional di bawah ini:

```
                                  [TRANSACTIONS: Rp 1.000.000]
                                  (id: UUID, status: 'paid')
                                               │
       ┌───────────────────────────────────────┼───────────────────────────────────────┐
       │                                       │                                       │
       ▼                                       ▼                                       ▼
[SAVINGS_ACCOUNTS]                   [REWARD_POOL_LEDGER]                    [MERCHANDISE_ORDERS]
Alokasi Rp 100.000 (Tetap)           Alokasi Rp 50.000 (Tetap)               Alokasi Dinamis:
Masuk saldo tabungan virtual         Masuk cadangan reward tahunan           Rp 200.000 s/d Rp 350.000
jamaah untuk pelunasan paket.        travel untuk mitra berprestasi.         (Dipotong jika upline G3-G5 naik KD)
                                                                                       │
                                       ┌───────────────────────────────────────────────┘
                                       ▼
                             [COMMISSIONS] (Ujroh Jaringan)
                             • G1 (Sponsor Langsung)  : Rp 250.000
                             • G2 (Upline Level 1)    : Rp 100.000
                             • G3 (Upline Level 2)    : Rp  50.000 (Naik 100k jika >= KD)
                             • G4 (Upline Level 3)    : Rp  50.000 (Naik 100k jika >= M/ME)
                             • G5 (Upline Level 4)    : Rp  50.000 (Naik 100k jika >= ME/GM)
                                       │
                                       ▼
                              [AGENTS.wallet_balance]
                              Saldo otomatis bertambah secara kredit.
                                       │
                                       ▼ (Jika has_completed_umrah == TRUE)
                              [WITHDRAWALS] (Disbursement API 24/7)
                              Tarik saldo tunai ke rekening bank mitra.
```

---

## 3. KELOMPOK ENTITAS & PERAN ARSITEKTURAL

### 3.1 Kluster Autentikasi & Kemitraan (Auth & Agency Core)
- **`users`:** Tabel sentral identitas login. Menyimpan kredensial yang di-hash dengan standar perbankan (Argon2id/Bcrypt) dan peran (*role*).
- **`agents`:** Tabel profil kemitraan. Memiliki relasi *self-referencing* (`upline_id -> agents.id`) yang membentuk pohon jaringan multi-tier tak terbatas. Dilengkapi field kepatuhan syariah `has_completed_umrah` sebagai *gatekeeper* pencairan dana.

### 3.2 Kluster Transaksi & Pembayaran Hybrid
- **`packages`:** Katalog master paket umroh dan skema kemitraan lengkap dengan plafon anggaran masing-masing pos.
- **`transactions`:** Transaksi pembayaran dengan invoice unik. Menangani dual-metode pembayaran (Gateway otomatis vs Transfer manual).
- **`manual_payment_confirmations`:** Menampung foto struk transfer ATM fisik, hasil pembacaan AI OCR, dan riwayat approval verifikator Finance.

### 3.3 Kluster Finansial 5 Pos (The Zero-Deficit Engine)
- **`commissions`:** Mencatat setiap koin ujroh yang diterbitkan untuk sponsor G1 hingga upline G5, lengkap dengan penanda kualifikasi pangkat (`is_rank_upgraded`).
- **`savings_accounts`:** Rekening tabungan umroh digital jamaah (Pos 1: Rp 100.000).
- **`merchandise_orders`:** Logistik pengadaan starter kit dengan anggaran dinamis hasil subsidi silang pangkat (Pos 2: Rp 200.000 – Rp 350.000).
- **`reward_pool_ledger`:** Cadangan reward pool tahunan (Pos 3: Rp 50.000).
- **`withdrawals`:** Modul pencairan dana ujroh otomatis ke rekening bank mitra yang dilindungi oleh mekanisme *Database Row-Level Lock*.

---

## 4. INDEKS TEROPTIMASI & EFISIENSI QUERY POSTGRESQL 16+

Untuk memastikan performa *sub-second response time* (< 50 milidetik) saat ribuan jamaah mendaftar serentak di musim haji/umroh:

1. **Self-Referencing Tree Index:**  
   `CREATE INDEX idx_agents_upline ON agents(upline_id);`  
   Mempercepat eksekusi **Recursive CTE** dalam mencari 5 level upline di atas jamaah baru hanya dalam hitungan 2–4 milidetik.
2. **Referral Code Lookup Index:**  
   `CREATE INDEX idx_agents_referral ON agents(referral_code);`  
   Memastikan validasi link pendaftaran sponsor saat form registrasi dibuka berlangsung instan.
3. **Transaction Status Filter Index (Partial Index):**  
   `CREATE INDEX idx_transactions_pending ON transactions(payment_status) WHERE payment_status = 'pending';`  
   Mengoptimalkan cron job pengecekan transaksi kedaluwarsa tanpa melakukan full table scan.
4. **Row-Level Lock Target Index:**  
   `CREATE INDEX idx_agents_wallet_lock ON agents(id, wallet_balance);`  
   Mendukung kueri `SELECT wallet_balance FROM agents WHERE id = ? FOR UPDATE` agar berjalan cepat pada level index node.
