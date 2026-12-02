-- Seed tambahan untuk menguji berbagai kondisi data secara manual (curl/Postman).
-- Dijalankan SETELAH migrasi dan seed dasar:
--   make seed && make seed-kasus
--
-- Semua data di sini fiktif. Kode bayar memakai rentang 3171000000000101-119,
-- npwpd P01xxxxx, dan kode insentif berawalan KS, sehingga tidak bentrok dengan
-- data bawaan soal (scripts/seed.sql). Aman dijalankan ulang (ON CONFLICT DO NOTHING).
--
-- Tanggal acuan: hari uji 2026-12-02 (WIB). Jika diuji pada tanggal lain, kasus
-- jatuh tempo dan masa berlaku di bawah perlu disesuaikan. Test otomatis memakai
-- clock palsu, jadi tidak terpengaruh file ini.

INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status) VALUES
-- Potongan dibatasi pokok: KSNOMINAL (Rp100.000) lebih besar dari pokok Rp50.000.
('3171000000000101', '317101000100100101', 'P0100001', 'WP Kasus Pokok Kecil',     2026,    50000, '2026-12-31', 'BELUM_BAYAR'),
-- Batas potongan Rp500.000 per tagihan: KSPERSEN50 dari Rp10.000.000 = Rp5.000.000.
('3171000000000102', '317101000100100102', 'P0100005', 'WP Kasus Batas Potongan',  2026, 10000000, '2026-12-31', 'BELUM_BAYAR'),
-- Jatuh tempo tepat hari uji: belum terlambat, denda 0.
('3171000000000103', '317101000100100103', 'P0100006', 'WP Kasus Jatuh Tempo',     2026,  1000000, '2026-12-02', 'BELUM_BAYAR'),
-- Terlambat 1 hari: dihitung 1 bulan, denda 1% dari pokok.
('3171000000000104', '317101000100100104', 'P0100007', 'WP Kasus Telat 1 Hari',    2026,  1000000, '2026-12-01', 'BELUM_BAYAR'),
-- Terlambat lebih dari 24 bulan: denda berhenti di 24%.
('3171000000000105', '317101000100100105', 'P0100008', 'WP Kasus Telat Maksimal',  2024,  2000000, '2024-01-31', 'BELUM_BAYAR'),
-- WP P0100002 punya dua tagihan: 107 sudah lunas memakai KSPERSEN10, jadi 106
-- harus ditolak INSENTIF_SUDAH_DIPAKAI untuk program yang sama.
('3171000000000106', '317101000100100106', 'P0100002', 'WP Kasus Satu Kali',       2026,  2000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000107', '317101000100100107', 'P0100002', 'WP Kasus Satu Kali',       2026,  3000000, '2026-12-31', 'LUNAS'),
-- Batas min_pokok KSMINPOKOK (Rp500.000): 108 tepat di batas, 109 kurang Rp1.
('3171000000000108', '317101000100100108', 'P0100009', 'WP Kasus Min Pokok Pas',   2026,   500000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000109', '317101000100100109', 'P0100010', 'WP Kasus Min Pokok Kurang',2026,   499999, '2026-12-31', 'BELUM_BAYAR'),
-- Kuota KSKUOTA1 sudah terpakai oleh 110, sehingga 111 ditolak KUOTA_HABIS.
('3171000000000110', '317101000100100110', 'P0100003', 'WP Kasus Kuota Terpakai',  2026,  1000000, '2026-12-31', 'LUNAS'),
('3171000000000111', '317101000100100111', 'P0100011', 'WP Kasus Kuota Habis',     2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
-- Lima WP berbeda untuk rebutan KSKUOTA3 (kuota 3): uji bayar serentak, tepat 3 sukses.
('3171000000000112', '317101000100100112', 'P0100012', 'WP Kasus Rebutan 1',       2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000113', '317101000100100113', 'P0100013', 'WP Kasus Rebutan 2',       2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000114', '317101000100100114', 'P0100014', 'WP Kasus Rebutan 3',       2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000115', '317101000100100115', 'P0100015', 'WP Kasus Rebutan 4',       2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000116', '317101000100100116', 'P0100016', 'WP Kasus Rebutan 5',       2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
-- Satu WP dua tagihan yang belum dibayar: bayar serentak dengan KSPERSEN10,
-- hanya satu yang boleh berhasil (satu WP satu kali per program).
('3171000000000117', '317101000100100117', 'P0100017', 'WP Kasus Dua Tagihan',     2026,  1000000, '2026-12-31', 'BELUM_BAYAR'),
('3171000000000118', '317101000100100118', 'P0100017', 'WP Kasus Dua Tagihan',     2026,  1500000, '2026-12-31', 'BELUM_BAYAR'),
-- Pembulatan persen: 10% dari 333.335 = 33.333,5 dibulatkan ke bawah menjadi 33.333.
('3171000000000119', '317101000100100119', 'P0100018', 'WP Kasus Pembulatan',      2026,   333335, '2026-12-31', 'BELUM_BAYAR')
ON CONFLICT (kode_bayar) DO NOTHING;

-- KSMAKSKECIL baru terasa pada tagihan besar (mis. 102: 10% = Rp1.000.000 dipotong
-- menjadi Rp20.000), karena maks_potongan lebih kecil dari batas Rp500.000.
INSERT INTO program_insentif (kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai) VALUES
('KSPERSEN10',  'Kasus: persen 10% biasa',                 'PERSEN',  10,     NULL,  0,      1000, '2026-01-01', '2027-12-31'),
('KSPERSEN50',  'Kasus: persen 50% kena batas Rp500.000',  'PERSEN',  50,     NULL,  0,      1000, '2026-01-01', '2027-12-31'),
('KSNOMINAL',   'Kasus: nominal Rp100.000',                'NOMINAL', 100000, NULL,  0,      1000, '2026-01-01', '2027-12-31'),
('KSMAKSKECIL', 'Kasus: maks_potongan Rp20.000 < batas',   'PERSEN',  10,     20000, 0,      1000, '2026-01-01', '2027-12-31'),
('KSMINPOKOK',  'Kasus: min_pokok Rp500.000',              'PERSEN',  10,     NULL,  500000, 1000, '2026-01-01', '2027-12-31'),
('KSBELUM',     'Kasus: belum berlaku (mulai 2027)',       'PERSEN',  10,     NULL,  0,      1000, '2027-01-01', '2027-12-31'),
('KSEXPIRED',   'Kasus: kedaluwarsa (sampai 2026-11-30)',  'PERSEN',  10,     NULL,  0,      1000, '2026-01-01', '2026-11-30'),
('KSHARIINI',   'Kasus: berlaku hanya 2026-12-02',         'PERSEN',  10,     NULL,  0,      1000, '2026-12-02', '2026-12-02'),
('KSKUOTA0',    'Kasus: kuota 0, selalu habis',            'PERSEN',  10,     NULL,  0,      0,    '2026-01-01', '2027-12-31'),
('KSKUOTA1',    'Kasus: kuota 1, sudah terpakai 110',      'PERSEN',  10,     NULL,  0,      1,    '2026-01-01', '2027-12-31'),
('KSKUOTA3',    'Kasus: kuota 3 untuk uji serentak',       'PERSEN',  10,     NULL,  0,      3,    '2026-01-01', '2027-12-31')
ON CONFLICT (kode) DO NOTHING;

-- Pembayaran untuk tagihan LUNAS di atas. Setiap tagihan LUNAS wajib punya baris
-- pembayaran (lihat D12), dan baris inilah yang menghabiskan kuota serta jatah WP.
-- Total = pokok - potongan + denda; dibayar sebelum jatuh tempo sehingga denda 0.
INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada) VALUES
('NTPD2611200000101', '3171000000000107', 'P0100002', 'KSPERSEN10', 3000000, 300000, 0, 2700000, '2026-11-20T10:00:00+07:00'),
('NTPD2611200000102', '3171000000000110', 'P0100003', 'KSKUOTA1',   1000000, 100000, 0,  900000, '2026-11-20T11:00:00+07:00')
ON CONFLICT DO NOTHING;
