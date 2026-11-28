# PowerShell Script to Generate DOCX for Anidar Travel Roadmap & Timeline
$ErrorActionPreference = "Stop"

$docxPath = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\ROADMAP_DAN_TIMELINE_PENGEMBANGAN_ANIDAR_TRAVEL.docx"
if (Test-Path $docxPath) {
    Remove-Item $docxPath -Force
}

$word = New-Object -ComObject Word.Application
$word.Visible = $false
$word.DisplayAlerts = 0

try {
    $doc = $word.Documents.Add()
    $selection = $word.Selection

    # Page Setup - A4, Normal Margins (2.5 cm)
    $doc.PageSetup.PaperSize = 7 # wdPaperA4
    $doc.PageSetup.TopMargin = 70.85
    $doc.PageSetup.BottomMargin = 70.85
    $doc.PageSetup.LeftMargin = 70.85
    $doc.PageSetup.RightMargin = 70.85

    # Helper Colors (BGR format for Word COM)
    # Primary Navy: #1B365D -> BGR: 0x5D361B (6108699)
    # Secondary Gold/Teal: #0D5C75 -> BGR: 0x755C0D
    # Header Blue: #1E3A8A -> BGR: 0x8A3A1E
    # Shading Light Gray: #F3F4F6 -> BGR: 0xF6F4F3
    # Shading Light Blue: #EFF6FF -> BGR: 0xFFF6EF
    # Shading Light Green: #F0FDF4 -> BGR: 0xF4FDF0
    # Gold Accent: #D97706 -> BGR: 0x0677D9
    
    $colorNavy = 6108699
    $colorBlue = 9058846
    $colorGold = 423897
    $colorDarkText = 2171169 # #212121
    $colorLightGray = 16184563
    $colorLightBlue = 16774895
    $colorLightGreen = 16055792

    # --- KOP SURAT RESMI ---
    $selection.ParagraphFormat.Alignment = 1 # Center
    $selection.Font.Name = "Segoe UI"
    $selection.Font.Size = 15
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorNavy
    $selection.TypeText("ANIDAR TRAVEL SMART ECOSYSTEM`n")

    $selection.Font.Size = 11
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorGold
    $selection.TypeText("PT. ANIDAR BERKAH UTAMA - DIVISI TEKNOLOGI & SISTEM INFORMASI`n")

    $selection.Font.Size = 9
    $selection.Font.Bold = $false
    $selection.Font.Color = 5526612 # Gray
    $selection.TypeText("Jl. Terusan I Gusti Ngurah Rai, Jakarta Timur | Email: it-support@anidartravel.com | Web: www.anidartravel.com`n")

    # Garis Horizontal Pembatas Kop
    $selection.ParagraphFormat.Borders.Item(-3).LineStyle = 1 # wdBorderBottom
    $selection.ParagraphFormat.Borders.Item(-3).LineWidth = 18 # 2.25 pt
    $selection.ParagraphFormat.Borders.Item(-3).Color = $colorNavy
    $selection.TypeParagraph()
    $selection.ParagraphFormat.Borders.Item(-3).LineStyle = 0 # reset border
    $selection.ParagraphFormat.SpaceAfter = 12

    # --- JUDUL DOKUMEN ---
    $selection.ParagraphFormat.Alignment = 1 # Center
    $selection.Font.Name = "Segoe UI"
    $selection.Font.Size = 18
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorNavy
    $selection.TypeText("MASTER ROADMAP & TIMELINE PENGEMBANGAN SISTEM`n")

    $selection.Font.Size = 12
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorGold
    $selection.TypeText("Panduan Eksekusi Teknis Step-by-Step, Dependensi Arsitektur, & Roadmap 12 Minggu (6 Sprint)`n`n")

    # --- METADATA BOX (Callout / Info Table) ---
    $selection.ParagraphFormat.Alignment = 0 # Left
    $tableMeta = $doc.Tables.Add($selection.Range, 4, 2)
    $tableMeta.Borders.Enable = 1
    $tableMeta.Borders.OutsideLineStyle = 1
    $tableMeta.Borders.OutsideLineWidth = 8
    $tableMeta.Borders.OutsideColor = $colorNavy
    $tableMeta.Borders.InsideLineStyle = 0
    $tableMeta.Shading.BackgroundPatternColor = $colorLightBlue
    $tableMeta.Rows.LeftIndent = 0

    $metaData = @(
        @("Nomor Dokumen:", "RDM-001/ANIDAR-TECH/XI/2026"),
        @("Versi & Tanggal:", "Versi 1.0.0 (Production Release Target) | 24 November 2026"),
        @("Disusun Oleh:", "Senior Technical Project Manager & Lead Solutions Architect"),
        @("Ditujukan Kepada:", "Dewan Direksi, Manajemen Operasional, & Tim Engineering Anidar Travel")
    )

    for ($r = 1; $r -le 4; $r++) {
        $cell1 = $tableMeta.Cell($r, 1)
        $cell1.Range.Font.Name = "Segoe UI"
        $cell1.Range.Font.Size = 9.5
        $cell1.Range.Font.Bold = $true
        $cell1.Range.Font.Color = $colorNavy
        $cell1.Range.Text = $metaData[$r-1][0]
        $cell1.Width = 140

        $cell2 = $tableMeta.Cell($r, 2)
        $cell2.Range.Font.Name = "Segoe UI"
        $cell2.Range.Font.Size = 9.5
        $cell2.Range.Font.Bold = $false
        $cell2.Range.Font.Color = $colorDarkText
        $cell2.Range.Text = $metaData[$r-1][1]
        $cell2.Width = 340
    }
    
    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    # Helper function to write Section Headings
    function Add-Heading1($title) {
        $selection.TypeParagraph()
        $selection.ParagraphFormat.Alignment = 0
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 14
        $selection.Font.Bold = $true
        $selection.Font.Color = $colorNavy
        $selection.ParagraphFormat.SpaceBefore = 14
        $selection.ParagraphFormat.SpaceAfter = 6
        $selection.TypeText($title + "`n")
    }

    function Add-Heading2($title) {
        $selection.ParagraphFormat.Alignment = 0
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 11.5
        $selection.Font.Bold = $true
        $selection.Font.Color = $colorBlue
        $selection.ParagraphFormat.SpaceBefore = 10
        $selection.ParagraphFormat.SpaceAfter = 4
        $selection.TypeText($title + "`n")
    }

    function Add-Heading3($title) {
        $selection.ParagraphFormat.Alignment = 0
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 10.5
        $selection.Font.Bold = $true
        $selection.Font.Color = $colorGold
        $selection.ParagraphFormat.SpaceBefore = 6
        $selection.ParagraphFormat.SpaceAfter = 3
        $selection.TypeText($title + "`n")
    }

    function Add-Paragraph($text) {
        $selection.ParagraphFormat.Alignment = 3 # Justify
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 9.5
        $selection.Font.Bold = $false
        $selection.Font.Color = $colorDarkText
        $selection.ParagraphFormat.SpaceBefore = 0
        $selection.ParagraphFormat.SpaceAfter = 5
        $selection.ParagraphFormat.LineSpacingRule = 0 # single / 1.15
        $selection.TypeText($text + "`n")
    }

    function Add-Bullet($text) {
        $selection.ParagraphFormat.Alignment = 3
        $selection.ParagraphFormat.LeftIndent = 18
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 9.5
        $selection.Font.Bold = $false
        $selection.Font.Color = $colorDarkText
        $selection.ParagraphFormat.SpaceAfter = 3
        $selection.TypeText([char]0x2022 + " " + $text + "`n")
        $selection.ParagraphFormat.LeftIndent = 0
    }

    function Add-Callout($title, $text, $bgColor, $borderColor) {
        $tbl = $doc.Tables.Add($selection.Range, 1, 1)
        $tbl.Borders.Enable = 1
        $tbl.Borders.OutsideLineStyle = 1
        $tbl.Borders.OutsideLineWidth = 8
        $cell = $tbl.Cell(1, 1)
        $cell.Shading.BackgroundPatternColor = $bgColor
        $cell.TopPadding = 6
        $cell.BottomPadding = 6
        $cell.LeftPadding = 12
        $cell.RightPadding = 12
        
        $p = $cell.Range
        $p.Font.Name = "Segoe UI"
        $p.Font.Size = 9.5
        $p.Font.Bold = $true
        $p.Font.Color = $borderColor
        $p.Text = $title + "`r`n" + $text
        
        $null = $selection.EndKey(6)
        $selection.TypeParagraph()
        $selection.ParagraphFormat.SpaceAfter = 6
    }

    # --- SECTION 1 ---
    Add-Heading1("1. RINGKASAN EKSEKUTIF ARSITEKTUR & STRATEGI EKSEKUSI")
    Add-Paragraph("Pengembangan sistem Anidar Travel Smart Ecosystem adalah proyek rekayasa perangkat lunak berskala enterprise yang mengintegrasikan aspek finansial multi-tier syariah yang sensitif, transaksi pembayaran massal real-time, perlindungan privasi jaringan keagenan (Blind Tree Policy), serta fungsionalitas pendamping ibadah jamaah secara offline di Tanah Suci.")
    Add-Paragraph("Karakteristik utama dari platform ini adalah 'High Financial Integrity & Zero Fault Tolerance'. Kesalahan hitung pada pembagian dana Down Payment (DP) Rp 1.000.000 ke dalam 5 pos keuangan atau kegagalan proteksi concurrency saat penarikan saldo ujroh (disbursement) dapat menimbulkan kerugian finansial langsung bagi perusahaan. Oleh karena itu, urutan pengembangan (Execution Step-by-Step) tidak boleh dilakukan secara acak atau sekadar mendahulukan tampilan visual (UI-first), melainkan wajib mengikuti metodologi Domain-Driven & Data-First Engineering.")
    
    $calloutText = "1. Data-First & ACID Guarantee: Menempatkan integritas basis data di atas segalanya.`n2. Mathematical Proof of Zero-Deficit: Setiap mutasi rupiah wajib terbukti seimbang.`n3. Layered Security & Concurrency Guard: Proteksi ganda terhadap penarikan dana simultan.`n4. Offline-First Capability: Reliabilitas mutlak saat jamaah berada di depan Ka'bah."
    Add-Callout "PRINSIP UTAMA PENGEMBANGAN:" $calloutText $colorLightBlue $colorNavy

    # --- SECTION 2 ---
    Add-Heading1("2. RASIONALISASI LOGIS TAHAPAN PENGEMBANGAN (STEP-BY-STEP EXECUTION)")
    Add-Paragraph("Berikut adalah analisis dependensi teknis mengapa arsitektur sistem Anidar Travel harus dibangun secara bertahap mulai dari Tahap 1 hingga Tahap 9:")

    # Tahap 1
    Add-Heading2("Tahap 1: Persiapan Environment & Skema Database PostgreSQL 16+ (DDL & Migrations)")
    Add-Paragraph("Mengapa Harus Dimulai dari Sini? Database adalah jangkar kebenaran (single source of truth) seluruh ekosistem. Sistem Anidar mengelola struktur kemitraan hierarkis pohon jaringan (graph/tree hierarchy), double-entry bookkeeping ledger untuk 5 pos keuangan, serta relasi transaksi pendaftaran jamaah.")
    Add-Bullet("Penyiapan PostgreSQL 16+ dengan konfigurasi ACID ketat dan ekstensi pgcrypto serta uuid-ossp.")
    Add-Bullet("Implementasi tipe data finansial BIGINT (satuan Rupiah penuh) untuk meniadakan risiko floating-point rounding error.")
    Add-Bullet("Pemodelan skema relasional: users, agents, roles, packages, wallets, wallet_mutations, financial_ledgers, dan disbursements.")
    Add-Bullet("Penyusunan B-Tree Index pada kolom pencarian unik dan perancangan Recursive Common Table Expressions (CTE) untuk traversal pohon upline.")

    # Tahap 2
    Add-Heading2("Tahap 2: Backend Core Golang Clean Architecture, JWT Authentication, & RBAC Guard")
    Add-Paragraph("Mengapa Menjadi Langkah Kedua? Setelah wadah data siap, dibutuhkan mesin komputasi berkinerja tinggi, berorientasi konkurensi aman (thread-safe), dan berstruktur modular. Golang dengan Clean Architecture memisahkan secara tegas antara Domain Logic, Use Cases, Repository, dan Delivery Handler.")
    Add-Bullet("Penyiapan kerangka kerja Clean Architecture: domain, usecase, repository/postgres, dan delivery/http (Gin framework).")
    Add-Bullet("Autentikasi Modern Dual-Token: Access Token JWT (15-30 menit) dan Rotating Refresh Token terenkripsi.")
    Add-Bullet("Pengamanan kredensial menggunakan algoritma Argon2id hashing.")
    Add-Bullet("RBAC Guard Middleware yang memvalidasi otorisasi 5 persona: Super Admin, Finance Admin, Logistics Admin, Mitra/Pensyiar, dan Jamaah Mandiri.")

    # Tahap 3
    Add-Heading2("Tahap 3: Core Commission Engine (Model B & Model A, Zero-Deficit 5-Pos, Dynamic Merchandise Deduction)")
    Add-Paragraph("Mengapa Menjadi Jantung Finansial yang Wajib Divalidasi Awal? Bisnis travel berbasis kemitraan hancur apabila terjadi over-payout. Logika bisnis Anidar memiliki aturan unik: komisi Model A (jenjang karir) mensubsidi silang anggaran merchandise pada Model B dengan tetap menjaga total pengeluaran tepat Rp 1.000.000.")
    Add-Bullet("Kodifikasi formula matematis pembagian dana DP Rp 1.000.000:")
    Add-Bullet("Pos 1: Tabungan Umroh Jamaah = Rp 100.000 (Fixed, terkunci di dompet tabungan).")
    Add-Bullet("Pos 2: Merchandise Starter Kit = Rp 350.000 - (Rp 50.000 x N_upgrade) (Dinamis).")
    Add-Bullet("Pos 3: Cadangan Reward Pool = Rp 50.000 (Fixed).")
    Add-Bullet("Pos 4: Ujroh Sponsor Langsung (G1) = Rp 250.000 (Fixed).")
    Add-Bullet("Pos 5: Royalti Jaringan G2 = Rp 100.000, G3-G5 = masing-masing Rp 50.000 (naik Rp 100.000 jika KD/M/ME/GM).")
    Add-Bullet("Penyusunan 100+ automated unit tests untuk membuktikan Zero-Deficit dalam seluruh kombinasi upgrade upline.")

    # Tahap 4
    Add-Heading2("Tahap 4: Hybrid Payment Gateway (VA BSI/BCA/Mandiri + QRIS Dinamis) & Fallback Struk ATM Manual")
    Add-Paragraph("Mengapa Dibangun Setelah Commission Engine? Payment Gateway bertindak sebagai pemicu (trigger) eksekusi komisi. Ketika gateway menyatakan 'PAID', event trigger langsung memanggil Commission Engine yang telah teruji pada Tahap 3.")
    Add-Bullet("Integrasi API Payment Gateway resmi (Midtrans/Xendit) untuk VA BSI, BCA, Mandiri, BRI, BNI dan Dynamic QRIS.")
    Add-Bullet("Verifikasi Signature Token (HMAC-SHA512) dan mekanisme Idempotency Key pada Webhook Receiver untuk mencegah transaksi ganda.")
    Add-Bullet("Jalur Cadangan Transfer Manual: upload foto bukti transfer ATM fisik/mobile banking ke Cloud S3.")
    Add-Bullet("Antarmuka verifikasi Finance Admin dilengkapi fitur High-Resolution Zoom Pan.")

    # Tahap 5
    Add-Heading2("Tahap 5: Automated Disbursement API (24/7 Payouts) dengan Row-Level Lock & Gate Validasi Badge Ka'bah Emas")
    Add-Paragraph("Mengapa Memerlukan Row-Level Lock Khusus? Fitur penarikan uang otomatis ke rekening bank mitra adalah target utama eksploitasi peretas (misalnya race condition / double spending dengan mengirim request penarikan simultan dalam milidetik yang sama).")
    Add-Bullet("Penerapan Database Row-Level Locking: SELECT balance FROM wallets WHERE agent_id = ? FOR UPDATE.")
    Add-Bullet("Implementasi Gate Validasi Syariah: pengecekan flag boolean is_alumni_umroh.")
    Add-Bullet("Jika non-alumni: penarikan tunai ditolak HTTP 403 (hanya dapat dialihkan untuk memotong tagihan paket umroh pribadi).")
    Add-Bullet("Jika alumni umroh (Badge Ka'bah Emas): instruksi payout instan 5-15 detik dieksekusi ke >140 bank nasional.")

    # Tahap 6
    Add-Heading2("Tahap 6: Dual-Channel Notification Service (WhatsApp Gateway & Transactional Email)")
    Add-Paragraph("Mengapa Diletakkan Setelah Jalur Pembayaran & Payout? Notifikasi berperan menyampaikan status setiap transaksi finansial kepada pengguna secara real-time. Jika mesin finansial belum stabil, notifikasi yang dikirimkan berisiko salah atau membingungkan mitra.")
    Add-Bullet("WhatsApp Business Gateway API: OTP pendaftaran, tagihan invoice VA, real-time alert komisi ujroh, dan konfirmasi pencairan bank.")
    Add-Bullet("Transactional Email: surat tanda terima resmi dan lampiran PDF Akad Wakalah bil Ujrah.")
    Add-Bullet("Asynchronous Worker Pool: pengiriman pesan via background queue agar latensi respons API utama tetap di bawah 100 ms.")

    # Tahap 7
    Add-Heading2("Tahap 7: Frontend React 19 Mobile-First PWA (Member & Admin Dashboards, Blind Tree Policy)")
    Add-Paragraph("Mengapa Baru Dibangun Setelah Seluruh Backend API Matang? Membangun antarmuka di atas API backend yang sudah stabil, terdokumentasi (OpenAPI/Swagger), dan teruji akan melipatgandakan kecepatan pengerjaan serta mengeliminasi kerja ulang (rework).")
    Add-Bullet("Member / Pensyiar Portal: Saldo Ujroh, Saldo Tabungan, Link Referral, QR Code Syiar, dan Tombol Tarik Dana Dinamis.")
    Add-Bullet("Pemberlakuan Mutlak Blind Tree Policy: Kode frontend member sama sekali tidak memuat modul bagan pohon downline guna mencegah pembajakan agen.")
    Add-Bullet("Super Admin Dashboard: Visualisasi pohon jaringan hierarki (Interactive Genealogy Tree), master paket, dan approval alumni umroh.")
    Add-Bullet("Finance Admin Dashboard: Verifikasi struk ATM zoom-pan dan rekonsiliasi arus kas 5 pos.")
    Add-Bullet("Logistics Admin Dashboard: Pengelolaan starter kit dan input resi ekspedisi.")

    # Tahap 8
    Add-Heading2("Tahap 8: AI OCR Paspor (MRZ Parser), AI OCR Struk ATM, & Offline Voice Manasik PWA (Service Worker)")
    Add-Paragraph("Mengapa Menjadi Fitur Lanjutan? Fitur kecerdasan buatan (AI) dan offline engine adalah keunggulan pembeda (competitive advantage) yang membutuhkan alur pendaftaran dasar yang telah berfungsi prima.")
    Add-Bullet("AI OCR Paspor: Ekstraksi MRZ standar ICAO Doc 9303 (Nomor Paspor, Nama, Tanggal Lahir, Kedaluwarsa) dalam < 2 detik.")
    Add-Bullet("AI OCR Struk ATM: Deteksi nominal, tanggal, dan nama bank dari gambar struk fisik.")
    Add-Bullet("PWA Offline Engine: Service Worker pre-caching audio doa suara ustadz asli Anidar ke perangkat.")
    Add-Bullet("Web Speech API: Pengenalan perintah suara doa yang beroperasi 100% offline di Masjidil Haram tanpa sinyal.")

    # Tahap 9
    Add-Heading2("Tahap 9: End-to-End Testing (UAT Finansial, Stress Testing, Security Penetration) & Production Deployment Satu Pintu")
    Add-Paragraph("Mengapa Menjadi Penutup Sebelum Go-Live? Platform pengelola dana umat bernilai miliaran rupiah tidak boleh dirilis ke publik tanpa proses audit ketahanan, verifikasi matematika keuangan, dan uji penetrasi keamanan siber.")
    Add-Bullet("UAT Finansial Ekstensif: Simulasi 1.000 transaksi serentak membuktikan neraca 5 pos zero-deficit.")
    Add-Bullet("Stress Testing (k6/Locust): Beban puncak 5.000 VU simultan membuktikan ketahanan row-level lock.")
    Add-Bullet("Security Penetration Testing: Bebas kerentanan OWASP Top 10 (SQLi, XSS, IDOR).")
    Add-Bullet("Production Deployment Satu Pintu: Linux VPS, Docker, Nginx SSL TLS 1.3, Firewall Hardening, Auto-Backup S3 harian, dan monitoring 24/7.")

    # --- SECTION 3: MASTER ROADMAP TIMELINE ---
    Add-Heading1("3. MASTER TIMELINE PENGEMBANGAN (ROADMAP 12 MINGGU / 6 SPRINT)")
    Add-Paragraph("Pengembangan dilaksanakan menggunakan metodologi Agile Scrum dalam 6 Sprint berdurasi masing-masing 2 minggu (total 12 minggu):")

    # Table Timeline
    $tableTimeline = $doc.Tables.Add($selection.Range, 13, 5)
    $tableTimeline.Borders.Enable = 1
    $tableTimeline.Borders.OutsideLineStyle = 1
    $tableTimeline.Borders.OutsideLineWidth = 8
    $tableTimeline.Borders.OutsideColor = $colorNavy
    $tableTimeline.Borders.InsideLineStyle = 1
    $tableTimeline.Borders.InsideLineWidth = 4
    $tableTimeline.Borders.InsideColor = $colorLightGray

    # Header Row
    $headersTimeline = @("Sprint", "Minggu", "Fokus Utama Modul", "Aktivitas Engineering Spesifik", "PIC / Owner")
    for ($c = 1; $c -le 5; $c++) {
        $cell = $tableTimeline.Cell(1, $c)
        $cell.Shading.BackgroundPatternColor = $colorNavy
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = 16777215 # White
        $cell.Range.Text = $headersTimeline[$c-1]
    }
    $tableTimeline.Rows.Item(1).HeadingFormat = -1

    $timelineRows = @(
        @("Sprint 1", "W1", "Environment Setup & DB PostgreSQL", "Inisialisasi repo, Docker dev, DDL PostgreSQL 16+, Indexing, dan migrasi tabel inti.", "Lead DB Architect"),
        @("Sprint 1", "W2", "Backend Clean Architecture & Auth", "Implementasi Clean Arch Golang 1.22+, Gin, Argon2id, dual-token JWT, RBAC Guard.", "Lead Backend Dev"),
        @("Sprint 2", "W3", "Core Commission Engine & CTE", "Logika Model B & A, Recursive CTE upline traversal, Dynamic Merchandise formula.", "FinTech Specialist"),
        @("Sprint 2", "W4", "Double-Entry Ledger & Testing", "Mutasi saldo berpasangan, 100+ automated test suite zero-deficit finansial Rp 1.000.000.", "Senior QA Engineer"),
        @("Sprint 3", "W5", "Payment Gateway & Webhook", "Integrasi VA (BSI, BCA, Mandiri) & QRIS Midtrans/Xendit, verifikasi HMAC, Idempotency.", "Senior Backend Dev"),
        @("Sprint 3", "W6", "Fallback Struk ATM & Notifikasi", "Upload bukti transfer S3, verifikasi Finance, WhatsApp Business Gateway & Email SMTP.", "Backend / Integrator"),
        @("Sprint 4", "W7", "Automated Disbursement API", "Integrasi Payout 24/7, Row-Level Lock (FOR UPDATE), gate validasi Badge Ka'bah Emas.", "Senior Backend Dev"),
        @("Sprint 4", "W8", "Frontend React 19 Mobile PWA", "Setup React 19, Tailwind, Zustand, Dashboard Pensyiar Mobile, penegakan Blind Tree.", "Lead Frontend Dev"),
        @("Sprint 5", "W9", "Admin Multi-Role Dashboards", "Super Admin Genealogy Tree, Finance Zoom-Pan Struk ATM, Logistics Resi Starter Kit.", "Frontend Engineer"),
        @("Sprint 5", "W10", "AI OCR & Offline Voice Manasik", "MRZ Parser paspor, AI OCR struk ATM, Service Worker cache audio doa & Web Speech.", "Fullstack / AI Lead"),
        @("Sprint 6", "W11", "Security Audit & Stress Testing", "Stress testing (k6) payout serentak, penetration testing OWASP, simulasi UAT finansial.", "Lead QA / DevOps"),
        @("Sprint 6", "W12", "Production Go-Live Satu Pintu", "Deployment VPS Cloud terpadu, SSL TLS 1.3, auto-backup S3, monitoring 24/7, pelatihan.", "Project Manager")
    )

    $colWidthsTL = @(55, 45, 120, 200, 75)
    for ($r = 2; $r -le 13; $r++) {
        $rowIdx = $r - 2
        for ($c = 1; $c -le 5; $c++) {
            $cell = $tableTimeline.Cell($r, $c)
            $cell.Range.Font.Name = "Segoe UI"
            $cell.Range.Font.Size = 8.5
            $cell.Range.Font.Color = $colorDarkText
            $cell.Range.Text = $timelineRows[$rowIdx][$c-1]
            if ($r % 2 -eq 1) {
                $cell.Shading.BackgroundPatternColor = $colorLightGray
            }
        }
    }

    # Set Column Widths
    for ($r = 1; $r -le 13; $r++) {
        for ($c = 1; $c -le 5; $c++) {
            $tableTimeline.Cell($r, $c).Width = $colWidthsTL[$c-1]
        }
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    # --- SECTION 4: DELIVERABLES PER SPRINT ---
    Add-Heading2("Deliverables Konkret di Setiap Akhir Sprint")
    Add-Paragraph("1. Deliverable Sprint 1 (Minggu 2): Skema database PostgreSQL 16+ ternormalisasi, migrasi data teruji, dan API Auth Golang (JWT & RBAC 5 role).")
    Add-Paragraph("2. Deliverable Sprint 2 (Minggu 4): Core Commission Engine mandiri yang lulus 100% automated unit tests formula Zero-Deficit Rp 1.000.000 pada seluruh permutasi jenjang karir.")
    Add-Paragraph("3. Deliverable Sprint 3 (Minggu 6): Jalur pembayaran otomatis VA BSI/BCA/Mandiri & QRIS aktif, Webhook Idempotency kebal replay attack, dan WhatsApp Gateway terhubung.")
    Add-Paragraph("4. Deliverable Sprint 4 (Minggu 8): Modul penarikan otomatis 24/7 teruji anti-race condition dengan Row-Level Lock, gate validasi Ka'bah Emas aktif, dan Frontend PWA Member versi Alpha.")
    Add-Paragraph("5. Deliverable Sprint 5 (Minggu 10): Tiga portal admin terpisah (Super Admin Genealogy Tree, Finance Zoom Struk, Logistics Resi), AI OCR Paspor MRZ (< 2 detik), dan Audio Doa Manasik 100% offline di HP.")
    Add-Paragraph("6. Deliverable Sprint 6 (Minggu 12): Laporan resmi UAT Finansial & Penetration Testing bertanda tangan, infrastruktur server produksi satu pintu aktif, auto-backup harian S3, dan sistem resmi Go-Live.")

    # --- SECTION 5: CRITICAL PATH & DEPENDENCIES ---
    Add-Heading1("4. ANALISIS JALUR KRITIS (CRITICAL PATH METHOD - CPM) & DEPENDENSI")
    Add-Paragraph("Jalur Kritis (Critical Path) adalah rangkaian tahapan yang tidak memiliki kelonggaran waktu (zero float). Keterlambatan pada komponen ini dipastikan menunda peluncuran sistem secara keseluruhan:")
    Add-Paragraph("CRITICAL PATH URUTAN INTI: Tahap 1 (DB Schema) -> Tahap 2 (Backend Auth) -> Tahap 3 (Commission Engine) -> Tahap 4 (Payment Gateway) -> Tahap 5 (Disbursement API) -> Tahap 7 (Frontend PWA) -> Tahap 9 (Testing & Go-Live).")

    # Table Dependencies
    $tableDep = $doc.Tables.Add($selection.Range, 11, 4)
    $tableDep.Borders.Enable = 1
    $tableDep.Borders.OutsideLineStyle = 1
    $tableDep.Borders.OutsideLineWidth = 8
    $tableDep.Borders.OutsideColor = $colorNavy
    $tableDep.Borders.InsideLineStyle = 1
    $tableDep.Borders.InsideLineWidth = 4
    $tableDep.Borders.InsideColor = $colorLightGray

    $headersDep = @("ID", "Modul Pekerjaan", "Prasyarat Dependensi", "Tingkat Kritis & Dampak")
    for ($c = 1; $c -le 4; $c++) {
        $cell = $tableDep.Cell(1, $c)
        $cell.Shading.BackgroundPatternColor = $colorNavy
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = 16777215
        $cell.Range.Text = $headersDep[$c-1]
    }
    $tableDep.Rows.Item(1).HeadingFormat = -1

    $depRows = @(
        @("M1", "Environment & DB Schema PostgreSQL", "Tidak Ada (Fondasi Inisial)", "KRITIS: Menghentikan seluruh pengerjaan modul."),
        @("M2", "Backend Clean Arch & RBAC Guard", "M1 (Database Schema)", "KRITIS: Seluruh API backend bergantung pada autentikasi."),
        @("M3", "Core Commission Engine & Ledgers", "M1, M2", "KRITIS: Alur bisnis pembagian komisi terhambat."),
        @("M4", "Payment Gateway & Webhook Callback", "M1, M2, M3", "KRITIS: Pendaftaran berbayar tidak dapat diproses."),
        @("M5", "Automated Disbursement & Lock", "M1, M2, M3, M4", "KRITIS: Pengujian pencairan dana tertahan; risiko fatal."),
        @("M6", "Dual-Channel Notification (WA/Email)", "M2, M4", "Non-Kritis: Dapat dikerjakan secara paralel asinkron."),
        @("M7", "Frontend React 19 PWA & Dashboards", "M2, M3, M4, M5", "KRITIS: Antarmuka utama mitra dan staf tidak tersedia."),
        @("M8", "AI OCR Paspor/Struk & Voice Offline", "M1, M7", "Non-Kritis: Fitur nilai tambah progresif (add-on)."),
        @("M9", "Stress Testing, UAT, & Security Audit", "M1 s/d M8", "KRITIS: Menentukan kelayakan rilis dan sertifikasi aman."),
        @("M10", "Production Go-Live Satu Pintu", "M9", "KRITIS: Peluncuran sistem resmi ke publik.")
    )

    $colWidthsDep = @(35, 150, 130, 180)
    for ($r = 2; $r -le 11; $r++) {
        $rowIdx = $r - 2
        for ($c = 1; $c -le 4; $c++) {
            $cell = $tableDep.Cell($r, $c)
            $cell.Range.Font.Name = "Segoe UI"
            $cell.Range.Font.Size = 8.5
            $cell.Range.Font.Color = $colorDarkText
            $cell.Range.Text = $depRows[$rowIdx][$c-1]
            if ($r % 2 -eq 1) {
                $cell.Shading.BackgroundPatternColor = $colorLightGray
            }
        }
    }

    for ($r = 1; $r -le 11; $r++) {
        for ($c = 1; $c -le 4; $c++) {
            $tableDep.Cell($r, $c).Width = $colWidthsDep[$c-1]
        }
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    # --- SECTION 6: DEFINITION OF DONE ---
    Add-Heading1("5. DEFINITION OF DONE (DoD) TIAP FASE PENGEMBANGAN")
    Add-Paragraph("Standar ketat pengujian kualitas sebelum sebuah modul dinyatakan lulus ke tahap berikutnya:")
    Add-Bullet("DoD Database & Backend: Skema 3NF ternormalisasi, tipe data uang BIGINT, indeks B-Tree optimal, migrasi lolos uji up/down, dual-token JWT aktif, dan RBAC memblokir akses lintas role.")
    Add-Bullet("DoD Commission Engine: Traversal 5 level upline < 15 ms, formula subsidi merchandise dinamis terbukti matematis, 100+ automated unit tests zero-deficit 100% pass, ledger balance berpasangan.")
    Add-Bullet("DoD Payment & Disbursement: Signature HMAC-SHA512 valid, Idempotency Key menolak replay request, SELECT ... FOR UPDATE mengunci baris saldo dompet, uji race condition lulus 100%, gate Badge Ka'bah Emas mengunci non-alumni.")
    Add-Bullet("DoD Notifikasi & Frontend: Pesan WhatsApp terkirim < 5 detik, skor Lighthouse PWA > 90, installable di Android/iOS, dan Blind Tree Policy 100% memblokir pohon jaringan di portal member.")
    Add-Bullet("DoD AI & Offline: AI OCR Paspor MRZ akurasi > 98%, AI OCR Struk mendeteksi nominal/tanggal, Service Worker cache audio ustadz asli, dan Voice Manasik berjalan offline dalam mode pesawat.")
    Add-Bullet("DoD Testing & Deployment: Bebas celah OWASP Top 10, lolos stress test 2.000 req/s latensi P99 < 300 ms, auto-backup S3 harian terverifikasi restore, dan Berita Acara UAT disahkan direksi.")

    # --- SECTION 7: RISK MANAGEMENT ---
    Add-Heading1("6. MANAJEMEN RISIKO TEKNIS & MATRIKS MITIGASI")
    Add-Paragraph("Identifikasi risiko teknis potensial beserta mitigasi arsitektur proaktif yang disiapkan oleh Tim Solutions Architect:")

    # Table Risk
    $tableRisk = $doc.Tables.Add($selection.Range, 7, 5)
    $tableRisk.Borders.Enable = 1
    $tableRisk.Borders.OutsideLineStyle = 1
    $tableRisk.Borders.OutsideLineWidth = 8
    $tableRisk.Borders.OutsideColor = $colorNavy
    $tableRisk.Borders.InsideLineStyle = 1
    $tableRisk.Borders.InsideLineWidth = 4
    $tableRisk.Borders.InsideColor = $colorLightGray

    $headersRisk = @("Kategori", "Deskripsi Potensi Masalah", "Prob.", "Dampak", "Strategi Mitigasi Teruji")
    for ($c = 1; $c -le 5; $c++) {
        $cell = $tableRisk.Cell(1, $c)
        $cell.Shading.BackgroundPatternColor = $colorNavy
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = 16777215
        $cell.Range.Text = $headersRisk[$c-1]
    }
    $tableRisk.Rows.Item(1).HeadingFormat = -1

    $riskRows = @(
        @("Finansial & Concurrency", "Race Condition Payout: Tombol tarik saldo ditekan berkali-kali secara simultan.", "Sedang", "Kritis", "Database Row-Level Lock (FOR UPDATE) pada isolasi SERIALIZABLE. Request kedua wajib antre."),
        @("Kemitraan & Etika", "Agent Poaching: Leader melihat struktur pohon jaringan dan membajak downline.", "Tinggi", "Tinggi", "Blind Tree Policy absolut: pohon jaringan 100% ditiadakan di sisi mitra, hanya ada di Super Admin."),
        @("Integrasi Gateway", "Downtime Payment Gateway / Webhook Timeout saat jam transaksi sibuk.", "Sedang", "Tinggi", "Jalur cadangan Upload Bukti Struk ATM Manual + antrean verifikasi Finance & job polling berkala."),
        @("Infrastruktur Ibadah", "Hilang Sinyal di Depan Ka'bah: Jamaah tidak dapat memutar audio doa di Masjidil Haram.", "Sgt Tinggi", "Tinggi", "Arsitektur Offline-First PWA via Service Worker (Cache Storage). Audio ustadz asli di-cache di hotel."),
        @("Integritas Data", "Pendaftaran Akun Bodong / Kloning NIK untuk memanipulasi Model A.", "Sedang", "Tinggi", "Unique Constraint pada NIK, audit OCR KTP/Paspor, dan verifikasi fisik berkas oleh Admin."),
        @("Beban Puncak", "Lonjakan Traffic Musim Umroh / Ramadhan memperlambat performa sistem.", "Sedang", "Sedang", "Connection Pooling pgxpool, in-memory caching Redis pada katalog paket, arsitektur Golang efisien.")
    )

    $colWidthsRisk = @(85, 130, 45, 50, 185)
    for ($r = 2; $r -le 7; $r++) {
        $rowIdx = $r - 2
        for ($c = 1; $c -le 5; $c++) {
            $cell = $tableRisk.Cell($r, $c)
            $cell.Range.Font.Name = "Segoe UI"
            $cell.Range.Font.Size = 8.5
            $cell.Range.Font.Color = $colorDarkText
            $cell.Range.Text = $riskRows[$rowIdx][$c-1]
            if ($r % 2 -eq 1) {
                $cell.Shading.BackgroundPatternColor = $colorLightGray
            }
        }
    }

    for ($r = 1; $r -le 7; $r++) {
        for ($c = 1; $c -le 5; $c++) {
            $tableRisk.Cell($r, $c).Width = $colWidthsRisk[$c-1]
        }
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    # --- SECTION 8: MANAGED DEPLOYMENT & SIGNATURE ---
    Add-Heading1("7. RENCANA IMPLEMENTASI PRODUKSI SATU PINTU & SERAH TERIMA")
    Add-Paragraph("Sesuai kesepakatan penawaran Skema A (Managed Partnership), implementasi server cloud dan pemeliharaan ditangani 100% oleh Tim Pengembang (All-in-One Satu Pintu). Manajemen Anidar Travel menerima sistem yang siap pakai tanpa perlu repot mengelola infrastruktur teknis:")
    Add-Bullet("Spesifikasi Server Produksi: Linux Ubuntu Server 24.04 LTS, Multi-Core CPU, Enterprise NVMe Storage, Nginx Reverse Proxy dengan enkripsi SSL TLS 1.3 Wildcard, dan Docker Containerization.")
    Add-Bullet("Keamanan & Backup: Firewall tertutup (hanya port 80/443 publik), backup harian PostgreSQL terenkripsi ke Cloud S3 multi-region setiap pukul 02:00 WIB (RPO < 24 jam, RTO < 1 jam).")
    Add-Bullet("Dukungan Paska Rilis: Monitoring server 24/7, audit rekonsiliasi kas mingguan, dan pendampingan khusus staf kantor pusat selama 30 hari pertama masa operasional.")

    Add-Heading1("8. LEMBAR PENGESAHAN & PERSETUJUAN ROADMAP")
    Add-Paragraph("Dokumen Master Roadmap dan Timeline Pengembangan Sistem ini disepakati dan disahkan oleh pihak-pihak terkait sebagai acuan resmi pelaksanaan proyek:")
    $selection.TypeParagraph()

    # Signature Table
    $tableSign = $doc.Tables.Add($selection.Range, 2, 3)
    $tableSign.Borders.Enable = 1
    $tableSign.Borders.OutsideLineStyle = 1
    $tableSign.Borders.OutsideLineWidth = 8
    $tableSign.Borders.OutsideColor = $colorNavy
    $tableSign.Borders.InsideLineStyle = 1
    $tableSign.Borders.InsideLineWidth = 4
    $tableSign.Borders.InsideColor = $colorLightGray

    $signHeaders = @("Disusun Oleh:", "Disetujui Oleh:", "Disahkan Oleh:")
    for ($c = 1; $c -le 3; $c++) {
        $cell = $tableSign.Cell(1, $c)
        $cell.Shading.BackgroundPatternColor = $colorLightBlue
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9.5
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = $colorNavy
        $cell.Range.ParagraphFormat.Alignment = 1
        $cell.Range.Text = $signHeaders[$c-1]
        $cell.Width = 165
    }

    $signFooters = @(
        "`n`n`n_________________________`nLead Solutions Architect`nSenior Technical Project Manager",
        "`n`n`n_________________________`nDirektur Operasional`nAnidar Travel",
        "`n`n`n_________________________`nDirektur Utama / Owner`nAnidar Travel"
    )

    for ($c = 1; $c -le 3; $c++) {
        $cell = $tableSign.Cell(2, $c)
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9
        $cell.Range.Font.Bold = $false
        $cell.Range.Font.Color = $colorDarkText
        $cell.Range.ParagraphFormat.Alignment = 1
        $cell.Range.Text = $signFooters[$c-1]
        $cell.Width = 165
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.Alignment = 1
    $selection.Font.Name = "Segoe UI"
    $selection.Font.Size = 8.5
    $selection.Font.Italic = $true
    $selection.Font.Color = 5526612
    $selection.TypeText("Tanggal Pengesahan: 24 November 2026 | Status Eksekusi: APPROVED FOR SPRINT 1 COMMENCEMENT`n")

    # Save as DOCX (wdFormatXMLDocument = 16)
    $doc.SaveAs2($docxPath, 16)
    Write-Host "SUCCESS: DOCX generated at $docxPath"
}
catch {
    Write-Host "ERROR at line $($_.InvocationInfo.ScriptLineNumber): $($_.Exception.Message)"
    Write-Host $_.ScriptStackTrace
}
finally {
    if ($doc) { $doc.Close([ref]$false) }
    if ($word) { $word.Quit() }
}
