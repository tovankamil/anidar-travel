# DAFTAR AKUN, KREDENSIAL, & HAK AKSES SISTEM
## ANIDAR TRAVEL SMART ECOSYSTEM
**Dokumentasi Resmi Kredensial Awal (Seed Data) Lingkungan Development & Staging**

**Nomor Dokumen:** CRED-001/ANIDAR-SEC/XI/2026  
**Tanggal:** 24 November 2026  
**Status:** Rahasia Internal / Engineering & Management Access  
**Default Password Seluruh Akun Awal:** `Bismillah2026!`  
**Metode Enkripsi:** Bcrypt / Argon2id (Hash: `$2a$10$iI8j99D.n8J6eBq7UaQO/.mR9WcO8yG/q52tK0fA7oYQhM67P10Uq`)  

---

## 1. TABEL DAFTAR AKUN BAWAAN (DEFAULT SEEDED ACCOUNTS)

| Peran (Role) | Nama Akun | Email / Username Login | No. WhatsApp | Password Default | Status Alumni Umroh | Hak Akses Utama |
|:---|:---|:---|:---|:---:|:---:|:---|
| **Super Admin** | Super Administrator Anidar | `superadmin@anidartravel.com` | `081100000001` | `Bismillah2026!` | N/A (Admin) | Akses mutlak seluruh sistem, **Pohon Jaringan Lengkap (Genealogy Tree)**, Manajemen Master Paket, Approval Alumni Umroh, Audit Finansial. |
| **Finance Admin** | Finance Administrator | `finance@anidartravel.com` | `081100000002` | `Bismillah2026!` | N/A (Admin) | Verifikasi & Approval Bukti Transfer Struk ATM Manual (dengan image zoom review), Rekonsiliasi Payment Gateway, Audit Payouts. |
| **Logistics Admin** | Logistics Administrator | `logistics@anidartravel.com` | `081100000003` | `Bismillah2026!` | N/A (Admin) | Pengelolaan Order Starter Kit (Koper, Batik, Syal, Buku Doa), Input Nomor Resi Ekspedisi, Pemantauan Stok Gudang. |
| **Root Agent (Pusat)** | Anidar Travel Pusat | `pusat@anidartravel.com` | `081100000009` | `Bismillah2026!` | **[✓] Alumni Umroh** (Badge Ka'bah Emas) | Pangkat: **GM (General Manager)**, Kode Referral: **`ANIDAR-PUSAT`**, Rekening: BSI `7001234567`. Upline tertinggi seluruh jaringan pensyiar. |

---

## 2. DETAIL PROFIL AKUN & UUID DATABASE

### 2.1 Akun Super Admin
- **UUID User:** `a0000000-0000-0000-0000-000000000001`
- **Role:** `super_admin`
- **Tujuan Penggunaan:** Digunakan oleh Direksi dan Manajemen Puncak kantor pusat untuk memantau performa bisnis, visualisasi pohon jaringan mitra (*Blind Tree*), dan persetujuan kebijakan strategis.

### 2.2 Akun Finance Admin
- **UUID User:** `a0000000-0000-0000-0000-000000000002`
- **Role:** `finance`
- **Tujuan Penggunaan:** Digunakan oleh staf keuangan harian untuk menyetujui/menolak bukti transfer manual mesin ATM dan memantau saldo gateway.

### 2.3 Akun Logistics Admin
- **UUID User:** `a0000000-0000-0000-0000-000000000003`
- **Role:** `logistics`
- **Tujuan Penggunaan:** Digunakan oleh staf operasional gudang untuk memproses paket perlengkapan jamaah baru (alokasi merchandise Rp 200k – Rp 350k).

### 2.4 Akun Root Agent (Anidar Travel Pusat)
- **UUID User:** `b0000000-0000-0000-0000-000000000001`
- **UUID Agent Profile:** `c0000000-0000-0000-0000-000000000001`
- **Role:** `agent`
- **Kode Referral:** `ANIDAR-PUSAT`
- **Pangkat:** `GM` (General Manager)
- **Status Umroh:** `TRUE` (Telah Terverifikasi sebagai Alumni Umroh dengan Badge Ka'bah Emas).
- **Tujuan Penggunaan:** Bertindak sebagai akar (*root upline*) bagi seluruh pendaftaran pensyiar mandiri yang mendaftar langsung tanpa sponsor perorangan di website resmi Anidar Travel.

---

## 3. PROSEDUR KEAMANAN PENGGUNAAN KREDENSIAL

> [!CAUTION]
> **Prosedur Wajib Saat Go-Live (Production):**
> 1. Password default `Bismillah2026!` **wajib segera diganti** pada saat pertama kali login ke sistem live.
> 2. Password baru minimal harus terdiri atas **12 karakter** (kombinasi huruf besar, huruf kecil, angka, dan simbol khusus).
> 3. Jangan pernah membagikan email atau password admin ke grup WhatsApp umum atau media sosial.
