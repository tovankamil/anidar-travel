# DOKUMENTASI LENGKAP SISTEM & FITUR APLIKASI GRASINDO TRAVEL
**Platform:** Grasindo Travel (PT. Pradana Grasindo Travel / Sistem Anidar Travel)  
**URL Aplikasi:** `https://grasindotravel.com/app`  
**Akun Analisis:** `artikeljakarta@gmail.com` (Member: TOFAN, Status: Member Regular)  
**Tanggal Analisis:** 23 November 2026  

---

## 1. Ringkasan Eksekutif & Arsitektur Aplikasi

Aplikasi web **Grasindo Travel** (`grasindotravel.com`) merupakan sistem informasi terpadu yang memadukan portal pemesanan paket umroh/haji dengan sistem keagenan kemitraan *(affiliate & multi-tier marketing)* berbasis syariah. 

Aplikasi dibangun menggunakan stack **Laravel** dengan arsitektur Blade + Bootstrap 5, autentikasi berbasis sesi aman (CSRF protected), dan modul area member yang komprehensif.

---

## 2. Peta Menu Navigasi (Sitemap Member Area)

```
[MEMBER AREA GRASINDO TRAVEL]
│
├── 1. MENU UTAMA
│   ├── Dashboard (/app/dashboard)
│   ├── Pesan Paket (/service/all)
│   ├── Riwayat Pemesanan (/app/transaction)
│   └── Profil (/app/profile)
│
├── 2. JARINGAN & LAPORAN
│   ├── Network (Dropdown)
│   │   └── Jaringan Saya (/app/network/downline)
│   └── Laporan (Dropdown)
│       └── Bonus / Ujroh (/app/laporan/bonus)
│
├── 3. INFORMASI & AKUN
│   ├── Informasi (Dropdown)
│   │   └── Do'a & Tata Cara (/app/informasi/doa)
│   └── Upgrade Marketing (/app/upgrade)
│
└── 4. KONTROL HEADER & PROFIL
    ├── Tombol Website (Menuju Landing Page Publik)
    ├── Dropdown Profil (Profil Saya & Logout)
    └── Logout (/app/logout)
```

---

## 3. Analisis Lengkap Setiap Menu, Fungsi Tombol, & Elemen Halaman

### 3.1 Menu Dashboard (`/app/dashboard`)
Halaman utama setelah member berhasil login yang menyajikan ringkasan metrik kinerja finansial dan jaringan.

#### A. Kartu Ringkasan Metrik (Header Metrics):
1. **Tabungan (`Rp 0`):** Menampilkan akumulasi saldo tabungan umroh jamaah/mitra. Pada skema keagenan DP Rp 1.000.000, pos ini otomatis terisi saldo awal **Rp 100.000**.
2. **Pesanan Aktif (`0`):** Jumlah transaksi paket umroh/haji yang sedang dalam proses verifikasi atau perjalanan aktif.
3. **Jaringan (`0`):** Jumlah total mitra atau downline yang terdaftar di bawah struktur referral pengguna.
4. **Bonus / Ujroh (`0`):** Saldo komisi dan royalti yang diperoleh dari transaksi jaringan yang siap dicairkan *(withdrawal)*.
5. **Deposit (Umroh) (`0`):** Catatan deposit dana komitmen porsi umroh.

#### B. Bagian Pesanan Saya (Recent Orders):
- Status pemesanan terkini.
- **Tombol `+ Pesan Paket Sekarang`:** Tombol cepat berwana hijau untuk langsung membuka katalog paket (`/service/all`).
- **Tautan `Lihat Semua`:** Mengarahkan ke Riwayat Pemesanan lengkap (`/app/transaction`).

#### C. Bagian Kelengkapan Data Profil:
- Menampilkan status kelengkapan data pribadi jamaah/mitra.
- **Tombol `Lihat Semua Profil`:** Mengarah ke data profil jamaah (`/app/transaction/jamaah-profil`).

#### D. Bagian Aksi Cepat (Quick Actions):
Menyediakan shortcut navigasi cepat:
- `Pesan Paket` $\rightarrow$ membuka katalog paket.
- `Edit Profil` $\rightarrow$ membuka form pengisian identitas, rekening, & KTP.
- `Jaringan Saya` $\rightarrow$ membuka pohon/daftar downline.
- `Laporan Bonus` $\rightarrow$ membuka mutasi perolehan ujroh.

#### E. Bagian Link Referral Anda:
- Input link unik: `https://grasindotravel.com/app/auth/register?referral=RPRP4GGWQM`
- **Tombol `Salin`:** Meng-copy URL pendaftaran secara instan ke clipboard untuk disebarkan ke calon jamaah / calon pensyiar baru.

---

### 3.2 Menu Pesan Paket (`/service/all`)
Katalog digital paket perjalanan ibadah yang disediakan oleh travel.

#### A. Titik Akses Menuju Halaman Ini:
Menu ini dapat diakses dari 3 titik berbeda di dalam aplikasi:
1. **Sidebar Menu:** Klik menu **`Pesan Paket`**.
2. **Dashboard Button:** Klik tombol **`+ Pesan Paket Sekarang`** pada kartu Pesanan Saya.
3. **Riwayat Pemesanan Button:** Klik tombol hijau kanan atas **`+ Pesan Paket Baru`** pada halaman transaksi.

#### B. Fitur & Komponen Katalog:
1. **Pencarian Cerdas (`Search Bar`):** Filter berbasis kata kunci paket, maskapai penerbangan, atau hotel.
2. **Filter Kiri (Sidebar Filter):**
   - **Bintang Hotel:** Rating hotel Makkah/Madinah (Bintang 1 s/d 5).
   - **Fasilitas:** Centang fasilitas gratis (Air Zam-Zam, Asuransi Perjalanan, City Tour Makkah & Madinah, dll.).
   - **Tombol `Reset` & `Terapkan Filter`:** Mengatur ulang atau mengeksekusi filter.
3. **Daftar Paket Perjalanan (Product Cards):**
   - Menampilkan paket Umrah Syawal (Rp 34,5 Juta), Haji ONH Plus (Rp 268,2 Juta / \$16.000), Umrah Extra Thaif (Rp 35,5 Juta), dll.
   - Menampilkan durasi hari, maskapai (Saudia / Riyadh Air / Garuda), hotel bintang, tipe kamar (Quad, Triple, Double), dan tombol pemesanan.

---

### 3.3 Menu Riwayat Pemesanan (`/app/transaction`)
Pusat manajemen dan pelacakan seluruh transaksi pendaftaran dan paket umroh.

#### A. Tombol Utama:
- **Tombol `+ Pesan Paket Baru`:** Terletak di pojok kanan atas dengan aksen hijau-emas untuk membuat pemesanan paket baru.

#### B. Panel Filter & Pencarian:
- **Input Pencarian (`q`):** Cari nomor invoice atau nama paket.
- **Select Status (`status`):** Filter status transaksi (Semua, Menunggu Pembayaran, Terverifikasi, Selesai, Batal).
- **Select Metode Bayar (`payment_type`):** Filter metode transfer / Virtual Account.
- **Date Picker (`date_from` & `date_to`):** Filter rentang tanggal transaksi.
- **Tombol `Cari` & `Reset`:** Tombol ikon loop dan reload untuk memperbarui tabel.

#### C. Tabel Riwayat Transaksi:
Kolom tabel mencakup:
1. **Invoice / Paket:** Nomor kode invoice unik dan nama paket yang diambil.
2. **Tanggal:** Waktu transaksi dibuat.
3. **Keberangkatan:** Tanggal jadwal jadwal terbang/keberangkatan jamaah.
4. **Status:** Status pembayaran (Pending, Paid, Failed).
5. **Pembayaran:** Rincian termin pembayaran (DP Rp 1.000.000, Cicilan, atau Pelunasan).
6. **Total:** Nilai total pembayaran.
7. **Aksi:** Tombol aksi detail invoice, upload bukti bayar, cetak kwitansi, atau input data paspor jamaah.

---

### 3.4 Menu Profil Saya (`/app/profile`)
Pusat pengelolaan identitas legalitas mitra dan data rekening pencairan bonus.

#### A. Data Header Pengguna:
- Inisial Avatar ("T").
- Nama Lengkap: **TOFAN**.
- Email: `artikeljakarta@gmail.com`.
- Status Keanggotaan: **Member Regular** (Status dasar sebelum melakukan Upgrade Marketing).
- Kode Referral: `RPRP4GGWQM`.
- Indikator Bonus (`0`) & Jaringan (`0`).

#### B. Formulir Data Pribadi:
- `NIK`: Nomor Induk Kependudukan (KTP).
- `Nama Lengkap *`: Nama sesuai dokumen kependudukan.
- `Email`: Alamat surat elektronik aktif.
- `No Telepon *`: Nomor kontak WhatsApp.

#### C. Formulir Data Bank (Untuk Pencairan Ujroh/Bonus):
- `Nama Bank`: Pilihan bank nasional (BCA, Mandiri, BRI, BNI, BSI, CIMB Niaga).
- `Nomor Rekening`: Nomor rekening bank tujuan penarikan.
- `Nama Pemilik Rekening`: Nama nasabah (harus sesuai dengan nama member).

#### D. Formulir Alamat Lengkap:
- `Alamat Lengkap`: Nama jalan, nomor rumah, RT/RW.
- Dropdown Berjenjang: `Provinsi` $\rightarrow$ `Kota/Kabupaten` $\rightarrow$ `Kecamatan`.
- `Kode Pos`: Kode pos domisili.

#### E. Upload Dokumen Kependudukan:
- `Upload KTP`: Input file foto/scan KTP (Format JPG, JPEG, PNG maksimal 2MB).
- **Tombol `Simpan Perubahan`:** Tombol submit untuk memperbarui basis data member.

---

### 3.5 Menu Jaringan Saya (`/app/network/downline`)
Modul pelacakan jaringan afiliasi dan pohon sponsorship mitra.

#### A. Komponen:
1. **Banner Link Referral:** Kolom salin tautan referral pengguna.
2. **Kartu Header Jaringan:** Menampilkan statistik total member langsung binaan pengguna (`0 member`).
3. **Tabel Struktur Jaringan (Downline Table):**
   - **Nama Lengkap:** Nama downline terdaftar.
   - **Provinsi:** Lokasi domisili mitra.
   - **Kota/Kabupaten:** Daerah operasional mitra.
   - **Status:** Status keaktifan (Member Regular, Pensyiar Baitullah / PB, KD, M, ME, GM).
   - **Tanggal Daftar:** Waktu pendaftaran akun baru.
   - **Aksi:** Tombol untuk melihat detail performa atau struktur sub-downline.

---

### 3.6 Menu Laporan Bonus / Ujroh (`/app/laporan/bonus`)
Modul pencatatan buku besar kas komisi dan histori penarikan dana mitra.

#### A. Filter Periode:
- Input `Tanggal Awal` dan `Tanggal Akhir`.
- Tombol **`Tampilkan`** dan **`Reset`**.

#### B. Tabel Buku Besar Komisi:
- **Deskripsi:** Keterangan sumber bonus (misal: *Bonus Sponsor Langsung Pendaftaran CPB [Nama Jamaah]*, *Royalti Overriding Generasi 3*, dsb.).
- **Jumlah:** Nilai nominal uang (misal: `+ Rp 250.000`, `+ Rp 100.000`, `+ Rp 50.000`).
- **Kategori:** Jenis ujroh (`Direct Sponsor`, `Royalti Karir / Overriding`, `Pencairan / Withdrawal`).
- **Tanggal:** Waktu pencatatan bonus.

---

### 3.7 Menu Informasi Do'a & Panduan (`/app/informasi/doa`)
Fitur pendukung syiar dan bekal ibadah jamaah:
- Kumpulan bacaan doa safar, niat ihram di miqat, doa thawaf, sai, tahallul, hingga ziarah Madinah.
- Tabel materi dengan judul panduan dan tanggal publikasi.

---

### 3.8 Menu Upgrade Marketing (`/app/upgrade`)
Fitur pintu gerbang perpindahan status dari **Member Regular** menjadi **Pensyiar Baitullah (PB)** aktif.

#### A. Mekanisme & Validasi Sistem:
1. **Validasi Profil Awal:** Halaman memvalidasi apakah pengguna sudah mengisi data NIK, alamat lengkap (kecamatan & kode pos), dan nomor telepon. Jika belum, sistem menampilkan pesan:
   > *"Lengkapi Profil Terlebih Dahulu. Untuk melakukan Upgrade Marketing, pastikan data NIK, alamat lengkap (kecamatan & kode pos) sudah terisi di profil Anda."*  
   > Disertai tombol **`Lengkapi Profil`** yang mengarahkan ke form profil.
2. **Proses Upgrade Keagenan:**
   - Setelah profil lengkap, halaman ini memproses transaksi pembayaran **Biaya Keagenan / DP Umroh Rp 1.000.000**.
   - Pembayaran DP Rp 1.000.000 inilah yang menjadi pemicu *(trigger)* eksekusi pembagian komisi **Model B** dan upgrade peringkat **Model A**.

---

## 4. Alur Sistem Bisnis (End-to-End Business Flow)

```
[CALON MITRA / JAMAAH]
         │
         ▼
1. Registrasi via Link Referral Sponsor
   (https://grasindotravel.com/app/auth/register?referral=...)
   Status awal: MEMBER REGULAR (CNPB)
         │
         ▼
2. Lengkapi Profil Pribadi, Alamat & Data Bank
   (/app/profile)
         │
         ▼
3. Buka Menu Upgrade Marketing
   (/app/upgrade)
   Membayar DP Keagenan Rp 1.000.000
         │
         ▼ (Sistem Eksekusi Distribusi Dana DP)
   ├────────────────────────┬────────────────────────┤
   ▼                        ▼                        ▼
[Pos Tabungan Umroh]   [Pos Merchandise]     [Pos Bonus Jaringan]
Salur Rp 100.000       Alokasi Rp 350.000    Distribusi Rp 500.000:
ke buku tabungan       untuk starter kit      - G1 (Sponsor): Rp 250.000
jamaah                 (Dapat disubsidi       - G2 (Upline 1): Rp 100.000
                       jika upline naik       - G3 (Upline 2): Rp 50.000 (100k jika KD)
                       pangkat)               - G4 (Upline 3): Rp 50.000 (100k jika M/ME)
                                              - G5 (Upline 4): Rp 50.000 (100k jika ME/GM)
                                              - Reward Pool: Rp 50.000
         │
         ▼
4. Status Agen Di-Upgrade Menjadi PENSYIAR BAITULLAH (PB)
   Mitra resmi berhak melakukan syiar & menerima ujroh sponsor Rp 250.000
         │
         ▼
5. Pemesanan Paket Umroh Jamaah
   (/service/all atau tombol "+ Pesan Paket Baru")
   Pilih paket (Syawal, Reguler, ONH Plus) -> Isi data jamaah -> Bayar pelunasan
         │
         ▼
6. Akumulasi Kinerja & Kenaikan Karir
   PB membina 10 PB -> Naik KD (Royalti 100k)
   KD membina 10 KD -> Naik M
   M membina 6 M    -> Naik ME
   ME membina 2 ME  -> Naik GM
```

---

## 5. Ringkasan Keselarasan Fitur Web dengan Desain Sistem

| Komponen di Aplikasi Web Grasindo | Korelasi dalam Desain Model A & Model B |
| :--- | :--- |
| **Card Tabungan (`Rp 0`)** | Menampung alokasi **Rp 100.000** dari setiap pembayaran DP pendaftaran. |
| **Menu Upgrade (`/app/upgrade`)** | Titik transaksi setoran DP pendaftaran **Rp 1.000.000** yang memicu auto-split komisi. |
| **Card Bonus / Ujroh** | Menampung total perolehan hak komisi: Sponsor (250k), G2 (100k), dan G3-G5 (50k/100k). |
| **Menu Jaringan (`/app/network`)** | Tempat memantau jumlah downline langsung dan jenjang karir (PB, KD, M, ME, GM). |
| **Tombol `Pesan Paket Baru`** | Titik ekspansi penjualan paket umroh riil (katalog `/service/all`) untuk pelunasan jamaah. |
