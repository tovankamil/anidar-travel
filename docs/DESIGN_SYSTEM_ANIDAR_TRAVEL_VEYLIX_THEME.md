# MASTER DESIGN SYSTEM & ARCHITECTURAL BLUEPRINT
# ANIDAR TRAVEL SMART ECOSYSTEM
## Adaptasi Visual & Rekayasa Arsitektur Template "Veylix" (Warm Champagne Edition) ke dalam Platform Travel Umroh & Keagenan Syariah Multi-Tier

**Nomor Dokumen:** DSY-001/ANIDAR-TECH/XI/2026  
**Versi Sistem:** 2.0.0 (Executive Golden Champagne Release)  
**Tanggal Terbit:** 24 November 2026  
**Status Dokumen:** Master UI/UX & Design System Architecture Blueprint  
**Penyusun:** Senior Web Design Engineer & UI/UX Systems Architect  
**Target Platform:** Web Desktop (HQ Admin), Responsive Tablet, & Mobile-First PWA Shell (Mitra & Jamaah)

---

## 1. ANALISIS DETAIL GAYA VISUAL TEMPLATE VEYLIX (BERDASARKAN TAMPILAN RESMI)

Berdasarkan analisis visual mendalam terhadap artefak screenshot resmi template **"Veylix - Tailwind CSS E-Commerce Admin HTML Template"** (ThemeForest item 65166737):

### 1.1 Palet Warna & Atmosfer Visual (Warm Champagne Aesthetic)
Berbeda dari dashboard enterprise konvensional yang kaku dengan latar abu-abu dingin (`#F1F5F9`), Veylix mengusung tema **Warm Champagne / Oat Cream Harmony** yang memberikan ketenangan, kemewahan halus, dan kenyamanan visual maksimal bagi mata pengguna:
- **Canvas / Root Background:** Warna warm cream champagne oat (`#EFECE3` / `#F5F2EB`).
- **Floating Sidebar Surface:** Warna cream hangat bertekstur lembut (`#EAE4D6` / `#F3EFE6`).
- **Card Surfaces (Elevated Cards):** Warna putih krem gading bersih (`#FBF9F4` / `#FFFFFF`).
- **Card Bordering:** Garis pembatas sangat halus dan hangat (`border-[#E4DEC9]` / `border-amber-200/60`).
- **Elevation & Box Shadow:** Bayangan mikro bergradasi hangat yang tidak mencolok (`0 4px 20px -2px rgba(120, 108, 82, 0.06), inset 0 1px 0 0 rgba(255, 255, 255, 0.9)`).
- **Aksen Aktif & Highlight:** Warna golden amber lembut (`#FDE896` / `#F5C842`) dengan indikator garis vertikal emas di sisi kiri item navigasi aktif.
- **Pastel Row Accents (Tabel & Baris List):**
  * `pastel-mint`: `#E3F3EA` $\rightarrow$ `#EDF7F1` (Status Sukses, Lunas, Delivered).
  * `pastel-ice`: `#E5EFF8` $\rightarrow$ `#EFF5FB` (Status On-Transit, Menengah).
  * `pastel-lavender`: `#ECE8F6` $\rightarrow$ `#F4F1FA` (Status Finansial, Review).
  * `pastel-peach`: `#F7EAE2` $\rightarrow$ `#FBF2EC` (Status Tertunda, Logistik).
  * `pastel-amber`: `#F9EFC7` $\rightarrow$ `#FCF6DF` (Status Menunggu Struk / Alert).

### 1.2 Anatomi Komponen & Layout Veylix
1. **Floating Detached Sidebar (Sidebar Melayang):**
   - Struktur kartu melayang terpisah (*floating detached card*) dengan radius sudut besar (`rounded-[28px]`), terpisah sejauh 16px–20px dari tepi layar browser.
   - Header sidebar memuat ikon brand berbentuk tas belanja/emblem emas dengan gradasi hangat, nama brand tebal (*extrabold*), serta tombol kecil melayang di tepi kanan untuk kolaps/ekspansi.
   - Navigasi dikelompokkan dalam 3 seksi utama:
     * **Operate:** Overview / Dashboard Utama, Produk / Paket, Pesanan, Inventori / Gudang, Data Pelanggan / Mitra.
     * **Commerce:** Checkout & Pricing, Marketplace, Online Store, Gateway Pembayaran.
     * **Grow & Connect:** Laporan Analitik, Komunikasi, AI Assistant, Media & Dokumen.
2. **Top Header Bar (Floating Pill Navigation):**
   - Menghilangkan header bar balok penuh yang kaku, digantikan oleh jajaran kapsul/pil melayang (*floating rounded pills*, radius 18px–20px):
     * **Search Bar Pill:** Input pencarian dengan ikon kaca pembesar dan badge pintasan keyboard `⌘ K`.
     * **Quick Status KPI Pills:** Kapsul terbagi 3 dengan ikon berwarna pastel lembut (`Orders 1,248`, `Low stock 8`, `Delayed 3`).
     * **Date Range Filter Pill:** Dropdown dinamis kalender (misal: `Last 30 days` / `Bulan Ini`).
     * **Language & Region Pill:** Pilihan bendera dan mata uang transaksi (`IDR / Rp`).
     * **Notification Bell Pill:** Ikon lonceng dengan dot indikator merah lembut.
     * **User Profile Chip Pill:** Avatar lingkaran inisial huruf berlatar emas lembut, nama lengkap, role/jabatan, dan chevron dropdown.
3. **Dashboard Hero Layout (Screenshot 2 Veylix):**
   - **Kartu Kiri (Total Sales GMV & Spline Trend):**
     * Total Sales dalam angka besar tebal, persentase pertumbuhan bulanan (+12% / +14%), sparkline bar vertikal emas, dan 3 metrik kecil di bawah (*Orders, Conversion, Avg Value*).
     * Grafik Revenue Trend menampilkan kurva *dual smooth spline* (garis kurva emas halus untuk realisasi saat ini, garis abu-abu putus-putus untuk target sebelumnya).
   - **Kartu Tengah (3D Isometric Room Illustration):**
     * Banner sapaan di bagian atas (*"Good evening, Alex - Your store, in motion"*) dan indikator kesehatan sistem 100%.
     * Ilustrasi 3D Isometrik beresolusi tinggi yang menampilkan ruang fulfillment/logistik dengan rak kotak, conveyor belt berjalan, forklift pallet, dan tanaman pot hijau dekoratif.
     * Baris bawah kartu tengah memuat 4 mini metric cards (*Products, Customers, Returning, Delivery*).
   - **Kartu Kanan (Order Fulfillment & Live Shipments):**
     * *Order Fulfillment:* 5 baris progress bar dengan ikon multi-warna pastel (Orders received, Processing, Packed, Shipped, Delivered).
     * *Live Shipments:* Daftar real-time pelacakan kiriman paket dengan nomor resi, waktu, dan badge pill status (`Out for delivery`, `In transit`, `Label created`, `Delayed`).
     * *Sales Channels:* Komposisi saluran penjualan dengan progress bar horizontal persentase dan tooltip harga.
4. **Layout Grid Tabel & Analitik (Screenshot 1 Veylix):**
   - **Tabel Recent Sales (Pesanan Terbaru):** Menampilkan Order ID, Customer, Items, Amount, Status badge hijau lembut `Paid`, dan waktu transaksi, dilengkapi navigasi halaman (pagination `1-4 of 7`).
   - **Tabel Recent Deliveries (Pelacakan Pengiriman):** Menampilkan Tracking #, Customer, Destination, Status badge, dan estimasi waktu sampai (ETA).
   - **Top Buying Regions:** Peta dunia/wilayah dengan kode negara dan persentase kontribusi (US, GB, CA, DE, AU).
   - **Row 2 Analitik:**
     * *Top Products:* Daftar ranking produk 1, 2, 3 dengan background baris pastel.
     * *Inventory Status:* Gauge donut chart persentase stok aman (84% In Stock).
     * *Low Stock Alerts:* Peringatan barang menipis dengan teks kuantitas merah lembut.
     * *Payment Methods:* Donut chart multi-warna dengan total sales di tengah lingkaran.
   - **Bottom Horizontal Ribbon (Quick Actions Bar):**
     * Bilah horizontal melayang di bawah layar memuat tombol-tombol cepat dengan ikon pastel: `+ Add Product`, `Create Discount`, `Manage Orders`, `Run Campaign`, `View Reports`, `AI Assistant`.

---

## 2. TRANSLASI MODUL VEYLIX KE DALAM EKOSISTEM ANIDAR TRAVEL

Sistem keagenan umroh Anidar Travel mengadopsi 100% elegansi visual Veylix Warm Champagne dan mentranslasikannya ke dalam alur bisnis syariah:

```
┌──────────────────────────────────────────┐         ┌──────────────────────────────────────────────┐
│        ELEMEN VISUAL ASLI VEYLIX         │         │         ADAPTASI ANIDAR SMART ECOSYSTEM      │
├──────────────────────────────────────────┤         ├──────────────────────────────────────────────┤
│ 1. Canvas Warm Champagne (#EFECE3)       │  ───►   │ Latar Belakang Hangat Nuansa Pasir Makkah    │
│ 2. Total Sales GMV ($68,420)             │  ───►   │ Total DP Masuk: Rp 148.000.000 (148 Jamaah)  │
│ 3. 3D Isometric Warehouse Room           │  ───►   │ 3D Isometric Ka'bah & Umroh Logistics Hub    │
│ 4. Order Fulfillment (5 Status Bars)     │  ───►   │ Pipeline DP -> Verif -> Auto-Split -> Koper  │
│ 5. Live Shipments List (SPX, J&T, UPS)   │  ───►   │ Ekspedisi Koper Jamaah (JNE/J&T/SiCepat)     │
│ 6. Order Table (Paid / Pending)          │  ───►   │ Invoice DP Rp 1 Jt: PAID (Split) / Struk ATM │
│ 7. Payment Methods Donut                 │  ───►   │ Kanal Bayar: BSI VA, Mandiri, QRIS, Struk    │
│ 8. Inventory Donut & Low Stock           │  ───►   │ Distribusi 5 Pos Zero-Deficit & Stok Koper   │
│ 9. Quick Actions Floating Ribbon         │  ───►   │ Quick Action: Daftar DP, Struk, Ujroh 24/7   │
│ 10. Multi-Modal Workbenches              │  ───►   │ Zoom Struk ATM, Blind Tree HQ, Simulasi 5 Pos│
└──────────────────────────────────────────┘         └──────────────────────────────────────────────┘
```

### 2.1 Hero Metric: Total Pendaftaran DP (GMV Rp 148.000.000)
- **Komponen:** Kartu kiri atas Veylix.
- **Translasi:**
  * Metrik Utama: **Rp 148.000.000** (Akumulasi 148 Jamaah x DP Flat Rp 1.000.000).
  * Indikator Tren: `+14.2% vs bulan lalu` dengan ikon panah hijau emerald.
  * Sparkline Bar Chart: 6 batang vertikal gradasi emas yang menggambarkan laju pendaftaran jamaah per minggu.
  * 3 Sub-metrik Bawah: `148 Jamaah DP`, `98.6% Terverifikasi`, `Rp 1 Juta Flat DP`.
  * Tren Kurva Spline Ganda: Menampilkan garis lengkung emas (Realisasi DP) melampaui garis putus-putus abu-abu (Target Omset).

### 2.2 Pusat Harmoni 3D Isometrik: Ka'bah Al-Mukarramah & Umroh Logistics Hub
- **Komponen:** Kartu tengah besar Veylix Hero.
- **Translasi:**
  * **Sapaan Header:** *"Ahlan wa Sahlan, H. Ahmad Fauzi - Pusat Ekosistem Umroh Berjalan Harmonis"* dan *"Audit Kesehatan Sistem: 100% Zero-Deficit Terverifikasi"*.
  * **Ilustrasi 3D Isometrik Ka'bah Al-Mukarramah:**
    - Platform marmer putih Mataf isometrik dengan cincin lintasan tawaf melingkar.
    - Struktur kubus Ka'bah isometrik dengan Kiswah hitam bertingkat, sabuk Hizam kaligrafi emas berkilau, Pintu Babur-Rahmah emas, Hijr Ismail marmer putih, dan Maqam Ibrahim emas.
  * **Terminal Logistik Koper Umroh Anidar:**
    - Di sisi kiri Ka'bah, terintegrasi rak gudang logistik modular berisi tumpukan Koper Fiber 24", Batik Resmi Anidar, dan Kain Ihram.
    - Conveyor belt berjalan otomatis membawa koper eksklusif berlogo emas Anidar menuju area dispatch.
    - Pallet kayu dengan kardus Starter Kit siap kirim, robot forklift mini, serta tanaman pot kurma hijau khas estetika Veylix.
  * **4 Mini Metric Cards di Bagian Bawah:**
    1. *Jamaah Aktif:* **1.698** (+6%)
    2. *Mitra Syiar:* **982** (+15%)
    3. *Repeat Umroh:* **28%** (+4%)
    4. *SLA Verifikasi:* **2.8m** (-18%)

### 2.3 Pipeline Pendaftaran & Live Shipments Koper Jamaah
- **Komponen:** Kartu kanan Veylix Hero.
- **Translasi:**
  * **Pipeline Pendaftaran (5 Progress Bar):**
    1. *Pendaftaran DP Masuk:* 148 Jamaah (100% progress bar amber).
    2. *Verifikasi Lunas (VA/Struk):* 145 Jamaah (98% progress bar emerald).
    3. *Auto-Split 5 Pos Selesai:* 145 Jamaah (98% progress bar sky).
    4. *Starter Kit / Koper Terkirim:* 132 Jamaah (89% progress bar purple).
    5. *Visa Umroh Terbit:* 118 Jamaah (80% progress bar teal).
  * **Live Ekspedisi Koper Jamaah:**
    - Kartu berstatus pastel melacak pergerakan starter kit via JNE, J&T Cargo, dan SiCepat:
      * `#ANI-KPR891` (2 jam lalu) - H. Subhan (Surabaya - J&T): Badge `Diantar Kurir` (pastel-mint).
      * `#ANI-KPR890` (28 Nov) - Hj. Maryam (Bandung - SiCepat): Badge `Dalam Perjalanan` (pastel-ice).
      * `#ANI-KPR888` (27 Nov) - dr. Farhan (Medan - JNE): Badge `Resi Dicetak` (pastel-amber).
  * **Saluran Pendaftaran (Sales Channels):**
    - Website Mandiri: 42% (Rp 62,16 Juta)
    - Mitra Syiar (Agen PB): 28% (Rp 41,44 Juta)
    - Kantor Cabang / KBIHU: 20% (Rp 29,60 Juta)
    - Komunitas & B2B: 10% (Rp 14,80 Juta)

### 2.4 Grid Tabel Transaksi & Pelacakan Logistik
- **Komponen:** Layout baris atas Screenshot 1 Veylix.
- **Translasi:**
  * **Tabel DP Masuk:** Order ID (#ANI-DP9821), Nama Jamaah, Mitra Sponsor Langsung (PB), Paket Pilihan (Reguler 9H), Nominal DP (Rp 1.000.000), Status badge `PAID (Auto-Split 5 Pos)` atau `Menunggu Struk`, dan waktu transaksi. Dilengkapi fitur pencarian instan dan paginasi interaktif.
  * **Tabel Pelacakan Koper:** Nomor Resi ekspedisi, Nama Penerima, Kota Tujuan, Status Pengiriman, dan Estimasi Tiba (ETA).
  * **Sebaran Jamaah Nusantara:** Peta kepulauan Indonesia dengan proporsi regional: Jawa Timur (28%), Jawa Barat (16%), DKI Jakarta (12%), Sumatera Utara (10%), Sulawesi Selatan (8%), dan Wilayah Lainnya (26%).

### 2.5 Donut Analitik: Distribusi 5 Pos Zero-Deficit & Kanal Pembayaran
- **Komponen:** Row 2 Screenshot 1 Veylix.
- **Translasi:**
  * **Donut Chart 1: Distribusi 5 Pos Keuangan (Zero-Deficit Guarantee):**
    - Ujroh Jaringan (G1-G5): 50% – 65% (Rp 500k – Rp 650k)
    - Merchandise Starter Kit: 20% – 35% (Rp 200k – Rp 350k)
    - Tabungan Umroh Jamaah: 10% (Rp 100k)
    - Reward Pool Cadangan: 5% (Rp 50k)
    - Garansi Matematika: Total selalu terkunci di Rp 1.000.000 (100.0% Zero Deficit).
  * **Donut Chart 2: Kanal Pembayaran DP:**
    - BSI Virtual Account Otomatis: 52%
    - Mandiri / BCA Virtual Account: 22%
    - QRIS Syariah Multi-Biller: 14%
    - Transfer Bank Manual / Struk ATM: 8%
    - Kanal Lainnya: 4%
  * **Katalog Paket Umroh Favorit:** Ranking 1 Umroh Reguler 9H (Rp 28,5 Jt), Ranking 2 Ramadhan VIP 12H (Rp 38,5 Jt), Ranking 3 Syawal Berkah (Rp 26 Jt).
  * **Alert Stok Gudang Starter Kit:** Monitoring sisa fisik Koper 24" (148 pcs), Bahan Batik Resmi (42m), Kain Ihram Katun (8 set sisa), dan Buku Saku Doa (250 buku).

### 2.6 Bottom Quick Actions Ribbon
- **Komponen:** Bilah melayang horizontal di bagian bawah layar.
- **Translasi:**
  1. `+ Daftarkan DP Jamaah` (pastel-mint): Membuka form pendaftaran kilat jamaah DP Rp 1 Juta.
  2. `Audit Struk ATM` (pastel-amber): Membuka Optical Inspection Workbench untuk verifikasi struk transfer manual.
  3. `Pohon Jaringan (Blind Tree)` (pastel-lavender): Membuka visualisasi pohon multi-tier dengan filter privasi syariah.
  4. `Cairkan Ujroh 24/7` (pastel-peach): Membuka gate penarikan ujroh berbasis verifikasi Alumni Umroh.
  5. `Kirim Resi Koper` (pastel-ice): Membuka form dispatch logistik starter kit ke kurir ekspedisi.
  6. `AI Syiar Generator` (pastel-amber): Mengenerate materi syiar dan broadcast promosi WhatsApp otomatis.

---

## 3. MASTER DESIGN TOKENS (WARM CHAMPAGNE EDITION)

### 3.1 Palet Warna Utama (Color Tokens)

| Token Key | Nilai Hex | Tailwind Class Representatif | Karakteristik & Penggunaan |
|:---|:---:|:---|:---|
| `champagne-bg` | `#EFECE3` | `bg-[#EFECE3]` | Latar belakang kanvas aplikasi utama |
| `champagne-sidebar` | `#EAE4D6` | `bg-[#EAE4D6]` | Latar belakang sidebar floating detached |
| `champagne-card` | `#FBF9F4` | `bg-[#FBF9F4]` | Kartu metrik, panel tabel, dan kontainer utama |
| `champagne-border` | `#E4DEC9` | `border-[#E4DEC9]` | Garis batas kartu halus dan divider |
| `champagne-active` | `#FDE896` | `bg-[#FDE896]` | Tombol navigasi aktif, badge highlight |
| `gold-primary` | `#EAB938` | `bg-[#EAB938]` | Aksen emas Ka'bah, ikon brand, CTA utama |
| `gold-deep` | `#D97706` | `text-amber-700` | Teks judul metrik emas, status pending |
| `emerald-brand` | `#0F766E` | `bg-teal-700` | Brand sekunder syariah, status terverifikasi |
| `emerald-soft` | `#EDF7F1` | `bg-[#EDF7F1]` | Latar baris tabel pastel-mint, badge lunas |
| `ice-blue-soft` | `#EFF5FB` | `bg-[#EFF5FB]` | Latar baris tabel pastel-ice, status transit |
| `lavender-soft` | `#F4F1FA` | `bg-[#F4F1FA]` | Latar baris tabel pastel-lavender, status review |
| `peach-soft` | `#FBF2EC` | `bg-[#FBF2EC]` | Latar baris tabel pastel-peach, status ekspedisi |
| `stone-text-primary`| `#2A2824` | `text-stone-900` | Warna tipografi teks utama dan heading angka |
| `stone-text-muted` | `#78716C` | `text-stone-500` | Teks sekunder, label tabel, timestamp |

### 3.2 Tipografi & Hirarki Teks
1. **Font Primer:** `Plus Jakarta Sans`, alternatif `Inter`, `sans-serif`.
   - Proporsi *x-height* besar menjamin angka moneter tabular (`tabular-nums`) terbaca jelas tanpa distorsi alignment.
2. **Font Kaligrafi Arab (Doa & Manasik):** `Amiri`, alternatif `Scheherazade New`, `serif`.
   - Digunakan khusus pada widget Doa Tawaf & Sa'i dalam modul PWA Companion.
3. **Skala Ukuran Teks:**
   - Hero GMV Value: `text-2xl` s/d `text-3xl` (`24px` s/d `30px`, font-extrabold).
   - Card Title: `text-[15px]` (`15px`, font-bold).
   - Body & Table Text: `text-xs` (`12px`, font-medium / font-semibold).
   - Caption & Badges: `text-[10px]` s/d `text-[11px]` (`10px`–`11px`, font-bold).

### 3.3 Sistem Border Radius & Elevation (Shadows)
- **Sudut Sidebar:** `rounded-[28px]` (28px radius).
- **Sudut Kartu Utama:** `rounded-[24px]` (24px radius).
- **Sudut Floating Ribbon & Modals:** `rounded-[22px]` s/d `rounded-[24px]`.
- **Sudut Kapsul / Pill Badges:** `rounded-2xl` s/d `rounded-full` (16px–9999px).
- **Shadow Veylix Master:**
  `box-shadow: 0 4px 20px -2px rgba(120, 108, 82, 0.06), inset 0 1px 0 0 rgba(255, 255, 255, 0.9);`
- **Shadow Floating Pill:**
  `box-shadow: 0 2px 10px -1px rgba(120, 108, 82, 0.05), inset 0 1px 0 0 rgba(255, 255, 255, 0.85);`

---

## 4. WORKBENCH & MODUL INTERAKTIF SPESIFIK ANIDAR TRAVEL

Prototipe yang dibangun pada `anidar_travel_dashboard_prototype.html` menyertakan 6 mode tampilan interaktif yang dapat dialihkan secara langsung:

### 4.1 Mode 1: Executive Hero View (Screenshot 2 Veylix)
Menampilkan kartu GMV Rp 148 Juta, grafik Revenue Trend kurva ganda, ilustrasi 3D Isometrik Ka'bah & Gudang Logistik dengan conveyor belt berjalan, pipeline pendaftaran 5-tahap, live ekspedisi koper, tabel transaksi kilat, dan saluran pendaftaran.

### 4.2 Mode 2: Order & Logistic Grid (Screenshot 1 Veylix)
Menampilkan tabel pesanan DP lengkap dengan paginasi (halaman 1 & 2), tabel ekspedisi koper, peta sebaran jamaah nusantara, donut distribusi 5 pos keuangan, donut gateway pembayaran, peringatan stok starter kit, dan horizontal quick actions ribbon.

### 4.3 Mode 3: Finance Verification Workbench (Zoom Struk ATM)
Alat inspeksi optik khusus tim keuangan pusat untuk meneliti foto struk ATM transfer manual:
- Fitur *Zoom Optik*: Slider dinamis dari 100% hingga 400%.
- Fitur *Rotasi 90°*: Memutar posisi struk yang diunggah miring oleh jamaah.
- Fitur *Split-Pane Verification*: Menampilkan data input pembanding (Nominal Rp 1 Juta, Nama Pengirim, Bank Tujuan BSI, Nomor Referensi).
- Aksi Eksekusi: Tombol `Tolak Struk` atau `✓ Setujui & Auto-Split 5 Pos`.

### 4.4 Mode 4: Super Admin Genealogy Tree & Blind Tree Security
Mendemonstrasikan penerapan kebijakan syariah perlindungan jaringan:
- **Mode Super Admin HQ:** Menampilkan pohon jaringan lengkap dari GM, ME, M, KD, hingga PB dan jamaah langsung.
- **Mode Mitra Syiar (Blind Tree):** Mengaburkan struktur ke bawah untuk mencegah pembajakan agen (*anti-poaching*) dan friksi kompetisi, hanya menampilkan ringkasan saldo ujroh dan jumlah sponsor langsung.

### 4.5 Mode 5: Kalkulator Simulasi 5 Pos Zero-Deficit
Menyediakan kalkulator simulasi interaktif matematis untuk membuktikan ketiadaan defisit:
- **Model A (Upline Standar):**
  * Tabungan Umroh: Rp 100.000 (10%)
  * Merchandise Starter Kit: Rp 350.000 (35%)
  * Reward Cadangan: Rp 50.000 (5%)
  * Ujroh Jaringan (G1: 250k, G2: 100k, G3: 50k, G4: 50k, G5: 50k): Rp 500.000 (50%)
  * Total: **Rp 1.000.000 (100.0% Pas)**.
- **Model B (Executive Upgrade Upline):**
  * Tabungan Umroh: Rp 100.000 (10%)
  * Merchandise Starter Kit: Rp 200.000 (20% - disubsidi silang)
  * Reward Cadangan: Rp 50.000 (5%)
  * Ujroh Jaringan (G1: 250k, G2: 100k, G3: 100k, G4: 100k, G5: 100k): Rp 650.000 (65%)
  * Total: **Rp 1.000.000 (100.0% Pas - Zero Deficit Terjamin)**.

### 4.6 Mode 6: PWA Mobile Smartphone Simulation
Mockup smartphone interaktif yang merefleksikan tampilan aplikasi mitra & jamaah:
- Desain ramah satu tangan (*thumb-zone navigation*).
- Widget Saldo Dompet Ujroh dengan tombol tarik dana instan.
- Audio Player Doa Manasik Tawaf & Sa'i dengan teks kaligrafi Arab.
- Tombol Floating Action Button (FAB) pendaftaran DP jamaah baru.

---

## 5. PANDUAN IMPLEMENTASI FRONTEND (DEVELOPER HANDOFF)

### 5.1 Struktur Komponen HTML/CSS (Tailwind Utility)
1. **Container Luar:**
   ```html
   <div class="flex min-h-screen p-3 sm:p-4 lg:p-5 gap-4 lg:gap-5 max-w-[1780px] mx-auto bg-[#EFECE3]">
   ```
2. **Sidebar Floating Card:**
   ```html
   <aside class="w-64 rounded-[28px] border border-[#E2DAC8] bg-[#EAE4D6] shadow-veylix">
   ```
3. **Card Elevated Default:**
   ```html
   <div class="rounded-[24px] border border-[#E4DEC9] bg-[#FBF9F4] p-5 shadow-veylix">
   ```
4. **Active Nav Button:**
   ```html
   <button class="rounded-xl bg-gradient-to-r from-[#FDE996] to-[#FAF0C8] px-3 py-2 text-[13px] font-bold text-stone-900 border border-amber-300/50">
   ```
5. **Pastel Table Rows:**
   ```html
   <div class="pastel-mint grid grid-cols-12 items-center rounded-xl px-3 py-2.5 text-xs">
   ```

### 5.2 Standar QA & Verifikasi Akseptasi Desain
- [x] Canvas background warna warm cream champagne (`#EFECE3`).
- [x] Sidebar melayang (*floating detached card*) dengan radius 28px.
- [x] Top header berbentuk pil kapsul dengan search bar shortcut `⌘ K`.
- [x] Kartu Total DP (GMV Rp 148 Juta) dengan sparkline bar emas dan tren kurva spline ganda.
- [x] Ilustrasi 3D Isometrik Ka'bah & Umroh Logistics Hub dengan animasi conveyor belt.
- [x] Pipeline pendaftaran 5-status dan live tracking pengiriman koper jamaah.
- [x] Tabel pesanan dan pengiriman dengan highlight baris pastel multi-warna.
- [x] Donut chart distribusi 5 pos (zero-deficit) dan metode pembayaran.
- [x] Ribbon bawah Quick Actions melayang horizontal.
- [x] Pengalih interaktif 6 mode tampilan berfungsi responsif di desktop maupun mobile.

---
*Dokumen ini merupakan standar resmi arsitektur antarmuka pengguna (UI/UX) Anidar Travel Smart Ecosystem.*
