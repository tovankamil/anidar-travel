# PowerShell Script to Generate Revised DOCX for Anidar Travel Proposal (Opsi 1 Minimum Pricing)
$ErrorActionPreference = "Stop"

$terbaruPath = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\PROPOSAL_PENGEMBANGAN_SISTEM_ANIDAR_TRAVEL_TERBARU.docx"
$v2Path     = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\PROPOSAL_PENGEMBANGAN_SISTEM_ANIDAR_TRAVEL_FINAL_V2.docx"
$revisiPath = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\PROPOSAL_PENGEMBANGAN_SISTEM_ANIDAR_TRAVEL_FINAL_REVISI.docx"
$finalPath  = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\PROPOSAL_PENGEMBANGAN_SISTEM_ANIDAR_TRAVEL_FINAL.docx"

if (Test-Path $terbaruPath) {
    try { Remove-Item $terbaruPath -Force } catch {}
}

$word = New-Object -ComObject Word.Application
$word.Visible = $false
$word.DisplayAlerts = 0

function Add-StyledParagraph($sel, $text, [single]$size = 10.5, $bold = $false, $color = 2171169, $align = 0, [single]$spaceAfter = 6) {
    $sel.ParagraphFormat.Alignment = $align
    $sel.ParagraphFormat.SpaceAfter = $spaceAfter
    $sel.Font.Name = "Segoe UI"
    $sel.Font.Size = $size
    $sel.Font.Bold = $bold
    $sel.Font.Color = $color
    $sel.TypeText($text)
    $sel.TypeParagraph()
}

function Add-StyledTable($doc, $sel, $headers, $rows, $headerBgColor, $stripeBgColor) {
    $numRows = $rows.Count + 1
    $numCols = $headers.Count
    $table = $doc.Tables.Add($sel.Range, $numRows, $numCols)
    $table.Borders.Enable = 1
    $table.Borders.InsideLineStyle = 1
    $table.Borders.OutsideLineStyle = 1
    $table.AllowAutoFit = $true

    # Header row
    for ($c = 1; $c -le $numCols; $c++) {
        $cell = $table.Cell(1, $c)
        $cell.Shading.BackgroundPatternColor = $headerBgColor
        $cell.Range.Text = $headers[$c - 1]
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = [single]9.5
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = 16777215 # White
        $cell.Range.ParagraphFormat.Alignment = if ($c -eq 1) { 0 } else { 1 }
        $cell.VerticalAlignment = 1
    }

    # Data rows
    for ($r = 0; $r -lt $rows.Count; $r++) {
        $rowData = $rows[$r]
        $isLast = ($r -eq $rows.Count - 1)
        for ($c = 1; $c -le $numCols; $c++) {
            $cell = $table.Cell($r + 2, $c)
            if ($isLast) {
                $cell.Shading.BackgroundPatternColor = 16055792 # Soft mint highlight
            } elseif ($r % 2 -eq 1) {
                $cell.Shading.BackgroundPatternColor = $stripeBgColor
            }
            $cell.Range.Text = $rowData[$c - 1]
            $cell.Range.Font.Name = "Segoe UI"
            $cell.Range.Font.Size = 9
            $cell.Range.Font.Bold = ($c -eq 1 -or $isLast)
            $cell.Range.Font.Color = 2171169
            $cell.Range.ParagraphFormat.Alignment = if ($c -eq 1) { 0 } else { 1 }
            $cell.VerticalAlignment = 1
        }
    }

    $sel.EndOf(15) | Out-Null # wdStory
    $sel.MoveDown(5, 1) | Out-Null
    $sel.TypeParagraph()
}

try {
    $doc = $word.Documents.Add()
    $sel = $word.Selection

    # Page Setup A4
    $doc.PageSetup.PaperSize = 7
    $doc.PageSetup.TopMargin = 56.7
    $doc.PageSetup.BottomMargin = 56.7
    $doc.PageSetup.LeftMargin = 56.7
    $doc.PageSetup.RightMargin = 56.7

    $colorTeal = 6125069   # #0D7A5D / Deep Emerald Teal in BGR
    $colorNavy = 6108699
    $colorDark = 2171169
    $colorMuted = 6579300
    $colorStripe = 16184563

    # Title Header
    Add-StyledParagraph $sel "PROPOSAL PENAWARAN PENGEMBANGAN SISTEM INFORMASI" 15 $true $colorTeal 1 2
    Add-StyledParagraph $sel "ANIDAR TRAVEL SMART ECOSYSTEM (REVISI HARGA MINIMUM)" 12 $true $colorNavy 1 4
    Add-StyledParagraph $sel "Sistem Terpadu Manajemen Travel Umroh, Keagenan Multi-Tier Syariah, & PWA Mobile-First" 10 $false $colorMuted 1 8

    Add-StyledParagraph $sel "Nomor Dokumen: 011-REV/PROP-IT/ANIDAR/XI/2026   |   Tanggal: 27 November 2026" 9.5 $true $colorDark 0 2
    Add-StyledParagraph $sel "Kepada Yth: Direksi & Manajemen Eksekutif ANIDAR TRAVEL" 10 $true $colorDark 0 10

    # Section 1
    Add-StyledParagraph $sel "1. RINGKASAN EKSEKUTIF" 12 $true $colorTeal 0 4
    Add-StyledParagraph $sel "Dokumen revisi ini disusun khusus untuk mengakomodasi kebutuhan anggaran awal minimum Anidar Travel agar dapat segera Go-Live dengan biaya investasi paling efisien (Opsi 1: Starter / MVP Rp 25.000.000 dan Maintenance Starter Rp 5.000.000/bulan), tanpa mengorbankan keamanan finansial Zero-Deficit Engine dan kepatuhan syariah." 10 $false $colorDark 0 8

    # Section 3.1
    Add-StyledParagraph $sel "2. SKEMA A: MANAGED PARTNERSHIP — PAKET PENGEMBANGAN SISTEM" 12 $true $colorTeal 0 4
    $headers1 = @("Fitur & Modul Sistem", "Opsi 1: Starter / MVP (Minimum)", "Opsi 2: Professional (Disarankan)", "Opsi 3: Enterprise Flagship")
    $rows1 = @(
        @("Arsitektur Backend", "Golang Clean Architecture", "Golang Clean Architecture", "Golang Clean Architecture"),
        @("Database Engine", "PostgreSQL 16+ (ACID)", "PostgreSQL 16+ (ACID)", "PostgreSQL 16+ (ACID)"),
        @("Antarmuka Frontend", "Web Mobile Responsive (PWA Dasar)", "React 19 PWA (Installable di HP)", "React 19 PWA (Installable di HP)"),
        @("Core Commission (Model B & A)", "Termasuk (Auto-Split 5 Pos)", "Termasuk (Auto-Split 5 Pos)", "Termasuk (Auto-Split 5 Pos)"),
        @("Manajemen Mitra & Level (KD-GM)", "Termasuk (Profil, Level Bawah, Blind Tree)", "Termasuk (Profil, Level Bawah, Blind Tree)", "Termasuk (Profil, Level Bawah, Blind Tree)"),
        @("Manajemen Paket Umroh & Booking", "Termasuk (Katalog, Kuota, Potong Ujroh)", "Termasuk (Katalog, Kuota, Potong Ujroh)", "Termasuk (Katalog, Kuota, Potong Ujroh)"),
        @("Badge Ka'bah Emas (Syarat Umroh)", "Termasuk", "Termasuk", "Termasuk"),
        @("Pembayaran", "Upload Struk ATM Manual + Approval Finance", "Hybrid: VA, QRIS, & Struk ATM", "Hybrid: VA, QRIS, & Struk ATM"),
        @("Automated Disbursement API", "- (Rekap & Transfer Manual Staf)", "Termasuk (Cair Otomatis 24/7)", "Termasuk (Cair Otomatis 24/7)"),
        @("Fraud Control (Anti-Akun Bodong)", "1 NIK 1 Akun Dasar", "Lengkap (1 NIK 1 Akun + Device)", "Lengkap (1 NIK 1 Akun + Device)"),
        @("Toko Belanja Perlengkapan Ibadah", "-", "Termasuk (E-Commerce Add-On)", "Termasuk (E-Commerce Add-On)"),
        @("AI WhatsApp Bot & Copywriting", "-", "-", "Termasuk (CS 24/7 + Konten WA)"),
        @("Estimasi Waktu Pengerjaan", "4 - 6 Minggu (Cepat Go-Live)", "8 - 10 Minggu", "12 - 14 Minggu"),
        @("BIAYA PENGEMBANGAN AWAL", "Rp 25.000.000 (Harga Nego Minimum)", "Rp 45.000.000", "Rp 70.000.000")
    )
    Add-StyledTable $doc $sel $headers1 $rows1 $colorTeal $colorStripe

    # Section 3.2
    Add-StyledParagraph $sel "3. PAKET MANAGED MAINTENANCE & CLOUD SERVER BULANAN (ALL-IN)" 12 $true $colorTeal 0 4
    $headers2 = @("Komponen & Cakupan Layanan", "Starter Managed (Minimum)", "Professional Managed", "Enterprise Dedicated")
    $rows2 = @(
        @("Infrastruktur Cloud VPS Server", "Sudah Termasuk (Standard VPS)", "Sudah Termasuk (All-in)", "Sudah Termasuk (Cluster)"),
        @("Domain Resmi & SSL 256-bit", "Sudah Termasuk (Kelola Penuh)", "Sudah Termasuk (Kelola Penuh)", "Sudah Termasuk (Kelola Penuh)"),
        @("Monitoring & Backup Database", "Backup Harian Otomatis", "Monitoring 24/7 + Backup Harian", "Real-Time Multi-Cloud Sync"),
        @("Rekonsiliasi & Audit Saldo", "Bulanan", "Mingguan", "Harian & Real-Time Log"),
        @("Penyesuaian Minor Teks & Paket", "Maksimal 2 kali / bulan", "Maksimal 4 kali / bulan", "Maksimal 10 kali / bulan"),
        @("BIAYA BULANAN TERPADU", "Rp 5.000.000 / bulan", "Rp 6.000.000 / bulan", "Rp 8.000.000 / bulan")
    )
    Add-StyledTable $doc $sel $headers2 $rows2 $colorNavy $colorStripe

    # Section 4: Skema B Buyout
    Add-StyledParagraph $sel "4. SKEMA B: LEPAS PUTUS / FULL BUYOUT (TANPA MAINTENANCE)" 12 $true $colorTeal 0 4
    $headers3 = @("Item Layanan Lepas Putus", "Starter Buyout", "Professional Buyout", "Enterprise Buyout")
    $rows3 = @(
        @("Kepemilikan Full Source Code", "Git Repo Penuh", "Git Repo Penuh", "Git Repo Penuh"),
        @("Masa Garansi Bug (Warranty)", "30 Hari Kalender", "30 Hari Kalender", "45 Hari Kalender"),
        @("Server, Domain & Cloud", "Disediakan Mandiri oleh Klien", "Disediakan Mandiri oleh Klien", "Disediakan Mandiri oleh Klien"),
        @("BIAYA INVESTASI LEPAS PUTUS", "Rp 75.000.000", "Rp 125.000.000", "Rp 175.000.000")
    )
    Add-StyledTable $doc $sel $headers3 $rows3 $colorTeal $colorStripe

    # Section 5: Term of Payment Opsi 1
    Add-StyledParagraph $sel "5. TAHAPAN PEMBAYARAN (TERM OF PAYMENT) - OPSI 1 MINIMUM (Rp 25.000.000)" 12 $true $colorTeal 0 4
    Add-StyledParagraph $sel "1. Termin 1 (40% saat MoU / DP Kontrak): Rp 10.000.000 - Setup Backend Golang, Database PostgreSQL ACID, & UI Dasar." 9.5 $false $colorDark 0 3
    Add-StyledParagraph $sel "2. Termin 2 (40% saat Demo UAT Beta 70%): Rp 10.000.000 - Commission Engine 5-Pos, Manajemen Mitra KD-GM, Paket Umroh, & Approval Struk." 9.5 $false $colorDark 0 3
    Add-StyledParagraph $sel "3. Termin 3 (20% saat Go-Live 100%): Rp 5.000.000 - Tayang di domain resmi, pelatihan staf admin, & serah terima operasional." 9.5 $false $colorDark 0 8

    # Save to TERBARU file first
    $doc.SaveAs2($terbaruPath)
    Write-Host "[OK] Saved $terbaruPath" -ForegroundColor Green

    # Attempt to update V2, REVISI and FINAL if not locked
    foreach ($target in @($v2Path, $revisiPath, $finalPath)) {
        try {
            $doc.SaveAs2($target)
            Write-Host "[OK] Updated $target" -ForegroundColor Green
        } catch {
            Write-Host "[WARN] $target is currently open/locked in Word; latest version is at $terbaruPath" -ForegroundColor Yellow
        }
    }

    $doc.Close()
} finally {
    $word.Quit()
    [System.Runtime.Interopservices.Marshal]::ReleaseComObject($word) | Out-Null
}
