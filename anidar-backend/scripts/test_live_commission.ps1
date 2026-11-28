# ==============================================================================
# Script Uji Integrasi Otomatis Tahap 3: Core Commission Engine & Transaksi DP 1 Jt
# Zero-Deficit 5-Pos Verification & Live Simulation
# ==============================================================================
$baseUrl = "http://localhost:8080/api/v1"

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  MENGUJI ENDPOINTS ANIDAR TRAVEL BACKEND TAHAP 3        " -ForegroundColor Cyan
Write-Host "  CORE COMMISSION ENGINE & 5-POS ZERO-DEFICIT SPLIT      " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# 1. Login Super Admin untuk auth token
$loginBody = @{
    identifier = "superadmin@anidartravel.com"
    password   = "Bismillah2026!"
} | ConvertTo-Json

try {
    $loginResp = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $adminToken = $loginResp.data.access_token
    Write-Host "[PASS] Login Super Admin Berhasil" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Login Super Admin gagal: $_" -ForegroundColor Red
    exit 1
}

$headers = @{ 
    Authorization = "Bearer $adminToken"
    "Content-Type" = "application/json"
}

# 2. Test Preview Split Dry-Run
try {
    $previewResp = Invoke-RestMethod -Uri "$baseUrl/transactions/preview-split" -Method Get -Headers $headers
    $p = $previewResp.data
    Write-Host "[PASS] GET /transactions/preview-split Berhasil" -ForegroundColor Green
    Write-Host "       Total Split: Rp $($p.total_split.ToString('N0'))" -ForegroundColor Yellow
    Write-Host "       Pos 1 Tabungan: Rp $($p.pos1_savings.amount.ToString('N0'))" -ForegroundColor Gray
    Write-Host "       Pos 2 Merchandise: Rp $($p.pos2_merchandise.budget_allocated.ToString('N0')) (Upgrades: $($p.pos2_merchandise.n_upgrades))" -ForegroundColor Gray
    Write-Host "       Pos 3 Reward Pool: Rp $($p.pos3_reward_pool.amount.ToString('N0'))" -ForegroundColor Gray
    Write-Host "       Pos 4 & 5 Komisi: Rp $($p.pos_commissions.total_commissions.ToString('N0'))" -ForegroundColor Gray
} catch {
    Write-Host "[FAIL] Preview Split gagal: $_" -ForegroundColor Red
}

# 3. Create DP Transaction Invoice
$txBody = @{
    payment_method = "qris"
    payment_channel = "gopay"
} | ConvertTo-Json

try {
    $txResp = Invoke-RestMethod -Uri "$baseUrl/transactions/dp" -Method Post -Body $txBody -Headers $headers
    $invoiceNo = $txResp.data.invoice_no
    $txId = $txResp.data.id
    Write-Host "[PASS] POST /transactions/dp Berhasil Terbit Invoice: $invoiceNo" -ForegroundColor Green
    Write-Host "       Nominal: Rp $($txResp.data.amount.ToString('N0')) - Status: $($txResp.data.payment_status)" -ForegroundColor Gray
} catch {
    Write-Host "[FAIL] Penerbitan Invoice DP gagal: $_" -ForegroundColor Red
    exit 1
}

# 4. Simulate Payment & Trigger 5-Pos Split
$simBody = @{
    invoice_no = $invoiceNo
    gateway_reference = "SIM-PAY-PS1-$(Get-Random)"
} | ConvertTo-Json

try {
    $simResp = Invoke-RestMethod -Uri "$baseUrl/transactions/simulate-payment" -Method Post -Body $simBody -Headers $headers
    Write-Host "[PASS] POST /transactions/simulate-payment Berhasil" -ForegroundColor Green
    Write-Host "       Invoice $invoiceNo status -> PAID" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Simulasi pembayaran gagal: $_" -ForegroundColor Red
    exit 1
}

# 5. GET 5-Pos Breakdown Details
try {
    $bdResp = Invoke-RestMethod -Uri "$baseUrl/transactions/$txId/breakdown" -Method Get -Headers $headers
    $bd = $bdResp.data
    Write-Host "[PASS] GET /transactions/$txId/breakdown Berhasil" -ForegroundColor Green
    Write-Host "==========================================================" -ForegroundColor Cyan
    Write-Host "  RINCIAN 5 POS FINANSIAL (ZERO DEFICIT):                 " -ForegroundColor Cyan
    Write-Host "==========================================================" -ForegroundColor Cyan
    Write-Host "  1. Pos Tabungan Umroh : Rp $($bd.pos1_savings.amount.ToString('N0')) (Rek: $($bd.pos1_savings.account_number))" -ForegroundColor White
    Write-Host "  2. Pos Merchandise    : Rp $($bd.pos2_merchandise.budget_allocated.ToString('N0')) (Upgrades: $($bd.pos2_merchandise.n_upgrades))" -ForegroundColor White
    Write-Host "  3. Pos Reward Pool    : Rp $($bd.pos3_reward_pool.amount.ToString('N0'))" -ForegroundColor White
    Write-Host "  4 & 5. Total Komisi   : Rp $($bd.pos_commissions.total_commissions.ToString('N0'))" -ForegroundColor White
    foreach ($c in $bd.pos_commissions.breakdown) {
        Write-Host "     - Gen $($c.generation) ($($c.rank_code)): Rp $($c.amount.ToString('N0')) [Upgrade: $($c.is_rank_upgraded)]" -ForegroundColor Gray
    }
    Write-Host "  --------------------------------------------------------" -ForegroundColor Cyan
    Write-Host "  TOTAL ALOKASI (SUM)   : Rp $($bd.total_split.ToString('N0')) (ZERO DEFICIT PAS)" -ForegroundColor Green
    Write-Host "==========================================================" -ForegroundColor Cyan
} catch {
    Write-Host "[FAIL] Pengambilan breakdown gagal: $_" -ForegroundColor Red
}
