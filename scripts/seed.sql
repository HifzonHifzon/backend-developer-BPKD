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
