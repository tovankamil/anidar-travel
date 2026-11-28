-- ============================================================================
-- ANIDAR TRAVEL SMART ECOSYSTEM - DUMMY 5+ LEVEL HIERARCHY SEED
-- Mencakup seluruh jenjang karir: GM -> ME -> M -> KD -> PB -> CNPB
-- Password Default seluruh akun dummy: Bismillah2026!
-- ============================================================================

DO $$
DECLARE
    v_pwd_hash TEXT := '$2a$10$iI8j99D.n8J6eBq7UaQO/.mR9WcO8yG/q52tK0fA7oYQhM67P10Uq';
    v_pusat_id UUID := 'c0000000-0000-0000-0000-000000000001';

    -- Level 1 (ME)
    u_me1 UUID := 'd1000000-0000-0000-0000-000000000001';
    a_me1 UUID := 'e1000000-0000-0000-0000-000000000001';

    -- Level 2 (M)
    u_m1  UUID := 'd2000000-0000-0000-0000-000000000001';
    a_m1  UUID := 'e2000000-0000-0000-0000-000000000001';

    -- Level 3 (KD)
    u_kd1 UUID := 'd3000000-0000-0000-0000-000000000001';
    a_kd1 UUID := 'e3000000-0000-0000-0000-000000000001';
    u_kd2 UUID := 'd3000000-0000-0000-0000-000000000002';
    a_kd2 UUID := 'e3000000-0000-0000-0000-000000000002';

    -- Level 4 (PB)
    u_pb1 UUID := 'd4000000-0000-0000-0000-000000000001';
    a_pb1 UUID := 'e4000000-0000-0000-0000-000000000001';
    u_pb2 UUID := 'd4000000-0000-0000-0000-000000000002';
    a_pb2 UUID := 'e4000000-0000-0000-0000-000000000002';
    u_pb3 UUID := 'd4000000-0000-0000-0000-000000000003';
    a_pb3 UUID := 'e4000000-0000-0000-0000-000000000003';

    -- Level 5 (CNPB)
    u_cnpb1 UUID := 'd5000000-0000-0000-0000-000000000001';
    a_cnpb1 UUID := 'e5000000-0000-0000-0000-000000000001';
    u_cnpb2 UUID := 'd5000000-0000-0000-0000-000000000002';
    a_cnpb2 UUID := 'e5000000-0000-0000-0000-000000000002';
    u_cnpb3 UUID := 'd5000000-0000-0000-0000-000000000003';
    a_cnpb3 UUID := 'e5000000-0000-0000-0000-000000000003';
    u_cnpb4 UUID := 'd5000000-0000-0000-0000-000000000004';
    a_cnpb4 UUID := 'e5000000-0000-0000-0000-000000000004';
BEGIN
    -- Pastikan hash password sama dengan akun pusat@anidartravel.com
    SELECT password_hash INTO v_pwd_hash FROM users WHERE email = 'pusat@anidartravel.com' LIMIT 1;

    -- Insert Users
    INSERT INTO users (id, name, email, phone, password_hash, role, is_active) VALUES
        (u_me1,   'Ustadz H. Ridwan Kamil',   'me1@anidartravel.com',   '081210000001', v_pwd_hash, 'agent', TRUE),
        (u_m1,    'Hj. Siti Aminah',          'm1@anidartravel.com',    '081210000002', v_pwd_hash, 'agent', TRUE),
        (u_kd1,   'H. Ahmad Fauzi',           'kd1@anidartravel.com',   '081210000003', v_pwd_hash, 'agent', TRUE),
        (u_kd2,   'Ustadzah Nurul Hidayah',   'kd2@anidartravel.com',   '081210000004', v_pwd_hash, 'agent', TRUE),
        (u_pb1,   'Muhammad Yusuf',           'pb1@anidartravel.com',   '081210000005', v_pwd_hash, 'agent', TRUE),
        (u_pb2,   'Dewi Sartika',             'pb2@anidartravel.com',   '081210000006', v_pwd_hash, 'agent', TRUE),
        (u_pb3,   'Hendra Wijaya',            'pb3@anidartravel.com',   '081210000007', v_pwd_hash, 'agent', TRUE),
        (u_cnpb1, 'Aisyah Putri',             'cnpb1@anidartravel.com', '081210000008', v_pwd_hash, 'agent', TRUE),
        (u_cnpb2, 'Rizky Ramadhan',           'cnpb2@anidartravel.com', '081210000009', v_pwd_hash, 'agent', TRUE),
        (u_cnpb3, 'Fajar Nugroho',            'cnpb3@anidartravel.com', '081210000010', v_pwd_hash, 'agent', TRUE),
        (u_cnpb4, 'Salsabila Azzahra',        'cnpb4@anidartravel.com', '081210000011', v_pwd_hash, 'agent', TRUE)
    ON CONFLICT (email) DO NOTHING;

    -- Insert Agents Hierarchy (GM Pusat -> ME -> M -> KD -> PB -> CNPB)
    INSERT INTO agents (id, user_id, upline_id, referral_code, rank_code, has_completed_umrah, wallet_balance, nik, bank_name, bank_account_number, bank_account_holder, status) VALUES
        (a_me1,   u_me1,   v_pusat_id, 'ANIDAR-ME-01',   'ME',   TRUE,  1850000.00, '3273010101800001', 'BSI',     '7001110001', 'RIDWAN KAMIL',     'active'),
        (a_m1,    u_m1,    a_me1,      'ANIDAR-M-01',    'M',    TRUE,  1250000.00, '3273010101820002', 'BSI',     '7001110002', 'SITI AMINAH',      'active'),
        (a_kd1,   u_kd1,   a_m1,       'ANIDAR-KD-01',   'KD',   TRUE,   850000.00, '3273010101850003', 'BSI',     '7001110003', 'AHMAD FAUZI',      'active'),
        (a_kd2,   u_kd2,   a_m1,       'ANIDAR-KD-02',   'KD',   TRUE,   650000.00, '3273010101870004', 'BCA',     '5401110004', 'NURUL HIDAYAH',    'active'),
        (a_pb1,   u_pb1,   a_kd1,      'ANIDAR-PB-01',   'PB',   FALSE,  450000.00, '3273010101900005', 'BSI',     '7001110005', 'MUHAMMAD YUSUF',   'active'),
        (a_pb2,   u_pb2,   a_kd1,      'ANIDAR-PB-02',   'PB',   TRUE,   350000.00, '3273010101910006', 'Mandiri', '1300111006', 'DEWI SARTIKA',     'active'),
        (a_pb3,   u_pb3,   a_kd2,      'ANIDAR-PB-03',   'PB',   FALSE,  250000.00, '3273010101920007', 'BRI',     '0100111007', 'HENDRA WIJAYA',    'active'),
        (a_cnpb1, u_cnpb1, a_pb1,      'ANIDAR-CNPB-01', 'CNPB', FALSE,  100000.00, '3273010101950008', 'BSI',     '7001110008', 'AISYAH PUTRI',     'active'),
        (a_cnpb2, u_cnpb2, a_pb1,      'ANIDAR-CNPB-02', 'CNPB', FALSE,       0.00, '3273010101960009', 'BCA',     '5401110009', 'RIZKY RAMADHAN',   'active'),
        (a_cnpb3, u_cnpb3, a_pb2,      'ANIDAR-CNPB-03', 'CNPB', FALSE,   50000.00, '3273010101970010', 'BSI',     '7001110010', 'FAJAR NUGROHO',    'active'),
        (a_cnpb4, u_cnpb4, a_pb3,      'ANIDAR-CNPB-04', 'CNPB', FALSE,       0.00, '3273010101980011', 'BNI',     '0200111011', 'SALSABILA AZZAHRA','active')
    ON CONFLICT (referral_code) DO NOTHING;
END $$;
