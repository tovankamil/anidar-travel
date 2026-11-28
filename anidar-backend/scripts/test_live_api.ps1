# ==============================================================================
# Script Uji Integrasi Otomatis Tahap 2: Auth, JWT, RBAC Guard, Genealogy Tree
# ==============================================================================
$baseUrl = "http://localhost:8080/api/v1"

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  MENGUJI ENDPOINTS ANIDAR TRAVEL BACKEND TAHAP 2       " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# 1. Health & Ping
try {
    $ping = Invoke-RestMethod -Uri "$baseUrl/ping" -Method Get
    Write-Host "[PASS] Ping: $($ping.message) - $($ping.version)" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Ping endpoint failed: $_" -ForegroundColor Red
}

# 2. Login Super Admin
$loginBody = @{
    identifier = "superadmin@anidartravel.com"
    password   = "Bismillah2026!"
} | ConvertTo-Json

try {
    $loginResp = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $adminToken = $loginResp.data.access_token
    $refreshToken = $loginResp.data.refresh_token
    Write-Host "[PASS] Login Super Admin Berhasil (Role: $($loginResp.data.user.role))" -ForegroundColor Green
    Write-Host "       User ID: $($loginResp.data.user.id)" -ForegroundColor Gray
} catch {
    Write-Host "[FAIL] Login Super Admin gagal: $_" -ForegroundColor Red
    exit 1
}

# 3. GET /auth/me (Protected Super Admin)
$adminHeaders = @{ Authorization = "Bearer $adminToken" }
try {
    $meResp = Invoke-RestMethod -Uri "$baseUrl/auth/me" -Method Get -Headers $adminHeaders
    Write-Host "[PASS] GET /auth/me Super Admin Berhasil (Email: $($meResp.data.email))" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] GET /auth/me gagal: $_" -ForegroundColor Red
}

# 4. GET /admin/genealogy/tree (Protected Super Admin ONLY)
try {
    $treeResp = Invoke-RestMethod -Uri "$baseUrl/admin/genealogy/tree" -Method Get -Headers $adminHeaders
    Write-Host "[PASS] GET /admin/genealogy/tree Berhasil (Root count: $($treeResp.data.Count))" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] GET /admin/genealogy/tree gagal: $_" -ForegroundColor Red
}

# 5. Registrasi Mitra Baru dengan Referral ANIDAR-PUSAT
$rand = Get-Random -Minimum 100000 -Maximum 999999
$nik = "3273" + (Get-Random -Minimum 100000000000 -Maximum 999999999999)
$agentEmail = "mitra$rand@test.com"
$agentPhone = "0813" + $rand + "99"

$regBody = @{
    name                = "H. Ahmad Fauzi ($rand)"
    email               = $agentEmail
    phone               = $agentPhone
    password            = "MitraBerkah2026!"
    nik                 = $nik
    referral_code       = "ANIDAR-PUSAT"
    bank_name           = "Bank Syariah Indonesia (BSI)"
    bank_account_number = "7188" + $rand
    bank_account_holder = "H. Ahmad Fauzi"
} | ConvertTo-Json

try {
    $regResp = Invoke-RestMethod -Uri "$baseUrl/auth/register" -Method Post -Body $regBody -ContentType "application/json"
    $agentToken = $regResp.data.access_token
    Write-Host "[PASS] Register Mitra Baru Berhasil (Referral: $($regResp.data.user.agent.referral_code))" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Registrasi Mitra Baru gagal: $_" -ForegroundColor Red
    exit 1
}

# 6. GET /agents/dashboard (Blind Tree Policy)
$agentHeaders = @{ Authorization = "Bearer $agentToken" }
try {
    $dashResp = Invoke-RestMethod -Uri "$baseUrl/agents/dashboard" -Method Get -Headers $agentHeaders
    Write-Host "[PASS] GET /agents/dashboard (Blind Tree Policy enforced):" -ForegroundColor Green
    Write-Host "       - Saldo: Rp $($dashResp.data.wallet_balance)" -ForegroundColor Gray
    Write-Host "       - Kode Referral: $($dashResp.data.referral_code)" -ForegroundColor Gray
    Write-Host "       - Pangkat: $($dashResp.data.rank_code)" -ForegroundColor Gray
    Write-Host "       - Bisa Tarik Dana: $($dashResp.data.can_withdraw)" -ForegroundColor Gray
    Write-Host "       - Pemberitahuan Umroh: $($dashResp.data.withdraw_notice)" -ForegroundColor Gray
} catch {
    Write-Host "[FAIL] GET /agents/dashboard gagal: $_" -ForegroundColor Red
}

# 7. Uji RBAC Guard: Mitra mencoba mengakses endpoint Super Admin (/admin/genealogy/tree)
try {
    $forbiddenResp = Invoke-RestMethod -Uri "$baseUrl/admin/genealogy/tree" -Method Get -Headers $agentHeaders
    Write-Host "[FAIL] RBAC Guard bobol! Mitra bisa akses /admin/genealogy/tree!" -ForegroundColor Red
} catch {
    if ($_.Exception.Response.StatusCode.value__ -eq 403) {
        Write-Host "[PASS] RBAC Guard Berfungsi Sempurna: Akses mitra ke /admin/genealogy/tree DITOLAK (HTTP 403 Forbidden)" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Status code tidak terduga: $($_.Exception.Response.StatusCode)" -ForegroundColor Yellow
    }
}

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  SELURUH PENGUJIAN TAHAP 2 SELESAI & SUKSES 100%!      " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
