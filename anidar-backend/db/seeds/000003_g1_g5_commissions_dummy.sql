-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - DUMMY G1-G5 COMMISSIONS & LEDGER SEED
-- Membuat transaksi DP lunas, Pos 1-5, dan distribusi komisi G1-G5
-- untuk setiap mitra yang memiliki upline, serta sample penarikan (WD).
-- Idempotent: aman dijalankan berulang kali (ON CONFLICT DO NOTHING).
-- ============================================================================

DO $$
DECLARE
    v_pkg_id        UUID;
    v_tx_id         UUID;
    v_inv_no        TEXT;
    v_curr_upline   UUID;
    v_lvl           INT;
    v_upline_rank   TEXT;
    v_next_upline   UUID;
    v_amount        NUMERIC(15,2);
    v_comm_type     TEXT;
    v_upgraded_cnt  INT;
    v_pos2_budget   NUMERIC(15,2);
    v_wd_agent_id   UUID;
    v_wd_name       TEXT;
    v_wd_bank       TEXT;
    v_wd_acc        TEXT;
    rec             RECORD;
BEGIN
    SELECT id INTO v_pkg_id FROM packages WHERE code = 'DP-UMROH-1JT' LIMIT 1;
    IF v_pkg_id IS NULL THEN
        RAISE NOTICE 'Package DP-UMROH-1JT not found; skipping G1-G5 dummy seed.';
        RETURN;
    END IF;

    -- Loop setiap mitra aktif yang memiliki upline untuk membuatkan 1 transaksi DP lunas + komisi G1..G5
    FOR rec IN
        SELECT a.id AS agent_id, a.user_id, a.upline_id, a.referral_code, u.name
        FROM agents a
        JOIN users u ON a.user_id = u.id
        WHERE a.upline_id IS NOT NULL
        ORDER BY a.created_at ASC
    LOOP
        v_inv_no := 'INV-DP-G5-' || UPPER(REGEXP_REPLACE(rec.referral_code, '[^A-Za-z0-9]', '', 'g'));

        SELECT id INTO v_tx_id FROM transactions WHERE invoice_no = v_inv_no LIMIT 1;
        IF v_tx_id IS NULL THEN
            v_tx_id := gen_random_uuid();
            INSERT INTO transactions (
                id, invoice_no, user_id, agent_id, package_id, amount,
                payment_method, payment_channel, payment_status, gateway_reference, paid_at, created_at, updated_at
            ) VALUES (
                v_tx_id, v_inv_no, rec.user_id, rec.agent_id, v_pkg_id, 1000000.00,
                'GATEWAY_VA', 'BSI_VA', 'paid', 'SEED-G1G5-' || rec.referral_code,
                CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
            );

            -- Pos 1: Tabungan Umroh (Rp 100.000)
            INSERT INTO savings_accounts (id, user_id, account_number, balance, status, created_at, updated_at)
            VALUES (
                gen_random_uuid(),
                rec.user_id,
                'SAV-' || UPPER(REGEXP_REPLACE(rec.referral_code, '[^A-Za-z0-9]', '', 'g')),
                100000.00,
                'active',
                CURRENT_TIMESTAMP,
                CURRENT_TIMESTAMP
            )
            ON CONFLICT (user_id) DO NOTHING;

            -- Walk G1..G5 upline chain
            v_curr_upline := rec.upline_id;
            v_lvl := 1;
            v_upgraded_cnt := 0;

            WHILE v_curr_upline IS NOT NULL AND v_lvl <= 5 LOOP
                SELECT rank_code, upline_id INTO v_upline_rank, v_next_upline
                FROM agents WHERE id = v_curr_upline LIMIT 1;

                IF v_lvl = 1 THEN
                    v_amount := 250000.00;
                    v_comm_type := 'direct_sponsor';
                ELSIF v_lvl = 2 THEN
                    v_amount := 100000.00;
                    v_comm_type := 'generation_override';
                ELSE
                    v_comm_type := 'generation_override';
                    IF v_upline_rank IN ('KD', 'M', 'ME', 'GM') THEN
                        v_amount := 100000.00;
                        v_upgraded_cnt := v_upgraded_cnt + 1;
                    ELSE
                        v_amount := 50000.00;
                    END IF;
                END IF;

                INSERT INTO commissions (
                    id, transaction_id, beneficiary_agent_id, generation_level,
                    commission_type, amount, is_rank_upgraded, status, created_at
                ) VALUES (
                    gen_random_uuid(), v_tx_id, v_curr_upline, v_lvl,
                    v_comm_type, v_amount, (v_lvl >= 3 AND v_upline_rank IN ('KD', 'M', 'ME', 'GM')),
                    'credited', CURRENT_TIMESTAMP
                );

                v_curr_upline := v_next_upline;
                v_lvl := v_lvl + 1;
            END LOOP;

            -- Pos 2: Merchandise / Koper Starter Kit (350.000 - 50.000 * upgraded_cnt)
            v_pos2_budget := GREATEST(200000.00, 350000.00 - (50000.00 * v_upgraded_cnt));
            INSERT INTO merchandise_orders (
                id, transaction_id, user_id, budget_allocated, package_items, shipping_status, created_at, updated_at
            ) VALUES (
                gen_random_uuid(), v_tx_id, rec.user_id, v_pos2_budget,
                'Koper Kabin Anidar + Kain Ihram / Mukena + Buku Doa Manasik',
                'processing', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
            )
            ON CONFLICT (transaction_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Sample Withdrawal Ter-WD (completed) untuk ME-01 agar Pembukuan menampilkan Ter-WD vs Tersisa
    SELECT a.id, u.name, a.bank_name, a.bank_account_number
    INTO v_wd_agent_id, v_wd_name, v_wd_bank, v_wd_acc
    FROM agents a JOIN users u ON a.user_id = u.id
    WHERE a.referral_code = 'ANIDAR-ME-01' LIMIT 1;

    IF v_wd_agent_id IS NOT NULL THEN
        INSERT INTO withdrawals (
            id, withdrawal_no, agent_id, amount, disbursement_fee, net_amount,
            bank_code, account_number, account_name, gateway_reference, status, completed_at, created_at, updated_at
        ) VALUES (
            gen_random_uuid(), 'WD-DUMMY-2026-001', v_wd_agent_id, 500000.00, 0.00, 500000.00,
            COALESCE(NULLIF(v_wd_bank, ''), 'BSI'), COALESCE(NULLIF(v_wd_acc, ''), '7001110001'),
            v_wd_name, 'SEED-WD-001', 'success', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
        )
        ON CONFLICT (withdrawal_no) DO NOTHING;
    END IF;

    -- Sample Withdrawal Pending (processing) untuk KD-01
    SELECT a.id, u.name, a.bank_name, a.bank_account_number
    INTO v_wd_agent_id, v_wd_name, v_wd_bank, v_wd_acc
    FROM agents a JOIN users u ON a.user_id = u.id
    WHERE a.referral_code = 'ANIDAR-KD-01' LIMIT 1;

    IF v_wd_agent_id IS NOT NULL THEN
        INSERT INTO withdrawals (
            id, withdrawal_no, agent_id, amount, disbursement_fee, net_amount,
            bank_code, account_number, account_name, gateway_reference, status, created_at, updated_at
        ) VALUES (
            gen_random_uuid(), 'WD-DUMMY-2026-002', v_wd_agent_id, 250000.00, 0.00, 250000.00,
            COALESCE(NULLIF(v_wd_bank, ''), 'BSI'), COALESCE(NULLIF(v_wd_acc, ''), '7001110003'),
            v_wd_name, 'SEED-WD-002', 'processing', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
        )
        ON CONFLICT (withdrawal_no) DO NOTHING;
    END IF;
END $$;
