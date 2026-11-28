# MASTER ROADMAP & TIMELINE PENGEMBANGAN SISTEM
# ANIDAR TRAVEL SMART ECOSYSTEM
## Panduan Eksekusi Teknis Step-by-Step, Dependensi Arsitektur, & Roadmap 12 Minggu (6 Sprint)

**Nomor Dokumen:** RDM-001/ANIDAR-TECH/XI/2026  
**Versi:** 1.0.0 (Production Blueprint Release)  
**Tanggal Terbit:** 24 November 2026  
**Klasifikasi:** Confidential / Executive Internal Document  
**Disusun Oleh:** Senior Technical Project Manager & Lead Solutions Architect  
**Ditujukan Kepada:** Dewan Direksi, Manajemen Operasional, & Tim Engineering Anidar Travel  

---

## 1. RINGKASAN EKSEKUTIF ARSITEKTUR & STRATEGI EKSEKUSI

Pengembangan sistem **Anidar Travel Smart Ecosystem** adalah proyek rekayasa perangkat lunak berskala enterprise yang mengintegrasikan aspek finansial multi-tier syariah yang sensitif, transaksi pembayaran massal real-time, perlindungan privasi jaringan keagenan (*Blind Tree Policy*), serta fungsionalitas pendamping ibadah jamaah secara offline di Tanah Suci.

Karakteristik utama dari platform ini adalah **"High Financial Integrity & Zero Fault Tolerance"**. Kesalahan hitung pada pembagian dana Down Payment (DP) Rp 1.000.000 ke dalam 5 pos keuangan atau kegagalan proteksi *concurrency* saat penarikan saldo ujroh (*disbursement*) dapat menimbulkan kerugian finansial langsung bagi perusahaan. Oleh karena itu, urutan pengembangan (*Execution Step-by-Step*) tidak boleh dilakukan secara acak atau sekadar mendahulukan tampilan visual (UI-first), melainkan wajib mengikuti metodologi **Domain-Driven & Data-First Engineering**.

Dokumen ini memetakan secara presisi:
1. **Rasionalisasi Logis Urutan Tahapan Pengembangan (Tahap 1 s/d Tahap 9)**: Mengapa fondasi database dan komisi wajib diselesaikan dan divalidasi sebelum modul transaksi, UI, dan integrasi AI dibangun.
2. **Roadmap Komprehensif 12 Minggu (6 Sprint Agile/Scrum)**: Rincian jadwal mingguan, alokasi modul kerja, dan deliverable terukur di setiap fase.
3. **Analisis Jalur Kritis (Critical Path Method - CPM) & Matriks Dependensi**: Identifikasi titik rawan keterlambatan dan urutan dependensi teknologi.
4. **Definition of Done (DoD) Tiap Fase**: Standar ketat pengujian kualitas sebelum sebuah modul dinyatakan lulus ke tahap berikutnya.
5. **Manajemen Risiko Teknis & Mitigasi**: Rencana kontinjensi terhadap kegagalan gateway, kebocoran data, race condition, dan beban puncak pendaftaran.

---

## 2. RASIONALISASI LOGIS TAHAPAN PENGEMBANGAN (STEP-BY-STEP EXECUTION)

Mengapa alur eksekusi harus tersusun runtut dari Tahap 1 hingga Tahap 9? Berikut adalah analisis dependensi teknis mendalam dari kacamata Lead Solutions Architect:

```
[Tahap 1: PostgreSQL 16+ DDL & Schemas]
                   │
                   ▼
[Tahap 2: Backend Golang Clean Arch, JWT & RBAC]
                   │
                   ▼
[Tahap 3: Core Commission Engine (Zero-Deficit 5-Pos)]
                   │
                   ▼
[Tahap 4: Hybrid Payment Gateway (VA/QRIS) & Slip ATM]
                   │
                   ▼
[Tahap 5: Automated Disbursement API & Ka'bah Emas Gate]
                   │
                   ▼
[Tahap 6: Dual-Channel Notification (WA & Email)]
                   │
                   ▼
[Tahap 7: Frontend React 19 PWA & Blind Tree Policy]
                   │
                   ▼
[Tahap 8: AI OCR Paspor/Struk & Offline Voice Manasik]
                   │
                   ▼
[Tahap 9: Stress Testing, Financial UAT & Production Launch]
```

### 2.1 Tahap 1: Persiapan Environment & Skema Database PostgreSQL 16+ (DDL & Migrations)
* **Mengapa Harus Dimulai dari Sini?**  
  Database adalah jangkar kebenaran (*single source of truth*) seluruh ekosistem. Sistem Anidar mengelola struktur kemitraan hierarkis pohon jaringan (*graph/tree hierarchy*), double-entry bookkeeping ledger untuk 5 pos keuangan, serta relasi transaksi.  
* **Fokus Eksekusi:**
  1. Penyiapan PostgreSQL 16+ dengan konfigurasi ACID ketat dan ekstensi `pgcrypto` serta `uuid-ossp`. **Seluruh Primary Key (`id`) dan Foreign Key (`*_id`) wajib menggunakan tipe native `UUID` (`gen_random_uuid()`)** untuk mengeliminasi celah *ID Enumeration Attacks*, merahasiakan metrik volume bisnis riil Anidar Travel dari pihak luar, serta memfasilitasi skalabilitas multi-node.
  2. Implementasi tipe data finansial menggunakan `BIGINT` atau `NUMERIC(15,2)` (satuan Rupiah penuh) untuk meniadakan risiko floating-point rounding error yang lazim terjadi pada `FLOAT`/`DOUBLE`.
  3. Pemodelan skema relasional:
     - `users`, `agents`, `roles`, `permissions` (Hierarki Akun & RBAC).
     - `packages`, `departures`, `jamaah_registrations` (Master Paket & Pendaftaran).
     - `wallets`, `wallet_mutations`, `financial_ledgers` (Ledger 5 Pos: Tabungan Jamaah, Merchandise Dinamis, Reward Pool, Ujroh G1, Royalti G2-G5).
     - `disbursements`, `bank_accounts`, `payment_transactions` (Modul Transaksi).
  4. Penyusunan indeks database teroptimasi: B-Tree index pada kolom pencarian (`agent_code`, `nik`, `phone`, `status`), Composite Index pada transaksi, dan Partial Index untuk transaksi berstatus `PENDING`.
  5. Perancangan kueri **Recursive Common Table Expressions (CTE)** untuk traversal pohon jaringan upline secara instan tanpa membebani memori backend.

### 2.2 Tahap 2: Backend Core Golang Clean Architecture, JWT Authentication, & RBAC Guard
* **Mengapa Menjadi Langkah Kedua?**  
  Setelah wadah data siap, dibutuhkan mesin komputasi berkinerja tinggi, berorientasi konkurensi aman (*thread-safe*), dan berstruktur modular. Golang dengan Clean Architecture memisahkan secara tegas antara *Domain Logic*, *Use Cases*, *Repository (Data Access)*, dan *HTTP Delivery Handler*.
* **Fokus Eksekusi:**
  1. Penyiapan kerangka kerja Clean Architecture:
     - `internal/domain` (Entities & Business Interfaces).
     - `internal/usecase` (Application Business Rules).
     - `internal/repository/postgres` (Database Implementations).
     - `internal/delivery/http` (Gin Web Framework Handlers & Middlewares).
  2. Autentikasi Modern Dual-Token:
     - Access Token JWT (Short-lived, masa aktif 15–30 menit) bermuatan klaim Role & Permissions.
     - Refresh Token (Rotating, disimpan terenkripsi di PostgreSQL dengan revocation check).
     - Password hashing menggunakan algoritma **Argon2id** (lebih tangguh dari Bcrypt standar terhadap serangan brute-force GPU).
  3. RBAC Guard Middleware:
     - Interseptor request yang memvalidasi hak akses secara granular untuk 5 persona: Super Admin, Finance Admin, Logistics Admin, Mitra/Pensyiar, dan Jamaah Mandiri.
     - Rate-limiting middleware berbasis in-memory token bucket untuk menangkis serangan DoS dan brute-force login.

### 2.3 Tahap 3: Core Commission Engine (Model B & Model A, Zero-Deficit 5-Pos, Dynamic Merchandise Deduction)
* **Mengapa Menjadi Jantung Finansial yang Wajib Divalidasi Awal?**  
  Bisnis travel berbasis kemitraan hancur apabila terjadi "over-payout" (komisi yang dibayarkan melebihi dana masuk). Logika bisnis Anidar memiliki kompleksitas unik: komisi Model A (jenjang karir) mensubsidi silang anggaran merchandise pada Model B dengan tetap menjaga total pengeluaran tepat Rp 1.000.000.
* **Fokus Eksekusi:**
  1. Kodifikasi formula pembagian dana DP Rp 1.000.000:
     - Pos 1: Tabungan Umroh Jamaah = Rp 100.000 (Fixed, terkunci di dompet tabungan).
     - Pos 2: Merchandise Starter Kit = Rp 350.000 - (Rp 50.000 × $N_{\text{upgrade}}$) (Dinamis).
     - Pos 3: Cadangan Reward Pool = Rp 50.000 (Fixed).
     - Pos 4: Ujroh Sponsor Langsung (G1) = Rp 250.000 (Fixed).
     - Pos 5: Royalti Jaringan (G2: Rp 100.000, G3–G5: masing-masing Rp 50.000 atau Rp 100.000 jika berpangkat $\ge$ KD).
  2. Traversal 5 level upline menggunakan Recursive CTE PostgreSQL dalam transaksi database tunggal (`BEGIN ... COMMIT`).
  3. Double-entry bookkeeping: setiap pertambahan saldo ujroh mitra tercatat berpasangan dengan debit pada rekening escrow DP pendaftaran.
  4. Penyusunan 100+ skenario **Automated Unit Tests** untuk membuktikan secara matematis bahwa dalam seluruh permutasi jenjang karir upline (0, 1, 2, atau 3 upline berpangkat KD/M/ME/GM), jumlah total pembagian selalu sama persis Rp 1.000.000 (Zero Deficit).

### 2.4 Tahap 4: Hybrid Payment Gateway (VA BSI/BCA/Mandiri + QRIS Dinamis) & Fallback Struk ATM Manual
* **Mengapa Dibangun Setelah Commission Engine?**  
  Payment Gateway bertindak sebagai pemicu (*trigger*) eksekusi komisi. Ketika gateway menyatakan "PAID", event trigger harus memanggil Commission Engine yang telah teruji pada Tahap 3.
* **Fokus Eksekusi:**
  1. Integrasi API Payment Gateway resmi (Midtrans / Xendit):
     - Penerbitan Virtual Account Bank Syariah Indonesia (BSI), Bank Central Asia (BCA), Bank Mandiri, BRI, dan BNI dengan masa kedaluwarsa 24 jam.
     - Penjanaan Dynamic QRIS untuk pembayaran instan via e-wallet dan mobile banking nasional.
  2. Pengamanan Jalur Webhook Callback:
     - Verifikasi Signature Token (HMAC-SHA512) dari setiap payload masuk untuk mencegah spoofing request palsu.
     - Mekanisme **Idempotency Key**: mencegah pemrosesan transaksi ganda jika payment gateway mengirimkan webhook berulang kali (*network retry*).
  3. Jalur Cadangan Transfer Manual:
     - Form upload bukti transfer ATM fisik atau mobile banking dengan penyimpanan file aman di Cloud S3.
     - Status transaksi otomatis `PENDING_FINANCE_APPROVAL`.
     - Antarmuka khusus Finance Admin untuk menyetujui (*Approve*) atau menolak (*Reject*) bukti pembayaran.

### 2.5 Tahap 5: Automated Disbursement API (24/7 Payouts) dengan Row-Level Lock & Gate Validasi Badge Ka'bah Emas
* **Mengapa Memerlukan Pengujian Row-Level Lock Khusus?**  
  Fitur penarikan uang otomatis ke rekening bank mitra adalah target utama eksploitasi peretas (misalnya *race condition* atau *double spending* dengan mengirim request penarikan simultan dalam milidetik yang sama). Selain itu, terdapat aturan syariat Anidar yang mewajibkan status Alumni Umroh.
* **Fokus Eksekusi:**
  1. Database Row-Level Locking:
     ```sql
     SELECT balance, is_alumni_umroh, bank_account_number 
     FROM wallets 
     WHERE agent_id = $1 
     FOR UPDATE;
     ```
     Kueri `FOR UPDATE` mengunci baris data dompet mitra selama transaksi berlangsung sehingga request penarikan kedua yang datang bersamaan wajib antre dan membaca saldo yang telah terpotong.
  2. Implementasi **Gate Validasi Badge Ka'bah Emas**:
     - Sistem memvalidasi kolom boolean `is_alumni_umroh`.
     - Jika `false`: request penarikan tunai otomatis ditolak HTTP 403 Forbidden (*"Saldo Ujroh Anda terkunci untuk penarikan tunai. Gunakan saldo untuk memotong pelunasan paket umroh Anda"*).
     - Jika `true`: sistem melanjutkan instruksi payout ke API Disbursement Gateway ke >140 bank nasional secara instan (5–15 detik).

### 2.6 Tahap 6: Dual-Channel Notification Service (WhatsApp Gateway & Transactional Email)
* **Mengapa Diletakkan Setelah Jalur Pembayaran & Payout?**  
  Notifikasi berperan menyampaikan status setiap transaksi finansial kepada pengguna secara real-time. Jika mesin finansial belum stabil, notifikasi yang dikirimkan berisiko salah atau membingungkan mitra.
* **Fokus Eksekusi:**
  1. WhatsApp Business Gateway Engine:
     - Pengiriman OTP pendaftaran & reset kredensial.
     - Notifikasi tagihan nomor VA & tautan QRIS.
     - Real-time Ujroh Alert: pesan langsung saat downline mendaftar (*"Alhamdulillah, komisi Rp 250.000 telah masuk ke saldo dompet Anda!"*).
     - Konfirmasi pencairan dana berhasil masuk ke rekening bank mitra.
  2. Transactional Email Service:
     - Pengiriman invoice tagihan resmi.
     - Pengiriman e-Kwitansi bertanda tangan digital dan berkas PDF perjanjian kemitraan syariah (*Akad Wakalah bil Ujrah*).
  3. Asynchronous Worker Pool:
     - Pengiriman notifikasi dijalankan melalui background job / message queue worker agar tidak membebani latency respons API utama.

### 2.7 Tahap 7: Frontend React 19 Mobile-First PWA (Member & Admin Dashboards, Blind Tree Policy)
* **Mengapa Baru Dibangun Setelah Seluruh Backend API Matang?**  
  Membangun antarmuka pengguna (Frontend) di atas API backend yang sudah stabil, terdokumentasi (Swagger/OpenAPI), dan teruji akan mempercepat kecepatan pengerjaan (*development velocity*) hingga 3x lipat serta mengeliminasi kerja ulang (*rework*) akibat perubahan format data API.
* **Fokus Eksekusi:**
  1. Arsitektur Frontend: React 19, Vite, Tailwind CSS, Lucide Icons, dan Zustand State Management.
  2. **Member / Pensyiar Portal (Mobile-First):**
     - Dashboard ringkas: Saldo Dompet Ujroh, Saldo Tabungan Umroh, dan Total Jamaah Sponsor Langsung.
     - Tombol Tarik Dana: Status dinamis (berwarna abu-abu terkunci jika belum berbadge Ka'bah Emas; hijau aktif jika berstatus Alumni Umroh).
     - Generator Tautan Referral & QR Code Syiar.
     - **Pemberlakuan Ketat Blind Tree Policy:** Pada bundle kode member portal, komponen visualisasi pohon downline ditiadakan secara total. Member hanya dapat melihat mutasi kredit uangnya sendiri demi mencegah pembajakan agen (*agent poaching*).
  3. **Admin Multi-Role Dashboards:**
     - **Super Admin Dashboard:** Akses visualisasi pohon hierarki keagenan (Interactive Genealogy Tree), master data paket, pengaturan komisi, dan tombol verifikasi status alumni umroh.
     - **Finance Admin Dashboard:** Antarmuka audit struk ATM manual dilengkapi fitur *High-Resolution Zoom Pan* serta rekonsiliasi arus kas 5 pos.
     - **Logistics Admin Dashboard:** Manajemen pengiriman starter kit (Batik, Koper, Mukena/Ihram) dan input resi ekspedisi (JNE/J&T/SiCepat).

### 2.8 Tahap 8: AI OCR Paspor (MRZ Parser), AI OCR Struk ATM, & Offline Voice Manasik PWA (Service Worker)
* **Mengapa Menjadi Fitur Lanjutan (Advanced Features)?**  
  Fitur kecerdasan buatan (AI) dan kemampuan offline adalah nilai tambah pembeda (*competitive edge*). Fitur ini membutuhkan data dan alur pendaftaran dasar yang sudah berfungsi prima di Tahap 4 dan 7.
* **Fokus Eksekusi:**
  1. **AI OCR Paspor (MRZ Parser):**
     - Algoritma pembacaan Machine Readable Zone (MRZ 2 baris format ICAO Doc 9303).
     - Ekstraksi otomatis: Nomor Paspor, Nama Lengkap, Tanggal Lahir, Masa Berlaku, dan Jenis Kelamin tanpa dependensi API cloud berbayar.
  2. **AI OCR Struk ATM Manual:**
     - Deteksi teks terdistorsi pada struk transfer mesin ATM/mobile banking (Deteksi Nominal, Tanggal, dan Nomor Rekening Pengirim) untuk mempermudah verifikasi divisi Finance.
  3. **PWA Offline Audio Voice Manasik di Depan Ka'bah:**
     - Service Worker (Cache Storage API) untuk mengunduh master audio doa suara ustadz asli Anidar ke perangkat jamaah saat terhubung Wi-Fi hotel.
     - Integrasi Web Speech API: aplikasi mengenali perintah suara jamaah (*"Doa Thawaf putaran ketiga"*) dan langsung memutar audio serta menampilkan teks doa secara 100% offline di Masjidil Haram tanpa sinyal internet.

### 2.9 Tahap 9: End-to-End Testing (UAT Finansial, Stress Testing, Security Penetration) & Production Deployment Satu Pintu
* **Mengapa Menjadi Penutup Sebelum Go-Live?**  
  Sebagai platform yang mengelola dana umat bernilai miliaran rupiah, sistem tidak boleh dirilis ke publik tanpa proses audit ketahanan, verifikasi matematika keuangan, dan uji penetrasi keamanan siber.
* **Fokus Eksekusi:**
  1. **UAT Finansial Ekstensif:** Simulasi pendaftaran 1.000 jamaah secara serentak dengan berbagai kombinasi pangkat upline untuk memvalidasi neraca 5 pos zero-deficit.
  2. **Stress & Concurrency Testing:** Uji beban (k6 / Locust) hingga 5.000 Virtual Users (VU) simultan untuk menguji ketahanan row-level lock saat penarikan saldo massal.
  3. **Security Penetration Testing:** Pengujian kerentanan OWASP Top 10 (SQL Injection, XSS, Broken Object Level Authorization / IDOR pada endpoint dompet).
  4. **Production Deployment Satu Pintu:** Konfigurasi VPS Ubuntu Server Linux, Docker Containerization, Nginx Reverse Proxy dengan SSL/TLS 1.3 A+ Rating, Hardening Firewall UFW, Otomasi Backup Harian Database ke Cloud S3 Cadangan, dan monitoring uptime 24/7.

---

## 3. MASTER TIMELINE PENGEMBANGAN (ROADMAP 12 MINGGU / 6 SPRINT)

Jadwal pengembangan dirancang menggunakan metodologi **Agile Scrum** dengan siklus **2 minggu per sprint** selama total **12 minggu** (3 bulan kalender).

### 3.1 Tabel Jadwal Mingguan (Week 1 s/d Week 12)

| Sprint | Minggu | Fokus Utama Modul | Aktivitas Engineering Spesifik | PIC / Owner |
|:---:|:---:|:---|:---|:---:|
| **Sprint 1** | **W1** | Environment Setup, DB Schema & Migrations | Inisialisasi Git Repo, Docker dev environment, instalasi PostgreSQL 16+, perancangan DDL, Indexing, dan migrasi skema tabel inti. | Lead DB Architect / Backend |
| | **W2** | Backend Clean Architecture, Auth & RBAC | Implementasi Clean Arch di Golang 1.22+, Gin framework, Argon2id hashing, dual-token JWT (Access & Refresh), middleware RBAC. | Lead Backend Dev |
| **Sprint 2** | **W3** | Core Commission Engine & Recursive CTE | Pemrograman logika Model B & Model A, Recursive CTE upline traversal, Dynamic Merchandise Deduction formula. | Senior Backend / FinTech Specialist |
| | **W4** | Double-Entry Ledger & Unit Testing Finansial | Implementasi mutasi saldo berpasangan, pembuatan 100+ automated test suite zero-deficit finansial, audit neraca Rp 1.000.000. | Senior Backend / QA Engineer |
| **Sprint 3** | **W5** | Payment Gateway API & Webhook Idempotency | Integrasi VA (BSI, BCA, Mandiri) & QRIS Dinamis Midtrans/Xendit, verifikasi HMAC-SHA512, implementasi Idempotency Token. | Senior Backend Dev |
| | **W6** | Fallback Struk ATM Manual & Notification Engine | Modul upload bukti transfer S3, verifikasi Finance, integrasi WhatsApp Gateway API & Transactional Email SMTP worker pool. | Backend Dev / Integration |
| **Sprint 4** | **W7** | Automated Disbursement API & Ka'bah Emas Gate | Integrasi API Payout 24/7, penerapan Row-Level Lock (`FOR UPDATE`), implementasi gerbang validasi boolean `is_alumni_umroh`. | Senior Backend Dev |
| | **W8** | Frontend React 19 Mobile PWA & Blind Tree | Setup React 19, Tailwind CSS, Zustand, autentikasi state, Dashboard Pensyiar Mobile-First, penegakan Blind Tree Policy. | Lead Frontend / UI-UX |
| **Sprint 5** | **W9** | Admin Multi-Role Dashboards | Pembuatan Super Admin Genealogy Tree, Finance Admin Zoom-Pan Review Struk ATM, Logistics Admin Resi Starter Kit. | Frontend Dev |
| | **W10** | AI OCR Paspor/Struk & PWA Voice Manasik Offline | Algoritma MRZ Parser paspor, AI OCR ekstraksi struk ATM, Service Worker offline caching audio doa & Web Speech Recognition. | Fullstack / AI Specialist |
| **Sprint 6** | **W11** | Security Audit, Concurrency & Financial UAT | Stress testing (k6) penarikan serentak, penetration testing OWASP, simulasi UAT finansial bersama jajaran manajemen Anidar. | Lead QA / DevOps / SecOps |
| | **W12** | Production Go-Live Satu Pintu & Pelatihan | Deployment VPS Cloud terpadu, setup SSL TLS 1.3, auto-backup S3, monitoring 24/7, serah terima & pelatihan staf travel. | Project Manager & All Leads |

---

### 3.2 Deliverables Konkret di Setiap Akhir Sprint

Setiap akhir sprint menghasilkan luaran terverifikasi yang siap didemonstrasikan kepada manajemen Anidar Travel:

```
[Sprint 1 End] ──► DDL DB PostgreSQL 16+ & Auth API Golang (JWT & RBAC Siap Pakai)
[Sprint 2 End] ──► Core Commission Engine Lulus 100% Zero-Deficit Automated Testing
[Sprint 3 End] ──► VA/QRIS Otomatis & Notifikasi WhatsApp Real-Time Beroperasi
[Sprint 4 End] ──► Pencairan Dana 24/7 Anti-Race Condition & PWA Mobile Member Siap
[Sprint 5 End] ──► Dashboard Admin 3-Pintu, AI OCR Paspor & Doa Offline di Ka'bah Siap
[Sprint 6 End] ──► Sistem Live di Production Server Satu Pintu (Zero-Downtime Go-Live)
```

1. **Deliverable Sprint 1 (Minggu 2):**
   - Skema database PostgreSQL 16+ lengkap dengan file migrasi versi (`golang-migrate`).
   - Layanan backend Golang Clean Architecture yang melayani endpoint autentikasi (`/api/v1/auth/login`, `/register`, `/refresh`).
   - Sistem RBAC yang memvalidasi otorisasi 5 role pengguna secara aman.

2. **Deliverable Sprint 2 (Minggu 4):**
   - Modul komisi mandiri (*Commission Engine Engine Module*) yang mampu memproses pendaftaran dan membagi dana ke 5 pos keuangan.
   - Hasil laporan uji unit (*Unit Test Coverage Report > 95%*) membuktikan akurasi pembagian Rp 1.000.000 tanpa selisih 1 rupiah pun pada seluruh kombinasi kenaikan pangkat mitra.

3. **Deliverable Sprint 3 (Minggu 6):**
   - Sandbox Payment Gateway aktif: kemampuan menghasilkan nomor VA BSI/BCA/Mandiri dan QRIS dinamis secara real-time.
   - Webhook receiver yang kebal terhadap serangan replay dan request ganda.
   - Bot WhatsApp dan Email otomatis yang mengirimkan pesan invoice dan kwitansi secara instan.

4. **Deliverable Sprint 4 (Minggu 8):**
   - Modul Disbursement otomatis yang terhubung ke rekening bank uji coba dengan bukti log eksekusi row-level lock.
   - Validasi proteksi penarikan: penolakan penarikan bagi akun non-alumni umroh dan keberhasilan bagi akun ber-Badge Ka'bah Emas.
   - Aplikasi PWA Member/Pensyiar versi Alpha yang dapat diinstal di smartphone (Android & iOS).

5. **Deliverable Sprint 5 (Minggu 10):**
   - Dashboard Super Admin dengan visualisasi pohon jaringan hierarki (Genealogy Tree).
   - Dashboard Finance dengan fitur pemindai gambar struk beresolusi tinggi (*Zoom-Pan Viewer*).
   - Fitur AI OCR Paspor yang berhasil membaca data MRZ dari foto paspor jamaah dalam < 2 detik.
   - Fitur Voice Manasik PWA yang berhasil memutar audio doa saat smartphone berada dalam mode pesawat (*Airplane Mode* / 100% Offline).

6. **Deliverable Sprint 6 (Minggu 12):**
   - Laporan resmi hasil Stress Testing, Security Penetration, dan Financial UAT yang ditandatangani bersama.
   - Lingkungan server produksi aktif dengan domain resmi, sertifikat SSL TLS 1.3, backup database otomatis ke Cloud S3, dan monitoring real-time.
   - Video panduan penggunaan dan sesi pelatihan teknis bagi manajemen kantor pusat Anidar Travel.

---

## 4. ANALISIS JALUR KRITIS (CRITICAL PATH METHOD - CPM) & DEPENDENSI

Dalam manajemen proyek berstandar industri, **Jalur Kritis (Critical Path)** adalah urutan tugas yang tidak boleh mengalami penundaan satu hari pun, karena keterlambatan pada jalur ini secara otomatis menunda tanggal peluncuran sistem secara keseluruhan.

```
[M1: DB DDL & Setup] ────────► [M2: Backend Auth & RBAC] ──► [M3: Commission Engine]
                                                                        │
┌───────────────────────────────────────────────────────────────────────┘
│
▼
[M4: Payment Gateway & VA] ──► [M5: Disbursement & Lock] ──► [M7: Member & Admin PWA]
                                                                        │
┌───────────────────────────────────────────────────────────────────────┘
│
▼
[M9: Testing & Security] ────► [M10: Production Go-Live]
```

### 4.1 Matriks Dependensi Antar-Modul

| ID | Modul Pekerjaan | Dependensi Prasyarat (Must Finish Before) | Dampak Jika Tertunda |
|:---:|:---|:---|:---|
| **M1** | Environment & DB Schema PostgreSQL | Tidak Ada (Inisial) | **KRITIS:** Seluruh pengerjaan backend dan frontend terhenti total. |
| **M2** | Golang Clean Arch & RBAC | M1 | **KRITIS:** Tidak ada API otentikasi untuk modul transaksi dan frontend. |
| **M3** | Core Commission Engine & Ledger | M1, M2 | **KRITIS:** Alur bisnis utama travel tidak dapat dijalankan. |
| **M4** | Hybrid Payment Gateway & Webhook | M1, M2, M3 | **KRITIS:** Transaksi pendaftaran dan mutasi saldo tidak dapat terpicu. |
| **M5** | Automated Disbursement API | M1, M2, M3, M4 | **KRITIS:** Penarikan uang tidak dapat diuji; risiko race condition fatal. |
| **M6** | Dual-Channel Notification Engine | M2, M4 | Non-Kritis (Dapat dikerjakan paralel / asinkron). |
| **M7** | Frontend React 19 PWA & Blind Tree | M2, M3, M4, M5 | **KRITIS:** Pengguna dan admin tidak memiliki antarmuka interaksi. |
| **M8** | AI OCR Paspor/Struk & Voice Manasik | M1, M7 | Non-Kritis (Dapat diisolasi sebagai modul add-on progresif). |
| **M9** | Stress Testing, UAT, & Security Audit | M1 s/d M8 | **KRITIS:** Sistem rentan dieksploitasi peretas dan gagal di produksi. |
| **M10** | Production Deployment Satu Pintu | M9 | **KRITIS:** Penentu akhir peluncuran sistem ke publik. |

---

## 5. DEFINITION OF DONE (DoD) TIAP FASE PENGEMBANGAN

Untuk memastikan kualitas kode dan keamanan data berstandar perbankan, setiap fase wajib memenuhi kriteria kelulusan (*Definition of Done*) berikut sebelum dinyatakan selesai:

### 5.1 DoD Fase 1 & 2: Database & Backend Core
- [x] Seluruh skema database PostgreSQL ternormalisasi minimal 3NF untuk data transaksi dan B-Tree Index terpasang pada foreign keys.
- [x] Skema migrasi database lolos uji coba *up* dan *down* tanpa error.
- [x] Kode sumber Golang mematuhi kaidah `golangci-lint` tanpa peringatan kode berbahaya atau kebocoran goroutine.
- [x] Dual-token JWT (Access & Refresh) teruji dengan mekanisme rotasi aman dan revokasi instan saat logout.
- [x] Middleware RBAC memblokir seluruh upaya akses ilegal lintas role (HTTP 401 Unauthorized / 403 Forbidden).

### 5.2 DoD Fase 3: Core Commission Engine
- [x] Logika Recursive CTE berhasil menelusuri 5 level upline dalam waktu eksekusi database < 15 milidetik.
- [x] Formula subsidi silang kenaikan komisi (Model A $\rightarrow$ Model B) memotong pos merchandise secara presisi: $\text{Merchandise} = 350.000 - (50.000 \times N_{\text{upgrade}})$.
- [x] Unit test otomatis mencakup skenario ekstrim: 0 upline naik, 1 upline naik, 2 upline naik, 3 upline naik, hingga pohon putus (*orphan tree*).
- [x] Dalam setiap skenario, total kalkulasi: $\text{Tabungan} + \text{Merchandise} + \text{Reward} + \text{Ujroh G1} + \text{Royalti G2-G5} = \text{Rp } 1.000.000$ (Zero Deficit 100%).
- [x] Double-entry ledger mencatat mutasi debit dan kredit secara berpasangan dan balance.

### 5.3 DoD Fase 4 & 5: Payment Gateway & Automated Disbursement
- [x] Webhook payment gateway memvalidasi signature HMAC-SHA512 dan menolak request tanpa signature valid.
- [x] Mekanisme Idempotency Key menolak request webhook duplikat tanpa menduplikasi kredit saldo mitra.
- [x] Kueri penarikan dana menerapkan `SELECT ... FOR UPDATE` (Row-Level Locking) pada tabel dompet.
- [x] Uji coba penarikan serentak (*concurrent race test*) membuktikan tidak terjadi double-spending pada saldo mitra.
- [x] Pengecekan status Alumni Umroh berhasil: tombol penarikan terkunci bagi mitra non-alumni dan terbuka bagi pemilik Badge Ka'bah Emas.

### 5.4 DoD Fase 6 & 7: Notifikasi & Frontend React 19 PWA
- [x] WhatsApp Gateway dan Transactional Email berhasil mengirim pesan real-time dalam waktu < 5 detik pasca-transaksi.
- [x] Frontend React 19 PWA memenuhi skor audit Google Lighthouse: Performance > 90, Accessibility > 90, Best Practices > 90, SEO > 90.
- [x] Aplikasi PWA dapat dipasang (*installable*) di layar beranda Android dan iOS dengan ikon dan splash screen resmi.
- [x] **Blind Tree Policy terverifikasi:** Tidak ditemukan request API atau komponen visual di sisi member portal yang mengekspos data jaringan pohon downline.

### 5.5 DoD Fase 8: AI OCR & Offline Voice Manasik
- [x] AI OCR Paspor mengekstraksi MRZ dengan tingkat akurasi karakter > 98% pada resolusi foto standar kamera HP.
- [x] AI OCR Struk mendeteksi nominal transfer dan tanggal pembayaran secara otomatis.
- [x] Service Worker PWA melakukan pre-caching file audio doa manasik rekaman ustadz asli Anidar ke perangkat.
- [x] Web Speech Recognition merespons perintah suara jamaah dalam mode offline (*Airplane Mode*) tanpa koneksi internet.

### 5.6 DoD Fase 9: UAT, Keamanan, & Production Deployment
- [x] Uji penetrasi keamanan (Pen-Test) menyatakan sistem bebas dari kerentanan High & Critical (SQLi, XSS, CSRF, IDOR).
- [x] Stress testing membuktikan backend stabil menangani 2.000 request/detik dengan latensi respons P99 < 300 ms.
- [x] Lingkungan server produksi satu pintu aktif dengan konfigurasi firewall tertutup, SSL TLS 1.3, dan backup harian S3 terverifikasi dapat di-restore.
- [x] Berita Acara UAT ditandatangani oleh Dewan Direksi dan Manajemen Anidar Travel.

---

## 6. MANAJEMEN RISIKO TEKNIS & MATRIKS MITIGASI

Setiap proyek teknologi berisiko mengalami kendala tak terduga. Berikut adalah rencana mitigasi mitigasi proaktif yang disiapkan oleh Tim Solutions Architect:

| Kategori Risiko | Deskripsi Potensi Masalah | Probabilitas | Dampak | Strategi Mitigasi Proaktif & Solusi Teruji |
|:---|:---|:---:|:---:|:---|
| **Finansial & Concurrency** | **Race Condition saat Payout Massal:** Mitra mengeklik tombol tarik saldo berkali-kali secara serentak sehingga uang terkirim melebihi saldo. | Sedang | **Kritis** | **Mitigasi:** Penerapan Database Row-Level Locking (`FOR UPDATE`) pada PostgreSQL dalam transaksi atomik (`ISOLATION LEVEL SERIALIZABLE`). Transaksi kedua diblokir hingga transaksi pertama selesai memotong saldo. |
| **Kemitraan & Etika Bisnis** | **Pembajakan Mitra (Agent Poaching):** Leader melihat struktur pohon jaringan downline dan memindahkan mitra ke travel lain. | Tinggi | **Tinggi** | **Mitigasi:** Penerapan **Blind Tree Policy** secara absolut. Visualisasi pohon jaringan 100% diblokir di level API dan UI member. Hanya Super Admin kantor pusat yang memiliki akses melihat struktur jaringan. |
| **Integrasi Pihak Ketiga** | **Downtime Payment Gateway / Webhook Timeout:** Server gateway mengalami gangguan saat jam transaksi sibuk. | Sedang | **Tinggi** | **Mitigasi:** 1) Penyediaan jalur cadangan **Upload Struk ATM Manual** dengan audit visual; 2) Sistem antrean rekonsiliasi otomatis (*polling job*) berkala untuk memeriksa status transaksi yang tertahan. |
| **Infrastruktur Tanah Suci** | **Hilang Sinyal di Depan Ka'bah:** Jamaah tidak dapat mengakses panduan doa manasik karena kepadatan jaringan internet di Masjidil Haram. | **Sangat Tinggi** | **Tinggi** | **Mitigasi:** Arsitektur **Offline-First PWA** dengan Service Worker (Cache Storage). Master audio suara ustadz asli diunduh saat jamaah di hotel, sehingga aplikasi berjalan 100% offline saat thawaf. |
| **Integritas Data Keagenan** | **Pendaftaran Akun Bodong / Kloning NIK:** Oknum mendaftarkan NIK fiktif untuk memanipulasi syarat kenaikan pangkat Model A. | Sedang | **Tinggi** | **Mitigasi:** Validasi ketat di level database: Unique Constraint pada kolom `nik`, audit OCR KTP/Paspor, serta verifikasi manual berkas identitas oleh Admin sebelum akun diaktifkan. |
| **Beban Puncak Musiman** | **Lonjakan Traffic Musim Umroh / Ramadhan:** Ribuan jamaah mengakses sistem pelunasan dan tabungan secara bersamaan. | Sedang | **Sedang** | **Mitigasi:** Optimasi Connection Pooling database (`pgxpool`), in-memory caching Redis untuk katalog paket publik, serta arsitektur Golang yang sangat hemat konsumsi RAM/CPU. |

---

## 7. RENCANA IMPLEMENTASI PRODUKSI SATU PINTU (MANAGED PARTNERSHIP)

Berdasarkan kesepakatan penawaran pada **Proposal Sistem Informasi (Skema A - Professional Managed Partnership)**, seluruh implementasi server dan peluncuran dikelola secara **Satu Pintu (All-in-One)** oleh Tim Pengembang:

```
                                [INTERNET / USERS]
                                         │
                                         ▼
                     [Cloudflare CDN & DDoS Protection / SSL]
                                         │
                                         ▼
                     [Nginx Reverse Proxy & Rate Limiter]
                                         │
                    ┌────────────────────┴────────────────────┐
                    ▼                                         ▼
        [React 19 Mobile PWA]                      [Golang Backend API]
        (Static Assets / S3)                       (Gin Web Framework)
                                                              │
                                         ┌────────────────────┴────────────────────┐
                                         ▼                                         ▼
                              [PostgreSQL 16+ Database]                  [Cloud S3 Storage]
                              (Row-Level Lock & Ledgers)                 (Foto KTP/Paspor/Struk)
                                         │
                                         ▼
                             [Automated Daily Backup]
                             (Encrypted Multi-Region S3)
```

1. **Spesifikasi Server Produksi:**
   - Linux Ubuntu Server 24.04 LTS (Dedicated Enterprise VPS).
   - Multi-Core High-Clock CPU & Enterprise NVMe Storage.
   - Nginx Reverse Proxy dengan enkripsi SSL/TLS 1.3 Wildcard bersertifikat resmi.
   - Docker Containerization untuk kemudahan deployment dan isolasi proses.
2. **Keamanan & Backup Terjadwal:**
   - Firewall UFW dengan konfigurasi proteksi port tertutup (hanya port 80 dan 443 yang terbuka ke publik).
   - Automated Daily Snapshot & Backup Database PostgreSQL terenkripsi ke Cloud S3 eksternal setiap pukul 02:00 WIB.
   - RPO (*Recovery Point Objective*) < 24 jam dan RTO (*Recovery Time Objective*) < 1 jam.
3. **Dukungan Operasional Paska Rilis:**
   - Monitoring kesehatan server 24/7 dengan peringatan instan (*real-time incident alert*).
   - Rekonsiliasi mingguan saldo ujroh dan arus kas 5 pos keuangan.
   - Pendampingan khusus staf keuangan dan operasional Anidar Travel selama 30 hari pertama paska peluncuran.

---

## 8. LEMBAR PENGESAHAN & PERSETUJUAN ROADMAP

Dokumen Master Roadmap dan Timeline Pengembangan Sistem ini disepakati dan disahkan oleh pihak-pihak terkait sebagai acuan resmi pelaksanaan proyek:

<br><br>

| Disusun Oleh: | Disetujui Oleh: | Disahkan Oleh: |
|:---:|:---:|:---:|
| <br><br><br>_________________________<br>**Lead Solutions Architect**<br>Senior Technical Project Manager | <br><br><br>_________________________<br>**Direktur Operasional**<br>Anidar Travel | <br><br><br>_________________________<br>**Direktur Utama / Owner**<br>Anidar Travel |

**Tanggal Pengesahan:** 24 November 2026  
**Status Eksekusi:** APPROVED FOR SPRINT 1 COMMENCEMENT
