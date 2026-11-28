<#
.SYNOPSIS
    Migration and Database Seed Automation Script for Anidar Travel Smart Ecosystem
.DESCRIPTION
    Runs up/down migrations and seed scripts using psql or docker-compose.
.PARAMETER Action
    Migration action to perform: 'up', 'down', 'seed', 'reset' (down+up+seed), 'status'
.PARAMETER EnvFile
    Path to .env configuration file (default: .env)
#>

param (
    [ValidateSet('up', 'down', 'seed', 'reset', 'status')]
    [string]$Action = 'up',
    [string]$EnvFile = "$PSScriptRoot\..\.env"
)

$ErrorActionPreference = "Stop"

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  ANIDAR TRAVEL - POSTGRESQL MIGRATION RUNNER" -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# 1. Parse .env if exists
$EnvValues = @{}
if (Test-Path $EnvFile) {
    Write-Host "[+] Loading environment from $EnvFile" -ForegroundColor Green
    Get-Content $EnvFile | ForEach-Object {
        $line = $_.Trim()
        if ($line -and -not $line.StartsWith("#") -and $line.Contains("=")) {
            $parts = $line.Split("=", 2)
            $key = $parts[0].Trim()
            $val = $parts[1].Trim().Trim('"').Trim("'")
            $EnvValues[$key] = $val
        }
    }
} else {
    Write-Host "[!] Warning: $EnvFile not found, using default fallback parameters" -ForegroundColor Yellow
}

$DbHost = if ($EnvValues.ContainsKey("DB_HOST")) { $EnvValues["DB_HOST"] } else { "127.0.0.1" }
$DbPort = if ($EnvValues.ContainsKey("DB_PORT")) { $EnvValues["DB_PORT"] } else { "5433" }
$DbUser = if ($EnvValues.ContainsKey("DB_USER")) { $EnvValues["DB_USER"] } else { "postgres" }
$DbPass = if ($EnvValues.ContainsKey("DB_PASSWORD")) { $EnvValues["DB_PASSWORD"] } else { "postgres" }
$DbName = if ($EnvValues.ContainsKey("DB_NAME")) { $EnvValues["DB_NAME"] } else { "anidar_travel_db" }

# Set PGPASSWORD environment variable for psql
$env:PGPASSWORD = $DbPass

# 2. Locate psql executable
$PsqlCmd = "psql"
$PsqlFound = $false

if (Get-Command psql -ErrorAction SilentlyContinue) {
    $PsqlCmd = "psql"
    $PsqlFound = $true
} elseif (Test-Path "C:\laragon\bin\postgresql\pgsql-16\bin\psql.exe") {
    $PsqlCmd = "C:\laragon\bin\postgresql\pgsql-16\bin\psql.exe"
    $PsqlFound = $true
}

if (-not $PsqlFound) {
    Write-Error "[-] psql command not found in PATH or standard Laragon directory. Please install PostgreSQL or verify PATH."
    exit 1
}

$BaseDir = Resolve-Path "$PSScriptRoot\.."
$MigrationsDir = "$BaseDir\db\migrations"
$UpFiles = Get-ChildItem -Path $MigrationsDir -Filter "*.up.sql" | Sort-Object Name
$DownFiles = Get-ChildItem -Path $MigrationsDir -Filter "*.down.sql" | Sort-Object Name -Descending
$SeedFile = "$BaseDir\db\seeds\000001_initial_seeds.sql"

function Execute-SqlFile {
    param ([string]$FilePath, [string]$Description)
    Write-Host "[*] Executing $Description ($FilePath)..." -ForegroundColor Yellow
    if (-not (Test-Path $FilePath)) {
        Write-Error "File not found: $FilePath"
        return
    }
    
    & $PsqlCmd -h $DbHost -p $DbPort -U $DbUser -d $DbName -f $FilePath -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) {
        Write-Error "[-] Failed executing $Description with exit code $LASTEXITCODE"
        exit $LASTEXITCODE
    }
    Write-Host "[✓] Successfully executed $Description" -ForegroundColor Green
}

switch ($Action) {
    'up' {
        foreach ($f in $UpFiles) {
            Execute-SqlFile -FilePath $f.FullName -Description "Schema UP Migration ($($f.Name))"
        }
    }
    'down' {
        foreach ($f in $DownFiles) {
            Execute-SqlFile -FilePath $f.FullName -Description "Schema DOWN Migration ($($f.Name))"
        }
    }
    'seed' {
        Execute-SqlFile -FilePath $SeedFile -Description "Initial Seed Data"
    }
    'reset' {
        Write-Host "[!] Resetting database: DOWN -> UP -> SEED" -ForegroundColor Magenta
        foreach ($f in $DownFiles) {
            Execute-SqlFile -FilePath $f.FullName -Description "Schema DOWN Migration ($($f.Name))"
        }
        foreach ($f in $UpFiles) {
            Execute-SqlFile -FilePath $f.FullName -Description "Schema UP Migration ($($f.Name))"
        }
        Execute-SqlFile -FilePath $SeedFile -Description "Initial Seed Data"
    }
    'status' {
        Write-Host "[*] Inspecting database tables in $DbName..." -ForegroundColor Cyan
        & $PsqlCmd -h $DbHost -p $DbPort -U $DbUser -d $DbName -c "\dt"
    }
}

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  MIGRATION TASK COMPLETED SUCCESSFULLY!" -ForegroundColor Green
Write-Host "==========================================================" -ForegroundColor Cyan
