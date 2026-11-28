# PowerShell Script to Generate Corporate DOCX for Design System Anidar Travel (Veylix Warm Champagne Theme)
$ErrorActionPreference = "Stop"

$docxPath = "c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\DESIGN_SYSTEM_ANIDAR_TRAVEL_VEYLIX_THEME.docx"
if (Test-Path $docxPath) {
    Remove-Item $docxPath -Force
}

$word = New-Object -ComObject Word.Application
$word.Visible = $false
$word.DisplayAlerts = 0

try {
    $doc = $word.Documents.Add()
    $selection = $word.Selection

    # Page Setup - A4, Normal Margins (2.5 cm = 70.85 pt)
    $doc.PageSetup.PaperSize = 7 # wdPaperA4
    $doc.PageSetup.TopMargin = 70.85
    $doc.PageSetup.BottomMargin = 70.85
    $doc.PageSetup.LeftMargin = 70.85
    $doc.PageSetup.RightMargin = 70.85

    # Helper Colors (BGR format for Word COM)
    # Warm Champagne: #EFECE3 -> BGR: 0xE3ECEF (14937327)
    # Cream Sidebar: #EAE4D6 -> BGR: 0xD6E4EA (14083306)
    # Card Surface: #FBF9F4 -> BGR: 0xF4F9FB (16054779)
    # Golden Accent: #EAB938 -> BGR: 0x38B9EA (3717610)
    # Amber Dark: #D97706 -> BGR: 0x0677D9 (423897)
    # Teal/Emerald: #0F766E -> BGR: 0x6E760F (7239183)
    # Dark Slate: #0F172A -> BGR: 0x2A170F (2758415)
    # Stone Text: #2A2824 -> BGR: 0x24282A (2369578)
    # Pastel Mint: #EDF7F1 -> BGR: 0xF1F7ED (15857645)
    # White: 16777215

    $colorTeal = 7239183
    $colorGold = 3717610
    $colorAmber = 423897
    $colorDarkSlate = 2758415
    $colorText = 2369578
    $colorChampagne = 14937327
    $colorCardSurface = 16054779
    $colorPastelMint = 15857645
    $colorWhite = 16777215

    # --- KOP SURAT RESMI ---
    $selection.ParagraphFormat.Alignment = 1 # Center
    $selection.Font.Name = "Segoe UI"
    $selection.Font.Size = 15
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorTeal
    $selection.TypeText("ANIDAR TRAVEL SMART ECOSYSTEM`n")

    $selection.Font.Size = 10.5
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorAmber
    $selection.TypeText("PT. ANIDAR BERKAH UTAMA - DIVISI TEKNOLOGI & DESAIN SISTEM INFORMASI`n")

    $selection.Font.Size = 9
    $selection.Font.Bold = $false
    $selection.Font.Color = 5526612 # Gray
    $selection.TypeText("Sentra Timur Commercial Park, Cakung, Jakarta Timur | Email: digital@anidartravel.com | Web: www.anidartravel.com`n")

    # Garis Horizontal Pembatas Kop
    $selection.ParagraphFormat.Borders.Item(-3).LineStyle = 1 # wdBorderBottom
    $selection.ParagraphFormat.Borders.Item(-3).LineWidth = 18 # 2.25 pt
    $selection.ParagraphFormat.Borders.Item(-3).Color = $colorTeal
    $selection.TypeParagraph()
    $selection.ParagraphFormat.Borders.Item(-3).LineStyle = 0 # reset border
    $selection.ParagraphFormat.SpaceAfter = 12

    # --- JUDUL DOKUMEN ---
    $selection.ParagraphFormat.Alignment = 1 # Center
    $selection.Font.Name = "Segoe UI"
    $selection.Font.Size = 16
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorDarkSlate
    $selection.TypeText("MASTER DESIGN SYSTEM & ARCHITECTURAL BLUEPRINT`n")

    $selection.Font.Size = 11
    $selection.Font.Bold = $true
    $selection.Font.Color = $colorTeal
    $selection.TypeText("Adaptasi Arsitektur Template Modern Veylix (Warm Champagne Edition) ke dalam Ekosistem Travel Umroh & Keagenan Syariah Multi-Tier`n`n")

    # --- METADATA BOX ---
    $selection.ParagraphFormat.Alignment = 0 # Left
    $tableMeta = $doc.Tables.Add($selection.Range, 4, 2)
    $tableMeta.Borders.Enable = 1
    $tableMeta.Borders.OutsideLineStyle = 1
    $tableMeta.Borders.OutsideLineWidth = 8
    $tableMeta.Borders.OutsideColor = $colorTeal
    $tableMeta.Borders.InsideLineStyle = 0
    $tableMeta.Shading.BackgroundPatternColor = $colorCardSurface
    $tableMeta.Rows.LeftIndent = 0

    $metaData = @(
        @("Nomor Dokumen:", "DSY-001/ANIDAR-TECH/XI/2026"),
        @("Versi & Tanggal:", "Versi 2.0.0 (Executive Golden Champagne Release) | 24 November 2026"),
        @("Disusun Oleh:", "Senior Web Design Engineer & UI/UX Systems Architect"),
        @("Target Platform:", "Web Desktop (HQ Admin), Responsive Tablet, & Mobile-First PWA Shell (Mitra & Jamaah)")
    )

    for ($r = 1; $r -le 4; $r++) {
        $cell1 = $tableMeta.Cell($r, 1)
        $cell1.Range.Font.Name = "Segoe UI"
        $cell1.Range.Font.Size = 9.5
        $cell1.Range.Font.Bold = $true
        $cell1.Range.Font.Color = $colorTeal
        $cell1.Range.Text = $metaData[$r-1][0]
        $cell1.Width = 140

        $cell2 = $tableMeta.Cell($r, 2)
        $cell2.Range.Font.Name = "Segoe UI"
        $cell2.Range.Font.Size = 9.5
        $cell2.Range.Font.Bold = $false
        $cell2.Range.Font.Color = $colorDarkSlate
        $cell2.Range.Text = $metaData[$r-1][1]
        $cell2.Width = 340
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    # Helper Functions
    function Add-Heading1($title) {
        $selection.TypeParagraph()
        $selection.ParagraphFormat.Alignment = 0
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 13.5
        $selection.Font.Bold = $true
        $selection.Font.Color = $colorTeal
        $selection.ParagraphFormat.SpaceBefore = 14
        $selection.ParagraphFormat.SpaceAfter = 6
        $selection.TypeText($title + "`n")
    }

    function Add-Heading2($title) {
        $selection.ParagraphFormat.Alignment = 0
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 11
        $selection.Font.Bold = $true
        $selection.Font.Color = $colorAmber
        $selection.ParagraphFormat.SpaceBefore = 9
        $selection.ParagraphFormat.SpaceAfter = 4
        $selection.TypeText($title + "`n")
    }

    function Add-Paragraph($text) {
        $selection.ParagraphFormat.Alignment = 3 # Justify
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 9.5
        $selection.Font.Bold = $false
        $selection.Font.Color = $colorText
        $selection.ParagraphFormat.SpaceBefore = 0
        $selection.ParagraphFormat.SpaceAfter = 5
        $selection.ParagraphFormat.LineSpacingRule = 0
        $selection.TypeText($text + "`n")
    }

    function Add-Bullet($text) {
        $selection.ParagraphFormat.Alignment = 3
        $selection.ParagraphFormat.LeftIndent = 16
        $selection.Font.Name = "Segoe UI"
        $selection.Font.Size = 9.5
        $selection.Font.Bold = $false
        $selection.Font.Color = $colorText
        $selection.ParagraphFormat.SpaceAfter = 3
        $selection.TypeText([char]0x2022 + " " + $text + "`n")
        $selection.ParagraphFormat.LeftIndent = 0
    }

    function Add-Callout($title, $text, $bgColor, $borderColor) {
        $tbl = $doc.Tables.Add($selection.Range, 1, 1)
        $tbl.Borders.Enable = 1
        $tbl.Borders.OutsideLineStyle = 1
        $tbl.Borders.OutsideLineWidth = 8
        $tbl.Borders.OutsideColor = $borderColor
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

    function Add-CodeBlock($codeText) {
        $tbl = $doc.Tables.Add($selection.Range, 1, 1)
        $tbl.Borders.Enable = 1
        $tbl.Borders.OutsideLineStyle = 1
        $tbl.Borders.OutsideLineWidth = 4
        $tbl.Borders.OutsideColor = 14277081
        $tbl.Borders.InsideLineStyle = 0
        $cell = $tbl.Cell(1, 1)
        $cell.Shading.BackgroundPatternColor = 2758415 # Dark Slate
        $cell.TopPadding = 6
        $cell.BottomPadding = 6
        $cell.LeftPadding = 10
        $cell.RightPadding = 10
        
        $p = $cell.Range
        $p.Font.Name = "Consolas"
        $p.Font.Size = 8.5
        $p.Font.Color = 16777215 # White
        $p.Text = $codeText
        
        $null = $selection.EndKey(6)
        $selection.TypeParagraph()
        $selection.ParagraphFormat.SpaceAfter = 6
    }

    # ==================== SECTION 1 ====================
    Add-Heading1("1. ANALISIS DETAIL GAYA VISUAL TEMPLATE VEYLIX (WARM CHAMPAGNE)")
    Add-Paragraph("Berdasarkan evaluasi terhadap artefak screenshot asli template Veylix (Tailwind CSS E-Commerce Admin HTML Template), sistem desain ini mengusung estetika Warm Champagne / Oat Cream yang sangat tenang, mewah, dan ergonomis untuk penggunaan jangka panjang di mata.")
    Add-Paragraph("Pilar utama gaya visual Veylix mencakup:")
    Add-Bullet("Kanvas Warm Cream Champagne: Latar belakang aplikasi menggunakan warna oat cream hangat (#EFECE3 / #F5F2EB), menggantikan warna abu-abu dingin enterprise konvensional.")
    Add-Bullet("Floating Detached Sidebar: Sidebar berbentuk kartu melayang terpisah dengan radius rounded-[28px], berlatar cream hangat (#EAE4D6), memuat grup navigasi (Operate, Commerce, Grow & Connect), serta indikator menu aktif berlatar pil emas (#FDE896).")
    Add-Bullet("Top Header Pill Strip: Menghilangkan header bar kaku, digantikan barisan pil mengambang yang memuat pencarian instan (shortcut Cmd/Ctrl+K), Quick KPI Pills (Jamaah Baru 148, Verifikasi Struk 3, Siap Payout 12), selektor tanggal dinamis, mata uang IDR, dan profil pengguna beravatar emas.")
    Add-Bullet("Elevasi & Bayangan Halus: Kartu menggunakan border mikro hangat (border-[#E4DEC9]) dan bayangan ultra-lembut bergradasi hangat (box-shadow 0 4px 20px -2px rgba(120, 108, 82, 0.06)).")
    Add-Bullet("Highlight Baris Pastel (Pastel Rows): Pewarnaan baris tabel dan badge status menggunakan gradasi pastel halus (pastel-mint, pastel-ice, pastel-lavender, pastel-peach, pastel-amber).")

    $callout1 = "Adaptasi Veylix Warm Champagne ke Anidar Travel memadukan keindahan antarmuka modern kelas dunia dengan nilai-nilai spiritual syariah: Pusat Ka'bah Isometrik, Alokasi 5 Pos Zero-Deficit Matematika Terkunci, dan Perlindungan Pohon Blind Tree."
    Add-Callout "PRINSIP UTAMA ADAPTASI VEYLIX KE ANIDAR TRAVEL:" $callout1 $colorPastelMint $colorTeal

    # ==================== SECTION 2 ====================
    Add-Heading1("2. TRANSLASI MODUL VEYLIX KE EKOSISTEM ANIDAR TRAVEL")
    Add-Paragraph("Berikut adalah matriks adaptasi fungsional dari modul generik e-commerce Veylix ke dalam sistem Anidar Travel:")

    Add-Heading2("2.1 Hero Total Sales (GMV) -> Total DP Pendaftaran Rp 148.000.000")
    Add-Paragraph("Metrik Total Sales Veylix diadaptasi menjadi Total DP Masuk: Rp 148.000.000 (148 Jamaah x DP Flat Rp 1.000.000). Dilengkapi sparkline bar chart gradasi emas, persentase pertumbuhan (+14.2% vs bulan lalu), dan grafik kurva lengkung ganda (Revenue Trend Dual Spline) yang membandingkan realisasi DP terhadap target omset bulanan.")

    Add-Heading2("2.2 Visual 3D Isometrik -> Ka'bah Al-Mukarramah & Anidar Logistics Hub")
    Add-Paragraph("Ruang gudang 3D Isometrik Veylix ditranslasikan secara artistik menjadi Ka'bah Al-Mukarramah & Terminal Logistik Umroh. Menampilkan platform marmer putih Mataf, struktur Ka'bah dengan Kiswah hitam dan sabuk emas kaligrafi murni, conveyor belt berjalan otomatis membawa Koper Fiber 24 Inci eksklusif Anidar, tumpukan Batik Resmi dan Kain Ihram, pallet kardus starter kit, serta pot kurma hijau dekoratif.")
    Add-Paragraph("Di bawah visual isometrik, terdapat 4 mini metric cards horizontal: Jamaah Aktif (1.698), Mitra Syiar (982), Repeat Umroh (28%), dan SLA Verifikasi (2.8m).")

    Add-Heading2("2.3 Pipeline Pendaftaran & Live Shipments Koper Jamaah")
    Add-Paragraph("Komponen Order Fulfillment diadaptasi menjadi 5 tahapan alur pendaftaran:")
    Add-Bullet("1. Pendaftaran DP Masuk: 148 Jamaah (100% progress bar amber).")
    Add-Bullet("2. Verifikasi VA/Struk: 145 Jamaah (98% progress bar emerald).")
    Add-Bullet("3. Auto-Split 5 Pos Selesai: 145 Jamaah (98% progress bar sky).")
    Add-Bullet("4. Starter Kit / Koper Terkirim: 132 Jamaah (89% progress bar purple).")
    Add-Bullet("5. Visa Umroh Terbit: 118 Jamaah (80% progress bar teal).")
    Add-Paragraph("Komponen Live Shipments melacak resi pengiriman koper jamaah (JNE, J&T Cargo, SiCepat) dengan badge status pil pastel (Diantar Kurir, Dalam Perjalanan, Resi Dicetak).")

    Add-Heading2("2.4 Grid Tabel Transaksi & Donut Distribusi 5 Pos Zero-Deficit")
    Add-Paragraph("Tabel pesanan Veylix memuat riwayat invoice DP Rp 1 Juta, nama jamaah, sponsor langsung PB, status PAID (Auto-Split 5 Pos) dan Menunggu Struk, lengkap dengan paginasi aktif (halaman 1 & 2).")
    Add-Paragraph("Donut Chart Analitik menampilkan:")
    Add-Bullet("Donut 5 Pos Keuangan: Ujroh Mitra (50-65%), Starter Kit (20-35%), Tabungan (10%), Reward Pool (5%) - Pas 100% Zero Deficit.")
    Add-Bullet("Donut Kanal Bayar: BSI Virtual Account (52%), Mandiri/BCA VA (22%), QRIS Syariah (14%), Struk ATM Manual (8%), Lainnya (4%).")

    Add-Heading2("2.5 Bottom Horizontal Ribbon Quick Actions")
    Add-Paragraph("Bilah mengambang di bawah layar menyediakan akses cepat ke seluruh workflow:")
    Add-Bullet("+ Daftarkan DP Jamaah: Form cepat penambahan calon jamaah baru.")
    Add-Bullet("Audit Struk ATM: Membuka Optical Inspection Workbench dengan zoom 100%-400% dan rotasi 90 derajat.")
    Add-Bullet("Pohon Jaringan (Blind Tree): Visualisasi genealogy multi-tier dengan filter privasi syariah.")
    Add-Bullet("Cairkan Ujroh 24/7: Penarikan saldo ujroh instan berbasis gerbang verifikasi Alumni Umroh.")
    Add-Bullet("Kirim Resi Koper: Dispatch logistik pengiriman koper ke jasa kurir.")
    Add-Bullet("AI Syiar Generator: Pembuatan materi promosi dan broadcast WhatsApp otomatis.")

    # ==================== SECTION 3 ====================
    Add-Heading1("3. MASTER DESIGN TOKENS (WARM CHAMPAGNE EDITION)")
    Add-Paragraph("Berikut adalah spesifikasi token desain resmi yang telah diimplementasikan pada file HTML prototype:")

    # Table Color Tokens
    $tableColor = $doc.Tables.Add($selection.Range, 7, 4)
    $tableColor.Borders.Enable = 1
    $tableColor.Borders.OutsideLineStyle = 1
    $tableColor.Borders.OutsideLineWidth = 6
    $tableColor.Borders.OutsideColor = $colorTeal
    $tableColor.Borders.InsideLineStyle = 1
    $tableColor.Borders.InsideLineWidth = 4
    $tableColor.Borders.InsideColor = 14277081
    $tableColor.Rows.LeftIndent = 0

    $colorHeaders = @("Token Kategori", "Hex Code", "Tailwind Class", "Peruntukan Antarmuka")
    for ($c = 1; $c -le 4; $c++) {
        $cell = $tableColor.Cell(1, $c)
        $cell.Range.Font.Name = "Segoe UI"
        $cell.Range.Font.Size = 9
        $cell.Range.Font.Bold = $true
        $cell.Range.Font.Color = $colorWhite
        $cell.Shading.BackgroundPatternColor = $colorTeal
        $cell.Range.Text = $colorHeaders[$c-1]
    }

    $colorRows = @(
        @("Champagne Background", "#EFECE3", "bg-[#EFECE3]", "Latar kanvas utama aplikasi yang hangat dan menenangkan"),
        @("Champagne Sidebar", "#EAE4D6", "bg-[#EAE4D6]", "Latar kartu sidebar melayang terpisah (floating detached card)"),
        @("Champagne Card Surface", "#FBF9F4", "bg-[#FBF9F4]", "Permukaan kartu elevated, tabel pesanan, dan panel analitik"),
        @("Champagne Border", "#E4DEC9", "border-[#E4DEC9]", "Garis batas kartu halus, pemisah kolom, dan divider"),
        @("Active Gold Accent", "#FDE896", "bg-[#FDE896]", "Item navigasi aktif, badge highlight, dan kartu nomor urut"),
        @("Ka'bah Royal Gold", "#EAB938", "bg-[#EAB938]", "Aksen emas Ka'bah, ikon brand, tombol CTA pendaftaran DP")
    )

    for ($r = 1; $r -le 6; $r++) {
        for ($c = 1; $c -le 4; $c++) {
            $cell = $tableColor.Cell($r+1, $c)
            $cell.Range.Font.Name = "Segoe UI"
            $cell.Range.Font.Size = 8.5
            $cell.Range.Font.Bold = ($c -eq 1 -or $c -eq 2)
            $cell.Range.Font.Color = $colorDarkSlate
            $cell.Range.Text = $colorRows[$r-1][$c-1]
        }
    }

    $null = $selection.EndKey(6)
    $selection.TypeParagraph()
    $selection.ParagraphFormat.SpaceAfter = 6

    Add-Heading2("3.2 Tipografi & Font Stacks")
    Add-Paragraph("Tipografi menggunakan Google Fonts Plus Jakarta Sans dan Inter untuk hierarki numerik data yang tajam (tabular-nums), serta font Amiri untuk teks doa manasik Arab pada PWA Mobile.")

    Add-Heading2("3.3 Sistem Radius & Elevation Shadows")
    Add-Paragraph("Radius sudut besar menjadi ciri khas Veylix: Sidebar rounded-[28px], Kartu Utama rounded-[24px], Floating Ribbon rounded-[22px], dan Kapsul Status rounded-2xl s/d rounded-full.")
    Add-Paragraph("Formula Bayangan Veylix:")
    Add-Bullet("box-shadow: 0 4px 20px -2px rgba(120, 108, 82, 0.06), inset 0 1px 0 0 rgba(255, 255, 255, 0.9);")
    Add-Bullet("box-shadow: 0 2px 10px -1px rgba(120, 108, 82, 0.05), inset 0 1px 0 0 rgba(255, 255, 255, 0.85); (Pill shadow)")

    # ==================== SECTION 4 ====================
    Add-Heading1("4. KEPATUHAN SYARIAH & INTEGRASI ZERO-DEFICIT PADA ANTARMUKA")
    Add-Paragraph("Desain sistem ini secara aktif mengawal kepatuhan syariah dan akurasi finansial:")
    Add-Bullet("Zero-Deficit Guarantee: Alokasi Rp 1.000.000 terbagi secara matematis dan transparan sesuai akad Wakalah bil Ujrah.")
    Add-Bullet("Blind Tree Policy: Menjaga kerukunan antar mitra syiar dengan membatasi akses pohon silsilah hanya untuk Super Admin di kantor pusat.")
    Add-Bullet("Alumni Umroh Withdrawal Gate: Menjamin bahwa mitra yang mencairkan ujroh telah memenuhi syarat syariat menunaikan ibadah umroh.")

    # ==================== SECTION 5 ====================
    Add-Heading1("5. VERIFIKASI FILE PROTOTIPE & STATUS KESIAPAN SISTEM")
    Add-Paragraph("File prototipe interaktif telah selesai diperbarui dan dapat diakses langsung pada:")
    Add-Bullet("Path File: c:\Users\PT.CTI\Documents\SKI\Aplikasi\travel\docs\anidar_travel_dashboard_prototype.html")
    Add-Bullet("Fitur Lengkap: 6 Mode Switcher (Executive Hero, Order & Logistics Grid, Audit Struk, Blind Tree, Kalkulator 5 Pos, PWA Mobile View), pencarian instan, paginasi dinamis, modal dialog, dan notifikasi toast.")

    # Save Document
    $doc.SaveAs([ref]$docxPath)
    Write-Host "DOCX created successfully at: $docxPath"
}
catch {
    Write-Error "Error during Word generation: $_"
}
finally {
    if ($doc) { $doc.Close([ref]$false) }
    if ($word) { $word.Quit() }
    [System.GC]::Collect()
    [System.GC]::WaitForPendingFinalizers()
}
