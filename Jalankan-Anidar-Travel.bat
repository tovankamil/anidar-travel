@echo off
title Anidar Travel - Launcher
setlocal

set "ROOT_DIR=%~dp0"
if "%ROOT_DIR:~-1%"=="\" set "ROOT_DIR=%ROOT_DIR:~0,-1%"

echo ==================================================
echo   Anidar Travel Smart Ecosystem - 1-Click Launcher
echo ==================================================
echo.

REM 1. Cek apakah Backend (port 8080) sudah berjalan
netstat -ano | findstr ":8080 " | findstr "LISTENING" >nul
if %errorlevel%==0 (
    echo [OK] Backend API sudah berjalan di port 8080.
) else (
    echo [START] Menjalankan Backend Go API ^(port 8080^)...
    start "Anidar Travel - Backend API (8080)" cmd /k "cd /d ""%ROOT_DIR%\anidar-backend"" && go run ./cmd/api/main.go"
)

REM 2. Cek apakah Frontend (port 5173) sudah berjalan
netstat -ano | findstr ":5173 " | findstr "LISTENING" >nul
if %errorlevel%==0 (
    echo [OK] Frontend Vite sudah berjalan di port 5173.
) else (
    echo [START] Menjalankan Frontend Vite ^(port 5173^)...
    start "Anidar Travel - Frontend (5173)" cmd /k "cd /d ""%ROOT_DIR%\anidar-frontend"" && npm.cmd run dev -- --port 5173"
)

echo.
echo Menunggu server siap sebelum membuka browser...
timeout /t 4 /nobreak >nul

echo [OPEN] Membuka http://localhost:5173 di browser...
start "" "http://localhost:5173"

echo.
echo Selesai! Jendela ini akan tertutup otomatis dalam 3 detik.
timeout /t 3 /nobreak >nul
endlocal
