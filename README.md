# Anidar Travel Smart Ecosystem

[![CI & Deploy Anidar Travel](https://github.com/tovankamil/anidar-travel/actions/workflows/deploy.yml/badge.svg)](https://github.com/tovankamil/anidar-travel/actions/workflows/deploy.yml)

**Live Demo**: [https://anidar.tofan.my.id](https://anidar.tofan.my.id) • **OpenAPI / Swagger UI**: [https://anidar.tofan.my.id/docs](https://anidar.tofan.my.id/docs) • **Prometheus Metrics**: [https://anidar.tofan.my.id/metrics](https://anidar.tofan.my.id/metrics)

A Shariah-compliant Umroh Travel & Agency FinTech Ecosystem built with **Go (Gin + GORM + PostgreSQL)** and **React 19 (TypeScript + Vite + Tailwind CSS + Framer Motion)**, engineered to run as a **single Go binary serving both the REST API and the React SPA** without requiring Node.js at runtime.

---

## Key Features

- **5-Pos Zero-Deficit Commission Engine**: Every Rp 1,000,000 Down Payment (DP) is atomically split across 5 balanced accounts (`100%` zero-deficit):
  1. **Pos 1 — Virtual Umroh Savings**: Rp 100,000 (fixed per DP)
  2. **Pos 2 — Merchandise Starter Kit**: Rp 200,000 – Rp 350,000 (dynamic residual buffer)
  3. **Pos 3 — Reward Pool Reserve**: Rp 50,000 (fixed)
  4. **Pos 4 — Direct Sponsor Ujroh (G1)**: Rp 250,000 (fixed)
  5. **Pos 5 — Network Royalty (G2–G5)**: Rp 250,000 – Rp 400,000 (rank-based)
- **6-Tier Agency Hierarchy & Blind Tree Policy**: Ranks `CNPB` → `PB` → `KD` → `M` → `ME` → `GM`, enforcing strict privacy so agents only view direct G1 referrals while Super Admin retains full genealogy oversight.
- **Golden Ka'bah Badge (Syariah Gate) & 24/7 Disbursement**:
  - Agents who have not completed Umroh convert Ujroh into **Umrah Savings**.
  - Verified Umroh alumni (`has_completed_umrah = true`) unlock 24/7 automated bank withdrawals (Rp 0 admin fee for BSI Syariah, Rp 6,500 for other banks).
  - Includes Finance/Super Admin monitoring ledger with status filters, date-range filters, editable pagination, PDF export, and atomic approve/reject with automatic wallet refund.
- **Hybrid Payment Gateway & Official PDF Invoices**:
  - Supports **Virtual Account** (`BSI`, `BCA`, `MANDIRI`, `BRI`, `BNI`), **Dynamic QRIS**, and **Manual ATM/m-Banking Receipt Upload**.
  - Automatically opens an official **Invoice Detail Pop-up** with **A4 PDF Download** (`jsPDF`) and print support.
- **Umroh Packages & Booking Management**:
  - Browse packages by category (`KEAGENAN`, `REGULER`, `VIP`), calculate real-time deductions from Umrah Savings and Ujroh Wallet, and book directly—including Admin booking on behalf of a target user by username/email/referral code.
- **AI Passport OCR (ICAO 9303 MRZ) & Fraud Control Monitor**:
  - Parses 2-line passport MRZ strings, validates the ≥ 6 months expiry compliance rule, and monitors suspicious device/account activity with admin unblock controls.
- **Ibadah Essentials Shop & Logistics Fulfillment**:
  - Product catalog, cart checkout, and dedicated logistics role workflow for shipping status, courier, and tracking number updates.
- **Voice Doa Ka'bah (Offline-First PWA)**:
  - Manasik prayer audio guide with Arabic text, transliteration, translation, Thawaf/Sa'i counter (`0–7`), animated audio waveform, 1-click **Install App (PWA)** prompt, and offline cache support.
- **Member Profile & Self-Service Security**:
  - Dedicated `/profile` portal for partners and members to update personal identity, NIK, bank account details (`PUT /api/v1/auth/profile`), and change passwords (`PUT /api/v1/auth/password`).
- **IT Infrastructure, WAF, DB CRUD & Dynamic RBAC (`/admin/it`)**:
  - **Real-time Server Telemetry & DDoS Monitor**: Live CPU, Goroutines, Process/Host Memory, RPS, Traffic History, Top IPs, and automated DDoS spike alerts.
  - **Web Application Firewall (WAF) & Mitra Threat Attribution**: Detects `SQL_INJECTION`, `XSS_INJECTION`, `PATH_TRAVERSAL`, `SCANNER_PROBE`, `DDOS_FLOOD`, `BRUTE_FORCE_CRACK` (failed login sliding window), `PRIVILEGE_ESCALATION`, and `JWT_TAMPER` (`waf_events`), attributing offending Mitra/user accounts (`user_id`, `username`, `role`) with one-click **Suspend/Unsuspend Account** and manual/automatic IP blocking (`blocked_ips`).
  - **Specific IP Geolocation**: Enriches Top IPs, WAF Events, and Activity Logs with **Country**, **Region/Province**, **City**, and **ISP** via Cloudflare headers and a 24-hour cached GeoIP resolver (`pkg/utils/geoip.go`).
  - **Activity Log & PostgreSQL CRUD Explorer**: Full request audit trail (username, role, IP, latency, status) and safe table browser with row Create/Update/Delete.
  - **Dynamic RBAC Menu Manager (Strictly `admin_it` Only)**: Configures per-role menu permissions (`role_menu_permissions`) for `agent` (Mitra), `jamaah`, `admin_it`, `super_admin`, `logistics`, and `finance`. Mitra menus (`Paket Umroh`, `Pembayaran DP`, `Pencairan & Tabungan`, `Voice Doa Ka'bah`, `Toko Ibadah`) are enabled by default only for Mitra/Jamaah and hidden from Admin roles.
- **Dashboard World Time & Login Experience**:
  - Real-time **Jakarta (WIB)**, **Mekkah (AST)**, and **Madinah (AST)** clocks in the dashboard overview, plus an optimized responsive MP4 background video on `/login`.
- **Production Observability, Idempotency & Security**:
  - **OpenAPI 3.0.3 / Swagger UI** at `/docs` and `/openapi.json`, plus **Prometheus Metrics** at `/metrics`.
  - **HTTP `Idempotency-Key` Middleware** (`24h` replay cache + `409 Conflict` concurrent guard) on financial mutations, **Per-IP Rate Limiting** on auth endpoints, **Structured JSON Logging** (`log/slog` + `X-Request-ID`), and **HTTP Security Headers**.
  - **Trilingual UI (`ID` / `EN` / `AR` العربية + RTL) & IP-Based Default Locale**: Automatic default language detection via `GET /api/v1/public/locale` (`ID` → Indonesian, Saudi/Arab/Madinah → Arabic RTL `dir="rtl"`, others → English), plus segmented `LanguageSwitcher` on Login, Register, and Dashboard.
  - **Anidar Haji & Umroh RAG Chatbot + WhatsApp Handoff (`POST /api/v1/public/chat`)**: Powered by **Gemini `gemini-2.5-flash`** and an **isolated RAG knowledge catalog (Redis Cache + Business KB)** with **zero direct connection to the transactional PostgreSQL database** and strict **read-only / anti-mutation guard**. Answers live package prices, remaining seats, and 5-Pos Ujroh, shows a loading animation while searching, and redirects out-of-scope queries to official **WhatsApp CS (`0822-9230-1999`)**.
  - **Redis User Session & Token Revocation (`internal/cache/redis_session.go`)**: Stores active login sessions in Redis (`anidar:session:*`), revokes tokens on `POST /api/v1/auth/logout`, and enforces revocation in `JWTAuth` middleware (with automatic in-memory fallback if Redis is unavailable locally).
  - **React.lazy** route-based code splitting and full-width tabbed **WAF Events / Blocked IPs Manager** in `/admin/it`.

---

## System Architecture

```mermaid
flowchart LR
    User["Browser / PWA Client"] -->|"HTTPS"| Nginx["Nginx Reverse Proxy"]
    Nginx -->|"proxy_pass :8080"| GoServer["Go Binary (Gin HTTP Server)"]
    GoServer -->|"WAF + RateLimit + Activity Logger"| Middleware["JWT & Dynamic RBAC Middleware"]
    Middleware -->|"/api/v1/*"| Services["Domain Services & Atomicity"]
    GoServer -->|"/* (SPA Fallback)"| ReactDist["React 19 Static Bundle (dist/)"]
    Services -->|"GORM + Row Locking (FOR UPDATE)"| Postgres[("PostgreSQL 16")]
    Services -->|"Async Worker Pool"| Notifier["WhatsApp / e-Receipt Notification Queue"]
    GoServer -->|"/metrics"| Prom["Prometheus Telemetry"]
```

### Dynamic RBAC & Admin IT Security Flow

```mermaid
sequenceDiagram
    participant U as User / Browser
    participant API as Go API (Gin)
    participant RBAC as RBAC Middleware
    participant DB as PostgreSQL

    U->>API: POST /api/v1/auth/login
    API-->>U: JWT (user + role)
    U->>API: GET /api/v1/rbac/my-menus
    API->>DB: Query role_menu_permissions (fallback DefaultRBACMatrix)
    DB-->>API: allowed_menus[]
    API-->>U: Render Sidebar & ProtectedRoute dynamically

    Note over U,DB: Only admin_it can configure RBAC (No super_admin bypass)
    U->>API: PUT /api/v1/admin/it/rbac
    API->>RBAC: RequireStrictRoles("admin_it")
    RBAC-->>API: 200 OK (admin_it) / 403 Forbidden (other roles)
    API->>DB: Upsert role_menu_permissions
```

### Architecture Highlights
- **Single-Runtime Deployment**: Node.js is only used during CI/build time to compile `anidar-frontend/dist`. At runtime, `anidar-backend` serves both `/api/v1/*` JSON endpoints and static React SPA assets via `router.NoRoute` fallback.
- **Clean Architecture (Backend)**:
  - `cmd/api`: Application entrypoint, dependency wiring, and integration test suite.
  - `internal/domain`: Core entities, constants, and request/response DTOs.
  - `internal/repository/postgres`: GORM repositories with pessimistic row-level locking (`FOR UPDATE`).
  - `internal/service`: Transactional business logic (Zero-Deficit split, disbursement, OCR, booking, shop, Admin IT & RBAC).
  - `internal/delivery/http`: Gin HTTP handlers and request validation.
  - `internal/middleware`: JWT authentication, WAF & DDoS guard, Activity Logger, RBAC (`super_admin`, `admin_it`, `finance`, `logistics`, `agent`, `jamaah`), `RequireStrictRoles("admin_it")`, and Syariah Gate enforcement.

---

## Design System (Anidar Warm Cream UI)

Anidar Travel uses a cohesive **Anidar Warm Cream** design system tailored for readability, trust, and Sharia luxury aesthetics:

| Token / Element | Value / Specification | Usage |
| :--- | :--- | :--- |
| **Canvas Background** | `#EFECE3` | Primary application viewport background |
| **Detached Sidebar / Surface** | `#EAE4D6` / `#FBF9F4` | Floating sidebar (`rounded-[24px]`) and elevated table headers |
| **Card Surface** | `#FFFFFF` | Content cards with subtle `#E4DEC9` border and soft warm shadow |
| **Primary Ink / CTA** | `#2A261E` | Headings, primary text, and high-contrast pill buttons |
| **Secondary Muted Ink** | `#6F685A` | Captions, metadata, and table headers |
| **Accent Gold** | `#FDE896` / `#D9A404` | Active navigation pills, Golden Ka'bah highlights, and focus rings |
| **Pastel Status Badges** | `mint` (`#DFF5EA`/`#0F6B46`), `peach` (`#FCE8DF`/`#9E4221`), `amber` (`#FEF3C7`/`#92400E`), `ice` (`#E0F2FE`/`#075985`), `lavender` (`#EDE9FE`/`#5B21B6`) | Transaction status, WAF severity, HTTP status codes, and role badges |
| **Layout & Motion** | Detached floating sidebar (`lg:w-64`), mobile bottom bar, Framer Motion transitions | Responsive desktop + mobile PWA experience |

---

## Project Structure

```text
.
├── .github/workflows/
│   └── deploy.yml                  # CI (Go + Vitest) & automated VPS deployment
├── anidar-backend/
│   ├── cmd/api/                    # Main server & 14 Go integration/security test files
│   ├── db/
│   │   ├── migrations/             # SQL up/down migrations (000001 - 000007)
│   │   └── seeds/                  # Initial & 5-level hierarchy seed scripts
│   ├── internal/
│   │   ├── config/                 # Environment configuration loader
│   │   ├── database/               # PostgreSQL connection & pool setup
│   │   ├── delivery/http/          # REST API handlers
│   │   ├── domain/                 # Domain models & DTOs
│   │   ├── middleware/             # JWT, RBAC, and Umrah-gate middlewares
│   │   ├── repository/postgres/    # PostgreSQL data access layer
│   │   └── service/                # Core business logic & worker pools
│   ├── docker-compose.yml          # Local PostgreSQL 16 container setup
│   ├── go.mod
│   └── .env.example                # Environment variable template
├── anidar-frontend/
│   ├── src/
│   │   ├── __tests__/              # 10 Vitest component & integration test suites
│   │   ├── components/             # Shared UI, badges, route guards, motion components
│   │   ├── data/                   # Offline Manasik prayer dataset
│   │   ├── layouts/                # Responsive warm cream layout & navigation
│   │   ├── lib/                    # Axios client & currency/date formatters
│   │   ├── pages/                  # Feature pages (Dashboard, Packages, Payment, etc.)
│   │   ├── store/                  # Zustand authentication & profile store
│   │   └── types/                  # TypeScript API contracts
│   ├── package.json
│   └── vite.config.ts              # Vite + Tailwind v4 + PWA configuration
├── docs/                           # Technical & business documentation
└── Jalankan-Anidar-Travel.bat      # Windows 1-click local launcher
```

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Backend** | Go 1.26, Gin Web Framework, GORM, PostgreSQL 16 (`pgcrypto`), Redis 7 (`go-redis/v9`), Gemini 2.5 Flash (Isolated RAG), JWT, HMAC-SHA512 Webhooks |
| **Frontend** | React 19, TypeScript, Vite 6, Tailwind CSS v4, Zustand, Axios, Framer Motion, jsPDF, Lucide Icons, Vite PWA |
| **Testing** | Go `testing` + `httptest`, Vitest 3, React Testing Library, `@testing-library/jest-dom` |
| **CI/CD & Infra** | GitHub Actions, Trivy Security Scanner, Nginx Reverse Proxy (HTTP/2 + Gzip), `systemd`, Docker Multi-Stage, AlmaLinux / Linux |

---

## Database Schema & Migrations

SQL migrations are located in `anidar-backend/db/migrations/`:
1. `000001_init_schema.up.sql` — Core tables (`users`, `agents`, `transactions`, `commissions`, `withdrawals`, `savings_accounts`, audit triggers).
2. `000002_passport_and_fraud.up.sql` — Passport MRZ records and anti-fraud device logs.
3. `000003_shop_perlengkapan.up.sql` — Ibadah shop products, orders, and shipping tracking.
4. `000004_umroh_packages_bookings.up.sql` — Umroh packages catalog and jamaah bookings.
5. `000005_admin_it_activity_waf.up.sql` — `activity_logs`, `waf_events`, `blocked_ips`, and `admin_it` user seed.
6. `000006_rbac_menu_permissions.up.sql` — `role_menu_permissions` matrix table and default per-role menu seeds.
7. `000007_waf_geo_mitra_threat.up.sql` — Adds offender attribution (`user_id`, `username`, `role`) and IP Geolocation (`country`, `country_code`, `region`, `city`, `isp`) columns to `waf_events` and `activity_logs`.

---

## Testing & Quality Assurance

### Backend Test Suites (`anidar-backend/cmd/api/`)
- `admin_it_test.go` — Admin IT telemetry, WAF/DDoS IP blocking, activity log filtering, and PostgreSQL CRUD endpoints.
- `api_test.go` — Shared test router, database bootstrap, and core API smoke checks.
- `commission_test.go` — 5-Pos Zero-Deficit split math and G1–G5 rank distribution accuracy.
- `commission_history_test.go` — Admin DP audit history and Agent personal bonus ledger.
- `concurrency_registration_test.go` — Parallel registration and race-condition stress tests.
- `disbursement_test.go` — Golden Ka'bah Gate enforcement, BSI vs non-BSI fee calculation, and webhook/refund atomicity.
- `notification_test.go` — Async notification worker pool and audit log dispatching.
- `passport_fraud_test.go` — ICAO 9303 MRZ parsing, 6-month expiry rule, and fraud unblock flow.
- `payment_gateway_test.go` — VA, Dynamic QRIS, and Manual Finance approval workflows.
- `profile_test.go` — Self-service profile/bank update, bcrypt password change, and re-login verification.
- `rbac_test.go` — Dynamic RBAC `/rbac/my-menus` defaults, strict `admin_it`-only `/admin/it/rbac` enforcement, and matrix updates.
- `security_pentest_test.go` — RBAC boundary checks, JWT tampering, and SQL/payload validation.
- `shop_test.go` — E-commerce checkout and logistics shipping updates.
- `umroh_package_test.go` — Package listing, seat locking (`FOR UPDATE`), and wallet/savings deduction.
- `chatbot_test.go` — Isolated RAG chatbot (package prices & remaining seats), strict read-only DB mutation guard, WhatsApp handoff (`6282292301999`), and Redis session `/auth/logout` token revocation.
- `internal/cache/redis_session_test.go` — Redis session lifecycle, single-token & user-wide revocation, and RAG catalog cache tests.
- `internal/middleware/idempotency_test.go`, `internal/middleware/waf_test.go` & `pkg/utils/geoip_test.go` — HTTP `Idempotency-Key` replay/concurrency guard, WAF SQLi/XSS/brute-force/privilege-escalation/JWT-tamper detection, and GeoIP resolver cache tests.

Run backend tests:
```bash
cd anidar-backend
go test ./...
```

### Frontend Test Suites (`anidar-frontend/src/__tests__/`)
50 automated tests across 12 suites:
- `AdminITPage.test.tsx` — Telemetry KPIs, DDoS banner, GeoIP & ISP display, Mitra offender suspension, full-width WAF/Blocked-IP tabs, Activity Log, and DB CRUD explorer.
- `AnidarChatbot.test.tsx` — Haji & Umrah RAG answers, loading indicator animation, and WhatsApp (`082292301999`) handoff link.
- `LangAndGeoLocale.test.tsx` — IP-based default locale detection (`id`, `ar` RTL, `en`), manual override persistence, and Arabic UI rendering.
- `CommissionHistory.test.tsx` — 5-Pos Zero-Deficit rules, Admin DP bonus modal, and Agent personal bonus history.
- `PassportOcrAndFraud.test.tsx` — MRZ parser UI and Super Admin fraud monitor unblock controls.
- `ProfilePage.test.tsx` — Profile & bank update form, password validation, and `PUT /auth/password` submission.
- `RbacAndBadgeGate.test.tsx` — `ProtectedRoute` RBAC and Golden Ka'bah Badge lock/unlock UI.
- `RbacManager.test.tsx` — Dynamic sidebar menu filtering (hiding Mitra menus from Admin roles), `admin_it`-only RBAC tab visibility, matrix toggling, and `ProtectedRoute` `menuKey` enforcement.
- `ShopAndLogistics.test.tsx` — Cart calculation, checkout, and logistics shipping status form.
- `UmrohPackages.test.tsx` — Package filtering, booking modal calculation, and admin controls.
- `VeylixThemeAndPayment.test.tsx` — Hybrid payment tabs and real-time disbursement fee calculator.
- `VoiceDoaOffline.test.tsx` — Manasik prayer list, Thawaf counter, offline cache, and audio player state.

Run frontend tests & production build:
```bash
cd anidar-frontend
npm ci
npx vitest run --maxWorkers=2
npm run build
```

- **Production Observability & API Standards**:
  - **OpenAPI 3.0.3 / Swagger UI** at `/docs` and `/openapi.json`.
  - **Prometheus Metrics** at `/metrics` (`anidar_http_requests_total`, `anidar_http_errors_total`, `anidar_db_open_connections`, `anidar_uptime_seconds`), restricted to loopback (`127.0.0.1`) or `admin_it` / `super_admin` JWT.
  - **Content-Security-Policy (CSP)** and baseline HTTP security headers (`X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`).
  - **Structured JSON Logging** via `log/slog` with `X-Request-ID` correlation, HTTP security headers, and per-IP rate limiting on `/auth/login` and `/auth/register`.
- **Trilingual UI (`ID` / `EN` / `AR` العربية + RTL)**: Automatic IP-based default language detection + instant language switcher on login, register, and portal header.

---

## Performance, Load Testing (k6) & Server Specifications

### k6 Load Testing (`tests/load/k6-api-loadtest.js`)
The repository includes a reproducible **Grafana k6** load test script targeting public health/system endpoints (`0 → 150 VUs` over 75s) and optional JWT-authenticated API flows (`GET /api/v1/packages`, `GET /api/v1/auth/me`).

Run the load test:
```bash
# Public read ramp (0 -> 150 VUs)
k6 run tests/load/k6-api-loadtest.js

# Full load test including JWT-authenticated endpoints
k6 run -e BASE_URL=https://anidar.tofan.my.id -e AUTH_IDENTIFIER=<email_or_phone> -e AUTH_PASSWORD=<password> tests/load/k6-api-loadtest.js
```

**Measured Production Benchmark (`0 → 150 VUs`, 75s over HTTPS + Cloudflare)**:
| Metric | Measured Result | Threshold | Status |
| :--- | :--- | :--- | :--- |
| **Peak Virtual Users** | `150 VUs` (`17,335` iterations) | — | Pass |
| **Total HTTP Requests** | `34,670` requests | — | Pass |
| **Throughput (RPS)** | **`459.81 req/s`** | — | Pass |
| **Error Rate (`http_req_failed`)** | **`0.00%`** (`0` failed) | `< 1%` | **PASS** |
| **Average Latency** | `44.33 ms` | — | Pass |
| **Latency `p(95)`** | **`55.74 ms`** (`/health` + DB ping: `56.05 ms`) | `< 300 ms` | **PASS** |
| **Latency `p(99)`** | **`74.38 ms`** | `< 800 ms` | **PASS** |

### Server Specifications & Scaling Guide

| Environment | Compute & Memory | Database & Runtime Tuning | Estimated Capacity |
| :--- | :--- | :--- | :--- |
| **Current Production VPS** | **2 vCPU**, **2 GB RAM** (`1.96 GB`, no swap), **19 GB SSD** | Single Go binary + PostgreSQL 16 (`DB_MAX_OPEN_CONNS=25`), Nginx HTTP/2 + Gzip + `keepalive 32`, Cloudflare CDN, `LimitNOFILE=65536`, `somaxconn=4096` | **1,000+ concurrent** static/PWA browsers; **±150–300 concurrent** active API users; **±30–80 write TPS** (`FOR UPDATE` ACID transactions) |
| **Recommended for > 10,000 Users** | **4–8 vCPU**, **8–16 GB RAM**, **80+ GB NVMe SSD** (plus 2–4 GB Swap) | Dedicated/Managed PostgreSQL 16 node (`DB_MAX_OPEN_CONNS=50–100` or **PgBouncer**), **Redis** for distributed `Idempotency-Key` & rate-limiter state, automated daily `pg_dump`/WAL backups | **10,000+ registered users** with **1,000+ concurrent** active API users and **200+ write TPS** |

---

## Local Development Setup

### Option A: One-Command Full-Stack Docker
```bash
docker compose -f docker-compose.full.yml up --build
```
Access the application at `http://localhost:8080`, Swagger UI at `http://localhost:8080/docs`, and Prometheus metrics at `http://localhost:8080/metrics`.

### Option B: Manual Local Setup

1. **Start PostgreSQL** (via Docker Compose or local PostgreSQL 16):
   ```bash
   cd anidar-backend
   docker compose up -d
   ```
2. **Configure Environment**:
   ```bash
   cp .env.example .env
   # Update database, JWT, and port values in .env
   ```
3. **Apply Migrations & Seeds**:
   Execute `db/migrations/*.up.sql` and `db/seeds/*.sql` against your PostgreSQL database.
4. **Build Frontend & Run Single Go Server**:
   ```bash
   cd anidar-frontend
   npm ci && npm run build

   cd ../anidar-backend
   go run ./cmd/api/main.go
   ```
   The Go server automatically detects `../anidar-frontend/dist` and serves both the API and the React application on the configured `SERVER_PORT` (default `8080`).

---

## CI/CD Pipeline

The repository includes `.github/workflows/deploy.yml`:
- **On `pull_request` to `main`**: Runs Go tests, Vitest suites, **Trivy** (`vuln,secret,misconfig`) security scan, and builds both backend and frontend bundles.
- **On `push` to `main`**: Runs all CI checks and Trivy security scan, builds the Linux `amd64` Go binary and static React bundle, transfers artifacts to the target server via SSH/SCP using encrypted GitHub Repository Secrets (`VPS_HOST`, `VPS_USER`, `VPS_PASSWORD`), applies SELinux context, and restarts the `systemd` service.
