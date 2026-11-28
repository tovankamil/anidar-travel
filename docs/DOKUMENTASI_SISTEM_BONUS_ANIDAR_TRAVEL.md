# Dokumentasi Sistem Bonus & Keagenan Anidar Travel

**Versi:** 1.0 Final  
**Tanggal:** 23 November 2026

---

## 1. Pendahuluan

Sistem bonus Anidar Travel menggunakan **dua model yang saling terintegrasi:**

- **Model B** — Skema dasar pembagian komisi berdasarkan posisi generasi (urutan hubungan sponsor). Berlaku untuk setiap transaksi pendaftaran.
- **Model A** — Skema kenaikan bonus bagi upline yang telah memenuhi syarat peringkat karir. Model A memodifikasi alokasi di Model B.

**Prinsip utama:** Total pengeluaran dari setiap DP Rp 1.000.000 selalu tepat Rp 1.000.000. Kenaikan bonus upline yang naik peringkat disubsidi dari anggaran merchandise.

---

## 2. Model B — Alokasi Dana Default

Ketika seorang Calon Pensyiar Baitullah (CNPB) membayar DP Rp 1.000.000, dana dialokasikan ke dua pos utama:

### 2.1 Pos Bonus Generasi — Rp 500.000

| Generasi | Posisi | Bonus |
|:---:|:---|---:|
| G1 | Perekrut Langsung (Direct Sponsor) | Rp 250.000 |
| G2 | Upline 1 tingkat di atas sponsor | Rp 100.000 |
| G3 | Upline 2 tingkat di atas sponsor | Rp 50.000 |
| G4 | Upline 3 tingkat di atas sponsor | Rp 50.000 |
| G5 | Upline 4 tingkat di atas sponsor | Rp 50.000 |
| | **Total Bonus** | **Rp 500.000** |

### 2.2 Pos Operasional — Rp 500.000

| Pos | Nominal | Keterangan |
|:---|---:|:---|
| Tabungan Umroh | Rp 100.000 | Saldo awal tabungan jamaah (tetap) |
| Merchandise | Rp 350.000 | Starter kit: koper, batik, syal, ID card (dinamis) |
| Reward Pool | Rp 50.000 | Cadangan reward prestasi mitra (tetap) |
| **Total Operasional** | **Rp 500.000** | |

### 2.3 Neraca Default

```
Bonus Generasi     Rp  500.000
Tabungan           Rp  100.000
Merchandise        Rp  350.000
Reward Pool        Rp   50.000
─────────────────────────────
TOTAL              Rp 1.000.000  ✓
```

---

## 3. Model A — Jenjang Karir & Syarat Kualifikasi

### 3.1 Daftar Peringkat

| Urutan | Kode | Nama Lengkap | Syarat Kualifikasi |
|:---:|:---:|:---|:---|
| 1 | CNPB | Calon Pensyiar Baitullah | Mendaftar dan membayar DP Rp 1.000.000 |
| 2 | PB | Pensyiar Baitullah | CNPB yang telah diverifikasi dan menerima starter kit |
| 3 | KD | Kepala Daerah | Memiliki minimal **10 PB** di bawah jaringannya |
| 4 | M | Manager | Memiliki minimal **10 KD** di bawah jaringannya |
| 5 | ME | Manager Executive | Memiliki minimal **6 M** di bawah jaringannya |
| 6 | GM | General Manager | Memiliki minimal **2 ME** di bawah jaringannya |

### 3.2 Jalur Karir

```
CNPB → PB → KD → M → ME → GM
       verifikasi  10 PB  10 KD  6 M   2 ME
```

---

## 4. Integrasi Model A ke Model B — Mekanisme Upgrade

### 4.1 Aturan

Upline di posisi **G3, G4, atau G5** yang telah mencapai peringkat **KD, M, ME, atau GM** mendapat kenaikan bonus dari Rp 50.000 menjadi Rp 100.000. Selisih +Rp 50.000 dipotong dari anggaran merchandise.

Posisi G1 dan G2 tidak terpengaruh — tetap Rp 250.000 dan Rp 100.000.

### 4.2 Detail per Generasi

| Generasi | Default | Syarat Upgrade | Setelah Upgrade |
|:---:|---:|:---|---:|
| G1 | Rp 250.000 | — (selalu tetap) | Rp 250.000 |
| G2 | Rp 100.000 | — (selalu tetap) | Rp 100.000 |
| G3 | Rp 50.000 | Berstatus ≥ KD | Rp 100.000 |
| G4 | Rp 50.000 | Berstatus ≥ KD | Rp 100.000 |
| G5 | Rp 50.000 | Berstatus ≥ KD | Rp 100.000 |

### 4.3 Dampak ke Anggaran

| Upline Qualified | Total Bonus | Merchandise | Tabungan | Reward | Total |
|:---:|---:|---:|---:|---:|---:|
| 0 | Rp 500.000 | Rp 350.000 | Rp 100.000 | Rp 50.000 | Rp 1.000.000 |
| 1 | Rp 550.000 | Rp 300.000 | Rp 100.000 | Rp 50.000 | Rp 1.000.000 |
| 2 | Rp 600.000 | Rp 250.000 | Rp 100.000 | Rp 50.000 | Rp 1.000.000 |
| 3 | Rp 650.000 | Rp 200.000 | Rp 100.000 | Rp 50.000 | Rp 1.000.000 |

Neraca selalu seimbang di Rp 1.000.000 pada semua skenario.

---

## 5. Simulasi

### Kasus 1 — Semua upline masih PB (default)

```
G5 (PB)      Rp  50.000
G4 (PB)      Rp  50.000
G3 (PB)      Rp  50.000
G2           Rp 100.000
G1 Sponsor   Rp 250.000
└─ [CNPB Baru] bayar DP Rp 1.000.000

Bonus: 500k | Merchandise: 350k | Tabungan: 100k | Reward: 50k = 1.000k ✓
```

### Kasus 2 — G3 sudah KD (punya 10 PB)

```
G5 (PB)      Rp  50.000
G4 (PB)      Rp  50.000
G3 (KD) ★    Rp 100.000  ← upgrade dari 50k
G2           Rp 100.000
G1 Sponsor   Rp 250.000
└─ [CNPB Baru] bayar DP Rp 1.000.000

Bonus: 550k | Merchandise: 300k | Tabungan: 100k | Reward: 50k = 1.000k ✓
```

### Kasus 3 — G3 = KD, G4 = M, G5 = ME (maksimal)

```
G5 (ME) ★    Rp 100.000  ← upgrade
G4 (M)  ★    Rp 100.000  ← upgrade
G3 (KD) ★    Rp 100.000  ← upgrade
G2           Rp 100.000
G1 Sponsor   Rp 250.000
└─ [CNPB Baru] bayar DP Rp 1.000.000

Bonus: 650k | Merchandise: 200k | Tabungan: 100k | Reward: 50k = 1.000k ✓
```

---

## 6. Logika Distribusi Bonus

```
FUNCTION distribute_bonus(transaction):
    sponsor = transaction.sponsor_agent
    gen_rates = {1: 250000, 2: 100000, 3: 50000, 4: 50000, 5: 50000}
    upgrade_count = 0
    current = sponsor

    FOR gen = 1 TO 5:
        IF current IS NULL:
            BREAK

        amount = gen_rates[gen]
        upgraded = FALSE

        IF gen >= 3 AND current.rank IN ('KD','M','ME','GM'):
            amount = 100000
            upgraded = TRUE
            upgrade_count += 1

        CREDIT current.wallet += amount
        LOG commission(transaction, current, gen, amount, upgraded)
        current = current.upline

    merchandise = 350000 - (upgrade_count * 50000)

    CREATE savings_account(customer, balance=100000)
    CREATE merchandise_order(transaction, budget=merchandise)
    ADD TO reward_pool(50000)

    ASSERT total_spent == 1000000
```

---

## 7. Logika Auto-Upgrade Peringkat

```
FUNCTION check_upgrade(agent):
    rank = agent.rank

    IF rank == 'CNPB' AND agent.verified AND agent.kit_received:
        SET rank = 'PB'

    IF rank == 'PB' AND count_downline(agent, rank>='PB') >= 10:
        SET rank = 'KD'

    IF rank == 'KD' AND count_downline(agent, rank>='KD') >= 10:
        SET rank = 'M'

    IF rank == 'M' AND count_downline(agent, rank>='M') >= 6:
        SET rank = 'ME'

    IF rank == 'ME' AND count_downline(agent, rank>='ME') >= 2:
        SET rank = 'GM'
```

---

## 8. Skema Database

### agents

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| user_id | BIGINT FK | → users |
| upline_id | BIGINT FK | → agents (nullable) |
| rank_id | BIGINT FK | → agent_ranks |
| referral_code | VARCHAR UK | Kode referral unik |
| wallet_balance | DECIMAL | Saldo ujroh |
| status | ENUM | active, inactive, suspended |

### agent_ranks

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| code | VARCHAR | CNPB, PB, KD, M, ME, GM |
| title | VARCHAR | Nama lengkap peringkat |
| required_count | INT | 0, 0, 10, 10, 6, 2 |
| required_rank | VARCHAR | null, null, PB, KD, M, ME |
| level | INT | 1–6 |

### transactions

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| invoice_no | VARCHAR UK | |
| sponsor_id | BIGINT FK | → agents |
| customer_id | BIGINT FK | → users |
| amount | DECIMAL | 1000000 |
| merchandise_allocated | DECIMAL | 200000–350000 (dinamis) |
| payment_status | ENUM | pending, paid, failed |
| paid_at | TIMESTAMP | |

### commissions

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| transaction_id | BIGINT FK | → transactions |
| agent_id | BIGINT FK | → agents |
| generation | TINYINT | 1–5 |
| rank_snapshot | VARCHAR | Peringkat saat transaksi |
| base_amount | DECIMAL | Bonus default |
| final_amount | DECIMAL | Bonus setelah cek upgrade |
| is_upgraded | BOOLEAN | |
| status | ENUM | pending, credited, withdrawn |

### savings_accounts

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| user_id | BIGINT FK | → users |
| account_number | VARCHAR UK | |
| balance | DECIMAL | Awal: 100000 |
| status | ENUM | active, matured, cancelled |

### merchandise_orders

| Kolom | Tipe | Keterangan |
|:---|:---|:---|
| id | BIGINT PK | |
| transaction_id | BIGINT FK | → transactions |
| budget | DECIMAL | 200000–350000 |
| items | TEXT | Daftar item |
| shipping_status | ENUM | processing, shipped, delivered |
