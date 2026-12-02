# DECISIONS.md

Catat setiap keputusan penting, terutama saat requirement tidak jelas, saling
bertentangan, atau tidak cocok dengan data. Satu entri per keputusan.

## Riwayat commit

Commit kode dan test beserta keputusan yang terkait (commit `docs` tidak dicatat).

| Commit | Pesan | Keputusan |
| --- | --- | --- |
| 78adcce | fix(insentif): sertakan hari terakhir pada masa berlaku program | D1 |
| 178e832 | test(insentif): uji batas inklusif masa berlaku program | D1 |
| 6b6e7b2 | feat(insentif): tambah perhitungan potongan dan evaluasi aturan program | D8 |
| 3b7cce3 | test(insentif): uji potongan dan urutan pengecekan program | D8 |
| caeecf7 | feat(db): tambah tabel pembayaran dan idempotency_key | D4, D5, D6, D12 |
| 8f8ac98 | feat(tagihan): tambah error sudah lunas dan lock baris tagihan | D4 |
| 35952ed | feat(insentif): tambah endpoint POST /insentif/validasi | D7, D10 |
| 9a50bf1 | test(insentif): uji endpoint validasi insentif | D7 |
| 831acc2 | feat(httpx): tambah WriteRawJSON untuk mengulang response tersimpan | D5 |
| e00c7ba | feat(pembayaran): tambah pencatatan pembayaran dengan idempotency | D3, D4, D5, D6, D10 |
| 08c8d42 | feat(server): daftarkan endpoint POST /tagihan/{kode_bayar}/bayar | D2, D3 |
| 5ed4b9a | test(pembayaran): uji perilaku dasar endpoint bayar | D5, D10 |
| 56d5754 | test(pembayaran): uji concurrency kuota, WP, dan pembayaran ganda | D4 |
| 5cc8d53 | fix(pembayaran): cegah ntpd terpotong setelah urutan 7 digit | D6 |
| 060ab9c | test(pembayaran): uji ntpd tetap unik melewati urutan 7 digit | D6 |
| 46c25fd | chore(db): lengkapi seed dengan pembayaran dan idempotency_key | D12 |
| ed4e6c1 | feat(httpx): perjelas validasi body JSON dan tolak data sisa | D13 |
| 1967f49 | test(httpx): uji pesan validasi body JSON | D13 |
| 4b21e6d | feat(insentif): perjelas pesan validasi field di endpoint validasi dan bayar | D13 |
| 0c4ef59 | test(insentif): uji pesan validasi field di validasi dan bayar | D13 |
| 9cb5d99 | feat(insentif): bersihkan spasi di tepi kode pada validasi dan bayar | D14 |
| 2ef1794 | test(insentif): uji sanitasi spasi pada kode di validasi dan bayar | D14 |
| beaeb04 | feat(httpx): ubah panic handler menjadi response 500 standar | D15 |
| 372f515 | test(httpx): uji middleware Recover untuk panic handler | D15 |
| 2b89a24 | feat(pembayaran): ulangi transaksi saat deadlock dan batasi waktu lock | D16 |
| 0d0d1b3 | test(pembayaran): uji retry deadlock dan timeout lock transaksi bayar | D16 |
| ff9b4b1 | feat(insentif): baca data validasi dalam satu snapshot read-only | D16 |
| 18115ed | test(insentif): uji validasi tidak membaca keadaan campuran saat bayar | D16 |
| 62a67ea | chore(db): tambah seed kasus uji untuk berbagai kondisi data | D13 |
| 5655959 | test(httpx): uji pemetaan status error, replay response, dan DecodeJSON | D11 |

## Template

### D1 — Judul singkat

- **Masalah:** apa yang tidak jelas / bertentangan, dan di mana kamu menemukannya
- **Opsi:** opsi yang kamu pertimbangkan
- **Keputusan:** apa yang kamu pilih
- **Alasan:** kenapa, termasuk risiko atau hal yang perlu dikonfirmasi ke stakeholder

---

### D1 — `Program.Aktif` salah memperlakukan hari terakhir program

- **Masalah:** `Aktif` memakai `tanggal.Before(BerlakuSampai)`, jadi pada tanggal `berlaku_sampai` program dianggap kedaluwarsa. Requirements §4 menyebut program berlaku "sampai dengan" `berlaku_sampai`. Test lama (`TestProgramAktif`) tidak menguji hari terakhir, sehingga bug ini lolos.
- **Opsi:** (a) membiarkan, karena test lama hijau; (b) mengubah test lama; (c) memperbaiki kode dan menambah test baru di file terpisah.
- **Keputusan:** (c). `CekBerlaku` dibuat inklusif di kedua ujung dan membedakan `INSENTIF_BELUM_BERLAKU` dari `INSENTIF_KEDALUWARSA`; `Aktif` memanggilnya. Test lama tidak diubah (lihat `berlaku_test.go`).
- **Alasan:** requirements adalah sumber kebenaran bila kode berbeda. Hari terakhir program adalah hari dengan lalu lintas terpadat, jadi bug ini paling merugikan justru di situ (mis. `MERDEKA80` pada 17 Agustus).

### D2 — Format error dan bentuk endpoint mengikuti soal, bukan pedoman internal

- **Masalah:** pedoman kerja internal meminta format `{success, message, data, meta}` dan path `/api/v1/...`. Soal (requirements §2 dan §7, AGENTS.md) mewajibkan `{"error":{"code","message"}}` dan path `/insentif/validasi`; AGENTS.md melarang mengubah format response yang sudah ada.
- **Opsi:** (a) ikuti pedoman internal untuk semua endpoint; (b) ikuti soal.
- **Keputusan:** (b). Dikonfirmasi oleh peserta sebelum pengerjaan.
- **Alasan:** mengubah format endpoint yang ada akan merusak test yang ada dan kontrak dengan gateway bank. Rate limiter dari pedoman internal juga tidak dikerjakan karena tidak diminta soal dan fondasinya tidak ada di repo.

### D3 — Pembayaran ditaruh di paket baru `internal/pembayaran`

- **Masalah:** AGENTS.md meminta satu paket per domain. Endpoint bayar butuh logika insentif, sedangkan `insentif` sudah meng-import `tagihan` (untuk denda dan model). Menaruh bayar di `tagihan` menimbulkan import cycle.
- **Opsi:** (a) bayar di `tagihan` dengan memindahkan logika bersama; (b) paket baru `pembayaran` yang meng-import keduanya.
- **Keputusan:** (b). Arah dependensi: `pembayaran → insentif → tagihan`.
- **Alasan:** pembayaran memang domain tersendiri (tabel, aturan, dan kode error sendiri), dan tidak perlu refactor besar. Route tetap `/tagihan/{kode_bayar}/bayar` sesuai soal.

### D4 — Konkurensi: transaksi tunggal dengan urutan lock tetap

- **Masalah:** kuota adalah batas keras dan ribuan request datang bersamaan, sedangkan "cek kuota lalu insert" tanpa lock memungkinkan semua request melihat sisa kuota yang sama. Hal yang sama berlaku untuk "satu WP satu kali" dan pembayaran ganda satu tagihan.
- **Opsi:** (a) transaksi `SERIALIZABLE` dengan retry; (b) kolom counter kuota yang di-update atomik; (c) lock baris pesimistik dengan urutan tetap.
- **Keputusan:** (c). Urutan: advisory lock per `Idempotency-Key` → `tagihan FOR UPDATE` → `program_insentif FOR UPDATE`. Pemakaian dihitung dari tabel `pembayaran` di dalam lock. Indeks unik `(npwpd, kode_insentif)` dan `UNIQUE(kode_bayar)` menjadi pengaman terakhir.
- **Alasan:** paling sederhana dan mudah dibuktikan benar; urutan tetap mencegah deadlock; tidak butuh retry. Test concurrency membuktikannya: tanpa `FOR UPDATE` pada program, 12 dari 12 request lolos pada kuota 3.
- **Pengukuran:** `count(*)` pemakaian program pada 49.000 pembayaran memakan sekitar 8 ms (index-only scan); pengecekan "WP sudah pakai" 0,03 ms lewat indeks unik. Tabel counter kuota sengaja TIDAK dibuat: hasilnya sama, tetapi counter bisa tidak sinkron dengan `pembayaran` (sumber kebenaran) bila ada baris yang masuk tanpa melalui endpoint ini.
- **Risiko:** semua pembayaran yang memakai program yang sama berjalan serial. Transaksinya pendek, tetapi untuk puluhan ribu pembayaran per detik pada satu program perlu counter terpecah (shard). Perlu dikonfirmasi ke stakeholder berapa beban puncak sebenarnya.

### D5 — Semantik idempotency

- **Masalah:** requirements menyebut hanya response sukses disimpan, tetapi tidak merinci urutannya terhadap pengecekan lain, atau apa yang dimaksud "body yang sama".
- **Keputusan:**
  - Kunci idempotency ditulis di transaksi yang sama dengan pembayaran, jadi request gagal otomatis tidak tersimpan.
  - Request diidentifikasi oleh sidik jari SHA-256 dari `kode_bayar`, `kode_insentif` (null berbeda dari kode), dan `jumlah_bayar`. Perbedaan salah satunya dengan key yang sama menghasilkan `IDEMPOTENCY_KEY_DIPAKAI`.
  - Pencarian key dilakukan SEBELUM cek tagihan, supaya retry atas pembayaran yang sudah sukses tetap mengembalikan response yang sama walaupun tagihan sudah `LUNAS` (bukan `TAGIHAN_SUDAH_LUNAS`).
  - Body response disimpan sebagai teks dan ditulis ulang apa adanya (`httpx.WriteRawJSON`), jadi status, body, dan `ntpd` identik byte per byte.
  - Urutan validasi input: format `kode_bayar` di path → header `Idempotency-Key` → body.
- **Alasan:** melindungi dari retry gateway tanpa menutup kemungkinan koreksi bila request pertama gagal. Pengecekan key lebih dulu menghindari 409 palsu pada retry sah.

### D6 — Format dan sumber `ntpd`

- **Masalah:** soal hanya memberi contoh `NTPD2509010000001` (NTPD + 6 digit tanggal + 7 digit urut) dan data 2024 memperlihatkan nomor urut yang tidak mulai dari 1 tiap hari.
- **Keputusan:** `NTPD` + `yymmdd` (tanggal WIB) + nomor urut 7 digit dari satu sequence PostgreSQL global (`ntpd_seq`), dipadatkan dengan nol di kiri.
- **Alasan:** sequence menjamin unik tanpa lock tambahan. Padding nol tidak boleh memotong: `lpad` memotong angka lebih dari 7 digit sehingga `ntpd` bisa kembar mulai pembayaran ke-10.000.000 (terbukti di test), jadi dipakai `repeat('0', ...)`; nomor lebih dari 7 digit menjadi lebih panjang, bukan terpotong. Nomor boleh loncat bila transaksi di-rollback; yang dituntut hanya unik. Jika BPKD ingin urutan per hari tanpa celah, itu perlu keputusan stakeholder.

### D7 — Validasi tidak memesan kuota

- **Masalah:** `POST /insentif/validasi` read-only, sehingga hasilnya bisa lulus tetapi pembayaran sesudahnya tetap gagal `KUOTA_HABIS` atau `INSENTIF_SUDAH_DIPAKAI` bila ada pembayaran lain yang masuk di antaranya.
- **Keputusan:** validasi hanya melaporkan keadaan saat itu; keputusan final selalu ada di endpoint bayar di bawah lock. Kuota dihitung dari jumlah baris `pembayaran` yang memakai program; `kuota = 0` berarti selalu habis.
- **Alasan:** requirements menyatakan validasi tidak boleh mengubah data apa pun.

### D8 — Aturan potongan dan pembulatan

- **Keputusan:** persen dibulatkan ke bawah ke Rupiah penuh, dihitung sebagai `pokok/100*nilai + (pokok%100)*nilai/100` agar sama dengan `pokok*nilai/100` tanpa overflow `int64` dan tanpa `float`. Potongan dibatasi `min(hitungan, Rp500.000, maks_potongan bila ada, pokok)`. Denda tetap dihitung dari pokok penuh sebelum potongan (fungsi `HitungDenda` yang sudah ada tidak diubah).
- **Alasan:** requirements §4 aturan 1-3 dan 7; AGENTS.md melarang `float64` untuk uang.

### D9 — Data `riwayat_pembayaran_2024` tidak diimpor

- **Masalah:** sample-data memuat riwayat 2024 dengan kode `PBB2024` (program yang tidak ada di tabel `program_insentif`). `P0000001` tercatat memakai `PBB2024` dua kali, yang bertentangan dengan "satu kali per program" bila itu program yang sama. Timestamp UTC `2024-08-31T17:20:31Z` sebenarnya sudah 1 September 2024 di WIB.
- **Keputusan:** tidak diimpor dan tidak dipakai untuk menghitung kuota atau pemakaian WP. Aturan "satu kali" hanya berlaku di antara pembayaran yang tercatat lewat endpoint ini.
- **Alasan:** program 2024 sudah berakhir dan bukan bagian tugas. Perlu dikonfirmasi ke stakeholder apakah riwayat sistem lama harus dibawa dan bagaimana menyelesaikan pemakaian ganda `P0000001`.

### D10 — Detail validasi input

- **Keputusan:** `kode_insentif` boleh tidak ada atau `null` di endpoint bayar (tanpa insentif); string kosong atau berformat salah adalah `VALIDASI_GAGAL`. Format kode: huruf, angka, `-`, `_`, maksimal 32 karakter; kode yang formatnya benar tetapi tidak ada adalah 404. `jumlah_bayar` wajib, bilangan bulat, dan tidak negatif; `0` diizinkan karena potongan boleh sama dengan pokok sehingga total bisa 0. Field tak dikenal ditolak (perilaku `DecodeJSON` yang sudah ada). `dibayar_pada` dipotong ke detik dalam offset WIB.
- **Alasan:** requirements §7 hanya menyebut "format kode bayar, field wajib, tipe salah" sebagai `VALIDASI_GAGAL`; sisanya mengikuti pola kode yang ada.

### D11 — Status code setiap API dan alasannya

- **Masalah:** requirements §7 menetapkan kode error per kasus, tetapi tidak menjelaskan arti tiap kelompok status, status untuk replay idempotency, ataupun kasus di luar tabel (kegagalan server, route atau method salah, body terlalu besar).
- **Keputusan:** status ditentukan oleh `Kind` pada `apperr` dan dipetakan di satu tempat (`httpx.statusFor`); handler tidak menulis status error sendiri. Arti tiap kelompok:
  - **400** — request itu sendiri rusak: JSON tidak valid, field tak dikenal, tipe salah, format `kode_bayar`/`kode_insentif`/`jumlah_bayar` salah, atau header `Idempotency-Key` hilang atau salah format. Mengulang request yang sama pasti gagal lagi.
  - **404** — sumber daya yang dirujuk tidak ada (tagihan atau program).
  - **409** — request sah, tetapi bertabrakan dengan keadaan data saat ini (sudah lunas, WP sudah pakai program, kuota habis). Hasilnya bisa berubah seiring waktu.
  - **422** — request sah secara format, tetapi melanggar aturan bisnis (di luar masa berlaku, di bawah minimum pokok, jumlah tidak sesuai, key idempotency dipakai untuk request lain).
  - **500** — kesalahan di sisi server; body selalu `INTERNAL_ERROR` tanpa detail, sedangkan penyebab asli hanya masuk log.

| Endpoint | Sukses | Error |
| --- | --- | --- |
| `GET /tagihan/{kode_bayar}` (sudah ada) | 200 | 400 `VALIDASI_GAGAL`; 404 `TAGIHAN_TIDAK_DITEMUKAN` |
| `POST /insentif/validasi` | 200 | 400 `VALIDASI_GAGAL`; 404 `TAGIHAN_TIDAK_DITEMUKAN`, `INSENTIF_TIDAK_DITEMUKAN`; 409 `TAGIHAN_SUDAH_LUNAS`, `INSENTIF_SUDAH_DIPAKAI`, `KUOTA_HABIS`; 422 `INSENTIF_BELUM_BERLAKU`, `INSENTIF_KEDALUWARSA`, `POKOK_DI_BAWAH_MINIMUM` |
| `POST /tagihan/{kode_bayar}/bayar` | 201 | 400 `VALIDASI_GAGAL`, `IDEMPOTENCY_KEY_WAJIB`; 404 dan 409 seperti validasi; 422 seperti validasi ditambah `JUMLAH_TIDAK_SESUAI`, `IDEMPOTENCY_KEY_DIPAKAI` |

- **Hal yang tidak ada di tabel requirements dan keputusan saya:**
  - **Replay idempotency tetap 201**, bukan 200, karena requirements meminta status dan body yang sama persis dengan response pertama.
  - **Body lebih dari 1 MiB menghasilkan 400 `VALIDASI_GAGAL`** (perilaku `DecodeJSON` yang sudah ada), bukan 413, karena tidak ada kode 413 di requirements.
  - **500 `INTERNAL_ERROR`** muncul untuk kegagalan tak terduga (mis. database mati); pesannya tidak membocorkan detail internal.
  - **404 untuk route yang tidak ada dan 405 untuk method yang salah** masih memakai jawaban bawaan `net/http` (teks biasa, 405 menyertakan header `Allow`), bukan format `{"error":{...}}`, karena requirements tidak memberi kode untuk kasus ini. Bisa diseragamkan bila stakeholder menyetujui kode barunya.
- **Alasan:** pembagian ini membuat klien (gateway bank) tahu tindakan yang tepat tanpa membaca pesan: 400 perbaiki request, 404 periksa rujukan, 409 data sudah berubah sehingga jangan diulang buta, 422 aturan bisnis tidak terpenuhi, 500 aman di-retry dengan `Idempotency-Key` yang sama.

### D12 — Mengapa perlu tabel `pembayaran`, `idempotency_key`, dan sequence `ntpd_seq`

- **Masalah:** skema bawaan hanya punya `tagihan` dan `program_insentif`. Endpoint bayar harus mencatat pembayaran, menjaga kuota dan "satu WP satu kali", memberi `ntpd` unik, dan mengembalikan response yang sama untuk retry. Semua itu butuh tempat menyimpan data. AGENTS.md melarang mengubah kolom tabel yang sudah ada, tetapi mengizinkan tabel baru lewat migrasi baru.
- **Opsi dan keputusan per objek** (semuanya di `migrations/002_pembayaran.sql`):
  - **`pembayaran`** — satu baris per pembayaran sukses, sekaligus bukti bayar (`ntpd`, pokok, potongan, denda, total, waktu).
    - *Kenapa perlu:* `tagihan.status = LUNAS` tidak mencatat berapa yang dibayar, kapan, atau insentif apa yang dipakai. Kuota dan "satu WP satu kali" hanya bisa dijawab dari catatan pembayaran, bukan dari status tagihan.
    - *Kenapa bukan kolom tambahan di `tagihan` atau counter di `program_insentif`:* mengubah tabel bawaan dilarang, dan counter bisa tidak sinkron dengan kenyataan. Dengan `pembayaran` sebagai satu-satunya sumber kebenaran, kuota selalu dihitung dari data nyata (lihat D4).
    - *Pengaman di database:* `UNIQUE(kode_bayar)` (satu tagihan satu pembayaran), indeks unik parsial `(npwpd, kode_insentif)` (satu WP satu kali per program), dan `CHECK total = pokok - potongan + denda`. Jika kode aplikasi suatu saat keliru, database tetap menolak data yang salah.
  - **`idempotency_key`** — menyimpan status dan body response sukses beserta sidik jari request.
    - *Kenapa perlu:* gateway bank mengulang request saat timeout dan requirements menuntut response identik, termasuk `ntpd` yang sama. Response harus disimpan persis seperti aslinya, tidak bisa dihitung ulang.
    - *Kenapa tabel di database, bukan cache memori atau Redis:* ditulis dalam transaksi yang sama dengan pembayaran, sehingga keduanya berhasil atau gagal bersama (requirements: hanya response sukses disimpan). Tetap berlaku setelah server restart dan bila ada lebih dari satu instance, serta tidak menambah dependency (dilarang tanpa alasan).
  - **`ntpd_seq`** — sequence PostgreSQL untuk bagian urut `ntpd`.
    - *Kenapa perlu:* `ntpd` harus unik per pembayaran. Sequence menjamin itu tanpa lock tambahan, sedangkan membuat nomor di aplikasi (mis. `max()+1`) bisa kembar saat request bersamaan. Detail format ada di D6.
- **Seed (`scripts/seed.sql`):** ditambah satu pembayaran contoh dan satu kunci idempotency untuk tagihan `3171000000000006`.
  - *Kenapa:* tagihan itu bawaan soal berstatus `LUNAS` tanpa baris pembayaran, yaitu data tidak konsisten. Dengan seed ini setiap tagihan `LUNAS` punya bukti bayar, dan replay idempotency bisa dicoba langsung (key `seed-bayar-0006`).
  - *Batasan:* nilainya data contoh, bukan transaksi nyata. Riwayat 2024 tetap tidak di-seed (D9).
- **Yang sengaja tidak dibuat:** tabel counter kuota (D4), tabel riwayat 2024 (D9), dan tabel log atau audit karena tidak diminta requirements.

### D13 — Seed kasus uji terpisah di `scripts/seed_kasus.sql`

- **Masalah:** seed bawaan soal (`scripts/seed.sql`, setara `docs/sample-data.json`) hanya 6 tagihan dan 3 program. Banyak aturan requirements tidak bisa dicoba tanpa menyiapkan data sendiri: kuota habis, satu WP dua tagihan, program belum berlaku, `maks_potongan` lebih kecil dari batas, pokok tepat di `min_pokok`, dan sebagainya. Selain itu, ketiga program bawaan sudah berakhir pada tanggal uji (2026-12-02) kecuali `UMKM5`, sehingga hampir semua kasus berakhir `INSENTIF_KEDALUWARSA`.
- **Keputusan:** data tambahan ditaruh di file baru `scripts/seed_kasus.sql` dengan target `make seed-kasus`, dijalankan setelah `make seed`. Isinya 19 tagihan (`3171000000000101`-`119`, npwpd `P01xxxxx`), 11 program berawalan `KS`, dan 2 pembayaran untuk tagihan `LUNAS`. Setiap kelompok data diberi komentar tentang kasus yang diuji.
- **Kenapa file terpisah, bukan menambah `seed.sql`:** `seed.sql` mengaku setara `docs/sample-data.json` (data bawaan soal). Mencampur data buatan sendiri membuat klaim itu tidak benar dan menyulitkan membedakan data soal dari data uji. Kode dan npwpd memakai rentang/awalan sendiri agar tidak bentrok. `ON CONFLICT DO NOTHING` membuatnya aman diulang.
- **Kenapa bukan migrasi:** migrasi dijalankan di semua lingkungan, sedangkan ini data uji yang tidak boleh ikut ke produksi (sejalan dengan seeder tanpa akun atau password).
- **Kenapa pembayaran ikut di-seed:** kuota dan "satu WP satu kali" dihitung dari tabel `pembayaran` (D4, D12). Kasus `KUOTA_HABIS` dan `INSENTIF_SUDAH_DIPAKAI` hanya bisa muncul jika ada baris pembayaran yang memakai program. Total pembayaran dibuat konsisten (`pokok - potongan + denda`) agar lolos `CHECK` tabel.
- **Dampak ke test:** tidak ada. Test otomatis membuat datanya sendiri dengan clock palsu dan tidak membaca file ini (`make test` tetap lulus).
- **Batasan:**
  - Kasus jatuh tempo dan masa berlaku mengacu ke tanggal 2026-12-02 (WIB); pada tanggal lain sebagian hasil berubah (mis. `KSHARIINI`, tagihan `103`/`104`).
  - Kasus `KSKUOTA3` (kuota 3 untuk 5 WP), serta tagihan `117` dan `118` (satu WP, dua tagihan), dipakai untuk uji bayar serentak. Ini mengubah data begitu dijalankan, jadi ulangi `make db-down && make db-up`, `make seed`, `make seed-kasus` sebelum mencoba lagi.
  - Hasil `POST /insentif/validasi` untuk semua kasus sudah dicoba lewat `curl` dan sesuai harapan. Contoh: 102 dengan `KSPERSEN50` dipotong Rp500.000, 105 terkena denda 24% (Rp480.000), 119 dibulatkan ke 33.333.
- **Contoh kasus untuk dicoba** (setelah `make seed && make seed-kasus`, tanggal uji 2026-12-02). Semuanya `POST /insentif/validasi` dengan `kode_bayar` dan `kode_insentif` berikut:

| Tagihan | Program | Hasil yang diharapkan |
| --- | --- | --- |
| `...101` (pokok 50.000) | `KSNOMINAL` | potongan 50.000 (dibatasi pokok), total 0 |
| `...102` (pokok 10.000.000) | `KSPERSEN50` | potongan 500.000 (batas Peraturan) |
| `...102` | `KSMAKSKECIL` | potongan 20.000 (`maks_potongan` lebih kecil) |
| `...103` (jatuh tempo hari ini) | `KSPERSEN10` | denda 0 |
| `...104` (telat 1 hari) | `KSPERSEN10` | denda 10.000 |
| `...105` (telat lebih dari 24 bulan) | `KSPERSEN10` | denda 480.000 (maksimal 24%) |
| `...106` | `KSPERSEN10` | 409 `INSENTIF_SUDAH_DIPAKAI` |
| `...107` | `KSPERSEN10` | 409 `TAGIHAN_SUDAH_LUNAS` |
| `...108` (pokok 500.000) | `KSMINPOKOK` | 200, potongan 50.000 |
| `...109` (pokok 499.999) | `KSMINPOKOK` | 422 `POKOK_DI_BAWAH_MINIMUM` |
| `...111` | `KSKUOTA1` | 409 `KUOTA_HABIS` |
| `...119` (pokok 333.335) | `KSPERSEN10` | potongan 33.333 (dibulatkan ke bawah) |
| `...101` | `KSBELUM` / `KSEXPIRED` | 422 `INSENTIF_BELUM_BERLAKU` / `INSENTIF_KEDALUWARSA` |

- **Uji bayar serentak (sudah dicoba):** lima WP (`...112`-`116`) membayar bersamaan dengan `KSKUOTA3` menghasilkan tepat 3 respons 201 dan 2 respons 409 `KUOTA_HABIS`, dan tabel `pembayaran` berisi 3 baris untuk program itu.

### D13 — Validasi input: pesan jelas per kasus, tanpa mengubah kode dan status

- **Masalah:** semua kegagalan membaca body berujung pesan yang sama, "Body request bukan JSON yang valid", termasuk untuk JSON yang sebenarnya valid tetapi memuat field salah ketik atau tipe salah. Pemanggil tidak tahu apa yang harus diperbaiki. Di handler, satu pesan juga dipakai untuk dua kasus berbeda (mis. `jumlah_bayar` "wajib diisi dan tidak boleh negatif"). Body dengan sisa data sesudah objek pertama (`{...}{...}`) diam-diam diterima.
- **Opsi:** (a) membiarkan; (b) menambah field `errors` per field pada body error; (c) memperjelas isi `message` saja.
- **Keputusan:** (c). Format error tetap `{"error":{"code","message"}}`, kode tetap `VALIDASI_GAGAL`, status tetap 400. Yang berubah hanya teks pesan, yang kini menyebut kasusnya: body kosong, terlalu besar, bukan objek, field tak dikenal, tipe field salah, data sisa, field wajib hilang, string kosong, nilai negatif, dan format salah. Data sisa setelah objek JSON pertama kini ditolak.
- **Alasan:** requirements §2 menetapkan format error yang sama untuk semua endpoint, jadi menambah field `errors` (opsi b) akan mengubah kontrak. Memperjelas `message` tidak melanggar apa pun dan membantu tim gateway memperbaiki request tanpa membaca kode. Nama field yang disebut di pesan hanya diambil dari struct kita sendiri; nama field tak dikenal dari pemanggil hanya ditampilkan bila polanya aman (huruf, angka, `_`, `.`, `-`, maksimal 40 karakter), selain itu dipakai pesan umum, sehingga input pemanggil tidak dipantulkan mentah.
- **Commit:**

| Commit | Pesan |
| --- | --- |
| ed4e6c1 | feat(httpx): perjelas validasi body JSON dan tolak data sisa |
| 1967f49 | test(httpx): uji pesan validasi body JSON |
| 4b21e6d | feat(insentif): perjelas pesan validasi field di endpoint validasi dan bayar |
| 0c4ef59 | test(insentif): uji pesan validasi field di validasi dan bayar |

- **Pengecekan:** sebelum tiap commit dijalankan `make lint` dan `go test -race -count=1 ./...` (tanpa cache, dengan database); semua lulus. Test baru berada di file terpisah, test yang sudah ada tidak diubah.

### D14 — Sanitasi input: buang spasi di tepi kode, tidak melonggarkan aturan lain

- **Masalah:** gateway atau klien kadang mengirim kode dengan spasi, tab, atau newline di tepinya (`" PBB10 "`). Tanpa pembersihan, kode itu ditolak sebagai format salah walaupun maksudnya jelas.
- **Opsi:** (a) membiarkan; (b) membersihkan tepinya saja (`TrimSpace`); (c) juga mengubah huruf kecil menjadi kapital dan membuang karakter tidak valid.
- **Keputusan:** (b), pada `kode_bayar` dan `kode_insentif` di body (dua endpoint), sebelum divalidasi dan sebelum sidik jari idempotency dihitung. Spasi di dalam kode, string yang hanya berisi spasi, dan karakter kontrol tetap `VALIDASI_GAGAL`. `kode_bayar` di path tidak di-trim.
- **Alasan:** (b) hanya merapikan hal yang pasti tidak bermakna. Opsi (c) mengubah arti input (`pbb10` mendadak sah, karakter aneh dibuang diam-diam) dan requirements tidak menyatakannya, jadi tidak dikerjakan. Karena sidik jari memakai nilai yang sudah bersih, retry yang hanya berbeda padding dianggap request yang sama (replay), bukan `IDEMPOTENCY_KEY_DIPAKAI`.
- **Commit:**

| Commit | Pesan |
| --- | --- |
| 9cb5d99 | feat(insentif): bersihkan spasi di tepi kode pada validasi dan bayar |
| 2ef1794 | test(insentif): uji sanitasi spasi pada kode di validasi dan bayar |

- **Pengecekan:** `make lint` dan `go test -race -count=1 ./...` lulus sebelum tiap commit. Test memeriksa kode berpadding diterima, padding dan versi bersih dianggap request idempotent yang sama, dan input tidak valid tetap ditolak.

### D15 — Error handling: panic menjadi response 500 standar

- **Masalah:** bila handler panic, `net/http` menangkapnya sendiri lalu memutus koneksi tanpa body. Gateway bank menerima error jaringan, bukan JSON standar, dan tidak bisa membedakannya dari timeout.
- **Opsi:** (a) membiarkan; (b) middleware recover yang membalas `INTERNAL_ERROR` format standar.
- **Keputusan:** (b), `httpx.Recover` membungkus mux di `server.New` (signature tidak berubah). Stack trace hanya ke log; body tetap generik. `http.ErrAbortHandler` dilempar ulang karena itu sinyal sengaja dari `net/http`.
- **Alasan:** memakai kode dan format yang sudah ada (500 `INTERNAL_ERROR`, D11), tanpa kode baru. Respons 404/405 teks biasa sengaja tidak diubah karena membutuhkan kode baru di luar requirements.
- **Commit:**

| Commit | Pesan |
| --- | --- |
| beaeb04 | feat(httpx): ubah panic handler menjadi response 500 standar |
| 372f515 | test(httpx): uji middleware Recover untuk panic handler |

- **Pengecekan:** test memastikan panic menghasilkan 500 `INTERNAL_ERROR` tanpa pesan panic, nama host, atau stack di body; response normal tidak berubah; `ErrAbortHandler` dilempar ulang.

### D16 — Transaksi database: retry, batas waktu lock, dan snapshot untuk validasi

- **Masalah:** transaksi bayar sudah atomik (D4), tetapi (1) bila PostgreSQL membatalkannya karena deadlock atau serialization failure, pembayaran gagal 500 padahal aman diulang; (2) menunggu lock tidak dibatasi, sehingga request bisa menggantung sampai koneksi diputus server; (3) validasi membaca tagihan, program, dan pemakaian lewat tiga query terpisah, sehingga pembayaran yang commit di antaranya menghasilkan jawaban campuran dua keadaan.
- **Keputusan:**
  - `Bayar` mengulang seluruh transaksi maksimal 3 kali hanya untuk SQLSTATE `40P01` dan `40001`, dengan jeda bertambah dan berhenti bila context batal. Error lain dan error bisnis tidak diulang. Urutan lock tetap (D4) membuat kasus ini jarang; retry adalah jaring pengaman.
  - Isolasi dibuat eksplisit READ COMMITTED dan `lock_timeout` 8 detik per transaksi, di bawah `WriteTimeout` server (10 detik) agar kegagalan bersih terjadi sebelum pemanggil diputus. Lock timeout berakhir sebagai 500 `INTERNAL_ERROR` (D11) dan aman diulang dengan `Idempotency-Key` yang sama, karena tidak ada yang tersimpan.
  - Validasi berjalan dalam transaksi REPEATABLE READ read-only: satu snapshot untuk tiga pembacaan, dan endpoint dijamin tidak bisa menulis (requirements §5).
- **Alasan:** semuanya mempertahankan perilaku dan kode error yang sudah ada. Isolasi SERIALIZABLE tidak dipilih karena kunci baris sudah menyelesaikan masalahnya dan SERIALIZABLE menambah kegagalan yang harus di-retry. Bug nomor 3 nyata: sebelum snapshot, uji berjalan gagal 6 dari 6 percobaan dengan `INSENTIF_SUDAH_DIPAKAI` untuk tagihan yang sedang dibayar.
- **Keterbatasan:** retry diuji dengan error PostgreSQL buatan (deadlock sungguhan tidak bisa dibuat deterministik karena urutan lock sengaja mencegahnya). `lock_timeout` diuji dengan menahan lock baris dari koneksi lain.
- **Commit:**

| Commit | Pesan |
| --- | --- |
| 2b89a24 | feat(pembayaran): ulangi transaksi saat deadlock dan batasi waktu lock |
| 0d0d1b3 | test(pembayaran): uji retry deadlock dan timeout lock transaksi bayar |
| ff9b4b1 | feat(insentif): baca data validasi dalam satu snapshot read-only |
| 18115ed | test(insentif): uji validasi tidak membaca keadaan campuran saat bayar |
