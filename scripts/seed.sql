-- Development seed data (same as docs/sample-data.json). Apply after migrations:
--   make seed
INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status) VALUES
('3171000000000001', '317101000100100010', 'P0000001', 'Budi Santoso',     2025,  1000000, '2025-08-31', 'BELUM_BAYAR'),
('3171000000000002', '317101000100100020', 'P0000001', 'Budi Santoso',     2025, 12500000, '2025-08-31', 'BELUM_BAYAR'),
('3171000000000003', '317402000200200030', 'P0000002', 'Siti Aminah',      2025,  1234567, '2025-08-31', 'BELUM_BAYAR'),
('3171000000000004', '317402000200200040', 'P0000003', 'CV Maju Jaya',     2025,    85000, '2025-08-31', 'BELUM_BAYAR'),
('3171000000000005', '317505000300300050', 'P0000004', 'PT Sentosa Abadi', 2024,  4200000, '2024-08-31', 'BELUM_BAYAR'),
('3171000000000006', '317505000300300060', 'P0000005', 'Rahmat Hidayat',   2025,   750000, '2025-08-31', 'LUNAS')
ON CONFLICT (kode_bayar) DO NOTHING;

INSERT INTO program_insentif (kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai) VALUES
('PBB10',     'Diskon 10% Bayar Sebelum Jatuh Tempo', 'PERSEN',  10,    NULL,   100000, 50000, '2025-07-01', '2025-08-31'),
('MERDEKA80', 'Potongan Rp80.000 HUT RI',             'NOMINAL', 80000, NULL,   500000, 1000,  '2025-08-01', '2025-08-17'),
('UMKM5',     'Insentif 5% WP UMKM',                  'PERSEN',  5,     250000, 0,      10,    '2025-07-01', '2025-12-31')
ON CONFLICT (kode) DO NOTHING;

-- Sample payment for tagihan 3171000000000006, which is seeded as LUNAS: a paid
-- bill must have its payment row. Paid before the due date, without incentive,
-- so denda and potongan are 0. Values are sample data, not a real transaction.
INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada) VALUES
('NTPD2508150000001', '3171000000000006', 'P0000005', NULL, 750000, 0, 0, 750000, '2025-08-15T10:00:00+07:00')
ON CONFLICT DO NOTHING;

-- Stored response of that payment, so retrying it with the same Idempotency-Key
-- (seed-bayar-0006) and body {"jumlah_bayar":750000} returns the same 201.
-- request_hash is sha256 of the length-prefixed fields "kode_bayar", "-"
-- (no incentive) and "jumlah_bayar", the same fingerprint the API computes.
INSERT INTO idempotency_key (key, kode_bayar, request_hash, status_code, response_body) VALUES
('seed-bayar-0006', '3171000000000006',
 encode(sha256(convert_to('16:3171000000000006|1:-|6:750000|', 'UTF8')), 'hex'),
 201,
 '{"ntpd":"NTPD2508150000001","kode_bayar":"3171000000000006","kode_insentif":null,"pokok":750000,"potongan":0,"denda":0,"total_bayar":750000,"dibayar_pada":"2025-08-15T10:00:00+07:00"}')
ON CONFLICT DO NOTHING;
