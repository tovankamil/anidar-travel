# ANALISIS GAP & SPESIFIKASI SISTEM ANIDAR TRAVEL
## Update: Sistem Pembayaran Hybrid (Payment Gateway + Upload Struk ATM Manual), Syarat Pernah Umroh, & Notifikasi Multi-Channel

**Entitas Bisnis:** ANIDAR TRAVEL  
**Status Dokumen:** Master System Specification (Revisi Lengkap 23 November 2026)  

---

## 1. Arsitektur Pembayaran Hybrid: Gateway Otomatis & Cadangan Upload Struk ATM Manual

Untuk mengakomodasi seluruh karakteristik jamaah Indonesia—khususnya jamaah lansia, jamaah daerah, atau jamaah yang lebih nyaman bertransaksi langsung di mesin ATM/teller bank—Anidar Travel menerapkan **Sistem Pembayaran Hybrid (Dua Jalur)**:

```
                                  [TAGIHAN / INVOICE DP Rp 1.000.000]
                                                   │
                  ┌────────────────────────────────┴────────────────────────────────┐
                  ▼                                                                 ▼
      [JALUR 1: OTOMATIS (UTAMA)]                                      [JALUR 2: MANUAL (CADANGAN)]
     Payment Gateway (Midtrans/Xendit)                               Transfer Rekening & Upload Struk ATM
                  │                                                                 │
  • Virtual Account (BSI, BCA, Mandiri)                             • Transfer Mesin ATM / Setoran Teller
  • QRIS Dinamis                                                    • Jamaah Foto Struk Fisik ATM
  • E-Wallet & Kartu Debit/Kredit                                   • Upload Foto Bukti Struk ke Aplikasi
                  │                                                                 │
                  ▼ (Real-Time Webhook 1 Detik)                                     ▼
        Status: LUNAS OTOMATIS                                       Status: MENUNGGU VERIFIKASI ADMIN
                  │                                                                 │
                  │                                                                 ▼
                  │                                              Admin Cek Mutasi Bank & Foto Struk
                  │                                              Klik Tombol: [ APPROVE / SETUJUI ]
                  │                                                                 │
                  └────────────────────────────────┬────────────────────────────────┘
                                                   ▼
                                     [EKSEKUSI SISTEM TERPUSAT]
                                ├─ Tabungan Umroh : Rp 100.000 (Otomatis Masuk)
                                ├─ Merchandise    : Rp 350.000 (Tiket Logistik)
                                ├─ Reward Pool    : Rp  50.000 (Cadangan Reward)
                                ├─ Ujroh Sponsor  : Rp 250.000 (Kredit ke Dompet)
                                ├─ Ujroh Upline   : Rp 100k / 50k (Model B + A)
                                └─ Notifikasi WA & Email Terkirim Instan!
```

---

### 1.1 Spesifikasi Fitur Jalur 2: Upload Struk ATM Manual

#### A. Tampilan & Formulir di Sisi Jamaah / Mitra:
Ketika memilih opsi pembayaran *"Transfer Bank Manual / ATM"*, sistem menampilkan:
1. **Daftar Rekening Resmi Travel:**
   - Bank Syariah Indonesia (BSI): `123-456-7890` a.n. **PT Anidar Travel Indonesia**
   - Bank Central Asia (BCA): `098-765-4321` a.n. **PT Anidar Travel Indonesia**
   - Bank Mandiri: `111-222-3334` a.n. **PT Anidar Travel Indonesia**
2. **Formulir Konfirmasi Pembayaran Manual:**
   - `Bank Tujuan`: Dropdown pilihan rekening travel.
   - `Bank Pengirim`: Nama bank yang digunakan jamaah (misal: Bank Sumut, Nagari, BNI, BCA, dll.).
   - `Nama Pemilik Rekening / Pengirim`: Sesuai yang tertera di struk transfer ATM.
   - `Tanggal & Jam Transfer`: Waktu transaksi pada struk.
   - `Nominal Transfer`: Default Rp 1.000.000 (atau sesuai sisa tagihan).
   - **`Upload Foto Struk ATM`**: Upload file gambar struk (Format: JPG, JPEG, PNG, PDF maks. 5MB) dengan fitur preview gambar.
   - **Tombol `Kirim Bukti Pembayaran`**.
3. **Status Transaksi Pasca Upload:**
   - Status invoice menjadi: **`Menunggu Verifikasi Admin`** (Badge Kuning).
   - Muncul pesan ramah: *"Terima kasih! Bukti transfer struk ATM Anda telah kami terima dan sedang diverifikasi oleh tim keuangan Anidar Travel (maksimal 1x24 jam)."*

---

#### B. Panel Verifikasi Pembayaran Manual di Sisi Super Admin (Back-Office):
Menu khusus di Dashboard Admin: **`Keuangan -> Verifikasi Pembayaran Manual`**.
- Menampilkan antrean transaksi yang memerlukan verifikasi manual.
- **Fitur Pratinjau Bukti (Image Zoom Viewer):** Admin dapat memperbesar foto struk ATM untuk memeriksa nomor referensi, tanggal, nominal, dan stempel ATM.
- **Dua Tombol Eksekusi:**
  1. **Tombol `[ Setujui Pembayaran ]` (Warna Hijau):**
     - Mengubah status transaksi menjadi `PAID / LUNAS`.
     - **Memicu Eksekusi Otomatis:** Detik itu juga membagi hak tabungan Rp 100.000, merchandise Rp 350.000, reward Rp 50.000, serta kredit ujroh sponsor Rp 250.000 dan royalti upline ke dompet mitra.
     - Mengirimkan kwitansi resmi via WhatsApp & Email ke jamaah dan notifikasi ujroh ke sponsor.
  2. **Tombol `[ Tolak Bukti Bayar ]` (Warna Merah):**
     - Menginput alasan penolakan (misal: *"Nominal tidak sesuai"*, *"Struk buram/tidak terbaca"*, atau *"Mutasi bank belum masuk"*).
     - Status transaksi kembali menjadi `Pending`.
     - Otomatis mengirim pesan WhatsApp & Email ke jamaah agar mengunggah ulang bukti transfer yang valid.

---

## 2. Syarat Pencairan Komisi: Wajib Pernah Umroh

Untuk menjamin kepatuhan syariah dan keaslian syiar:
- **Ketentuan:** Mitra hanya berhak mencairkan saldo uang tunai (*Automated Withdrawal*) jika **sudah pernah menunaikan umroh** bersama Anidar Travel.
- **Di Dashboard Mitra:**
  - **Sebelum Umroh:** Muncul label abu-abu `[🔒 Belum Pernah Umroh]`. Tombol penarikan tunai terkunci. Saldo komisi tetap tercatat aman dan bisa difungsikan sebagai **pemotong biaya pelunasan paket umroh milik mitra sendiri**.
  - **Setelah Umroh:** Admin memverifikasi keberangkatan, status akun berubah menjadi `[✓ Alumni Umroh - Terverifikasi]` dengan **Icon Ka'bah Emas**. Tombol **`Tarik Ujroh`** langsung terbuka penuh dan dapat dicairkan instan via gateway.

---

## 3. Sistem Notifikasi Multi-Channel (Email & WhatsApp Gateway)

Seluruh alur komunikasi diintegrasikan dengan **WhatsApp API Gateway** dan **Transactional Email**:

| Peristiwa (Trigger) | WhatsApp | Email | Isi & Fungsi Notifikasi |
|:---|:---:|:---:|:---|
| **Pendaftaran Akun Baru** | ✅ | ✅ | Ucapan selamat datang, username, link verifikasi OTP, & link referral mitra. |
| **Lupa Password** | ✅ | ✅ | Kode OTP rahasia dan link aman pembaruan password (berlaku 15 menit). |
| **Instruksi Bayar (VA / Manual)** | ✅ | ✅ | Nomor invoice, rincian biaya, nomor VA / rekening bank, QRIS, & panduan upload struk. |
| **Upload Struk ATM Berhasil** | ✅ | ✅ | Konfirmasi bahwa foto struk sudah masuk ke antrean verifikasi tim admin. |
| **Pembayaran Disetujui (Lunas)** | ✅ | ✅ | Kwitansi PDF resmi, konfirmasi lunas, nomor porsi tabungan umroh Rp 100.000. |
| **Ujroh Masuk** | ✅ | - | Notifikasi instan ke HP upline: *"Alhamdulillah, komisi Rp 250.000 masuk dari [Nama Jamaah]!"* |
| **Pencairan Saldo (Withdrawal)** | ✅ | ✅ | Notifikasi transfer sukses beserta bukti transfer otomatis bank dari payment gateway. |
| **Kenaikan Pangkat Karir** | ✅ | ✅ | Ucapan selamat atas promosi peringkat (misal: promosi menjadi Kepala Daerah / KD). |

---

## 4. Matriks Komparasi Akhir: Grasindo Travel vs Anidar Travel

| Fitur & Kemampuan | Grasindo Travel (Eksisting) | Anidar Travel (Sistem Baru) |
|:---|:---|:---|
| **Metode Pembayaran** | Manual transfer & verifikasi lambat. | **Hybrid:** Gateway Otomatis (VA/QRIS) **PLUS** Cadangan Upload Struk ATM Manual. |
| **Hak Akses Jaringan** | Terbuka di dashboard member (rawan pembajakan). | **100% Hanya di Admin (Blind Tree).** Mitra tidak melihat struktur jaringan. |
| **Syarat Pencairan Ujroh** | Bebas tanpa syarat umroh. | **Wajib Pernah Umroh (Icon Ka'bah Emas & Label Khusus di Dashboard).** |
| **Saluran Notifikasi** | Hanya email standar tanpa WhatsApp. | **Dual-Channel: WhatsApp Gateway & Email (Termasuk OTP & Bukti Bayar).** |
| **Pencairan Dana (Withdrawal)** | Manual transfer satu per satu oleh admin. | **Automated Disbursement Gateway (Cair instan dalam hitungan detik 24/7).** |
| **Fraud Control** | Tidak ada proteksi anti-fraud. | **Fraud Control Engine (1 NIK 1 Akun, Validasi OTP WA, & Anti-Akun Bodong).** |
| **Layanan Pelanggan (CS)** | Link WhatsApp biasa di jam kerja. | **AI Chatbot Pintar 24/7 (Panduan Manasik, Doa Safar, & Jadwal Paket).** |
| **Toko Perlengkapan** | Tidak ada fitur belanja. | **Toko Belanja Perlengkapan Ibadah Langsung Bayar via Gateway.** |

---

## 5. Skema Tabel Database Tambahan untuk Bukti Manual

### Tabel `manual_payment_confirmations`
- `id` (BIGINT PK)
- `transaction_id` (BIGINT FK -> `transactions.id`)
- `user_id` (BIGINT FK -> `users.id`)
- `bank_destination_id` (BIGINT FK -> `travel_bank_accounts.id`)
- `sender_bank_name` (VARCHAR 50) -- misal 'Bank BCA'
- `sender_account_name` (VARCHAR 100) -- nama di struk
- `transfer_date` (DATETIME)
- `amount` (DECIMAL 15,2)
- `receipt_image_path` (VARCHAR 255) -- path foto struk ATM
- `admin_notes` (TEXT, Nullable) -- catatan jika ditolak
- `verified_by_admin_id` (BIGINT FK -> `users.id`, Nullable)
- `verified_at` (TIMESTAMP, Nullable)
- `status` (ENUM: `'pending'`, `'approved'`, `'rejected'`)
- `created_at`, `updated_at` (TIMESTAMP)

Dokumen ini menjadi standar acuan resmi pengembangan aplikasi Anidar Travel.
