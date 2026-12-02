# AI_LOG.md

Ringkasan cara kamu bekerja dengan AI. Tidak perlu menyalin semua percakapan;
cukup bagian yang penting.

## Tools yang dipakai

- Claude Code (CLI) dengan model Claude Sonnet 5.5 (`claude-sonnet-5-5`), dijalankan langsung di folder repo ini.
- Pedoman kerja tambahan dibaca AI dari `CLAUDE.md` di folder induk (aturan commit, komentar logic rumit, larangan credential di kode).
- Tidak ada AI lain. Database, `make test`, `make lint`, dan `git` dijalankan nyata di mesin lokal; hasilnya dibaca, bukan ditebak.

## Prompt penting

| # | Tujuan | Ringkasan prompt | Hasil |
| --- | --- | --- | --- |
| 1 | Menaikkan repo ke GitHub dengan aturan commit | Minta repo dinaikkan ke GitHub dengan aturan commit dari pedoman. | AI memeriksa repo dulu (remote kosong, 1 commit awal, tanpa identitas git lokal), menanyakan dua hal yang menjadi hak peserta (riwayat commit awal dan trailer Co-Authored-By), lalu push `main`. Pemeriksaan credential menemukan password dev di `.env.example`, `Makefile`, dan `docker-compose.yml`; AI melaporkannya dan tidak mengubahnya tanpa izin. |
| 2 | Memahami tugas sebelum menulis kode | Tempel instruksi pengerjaan dan minta AI membaca README, `docs/requirements.md`, `AGENTS.md`, `AI_LOG.md`. | AI merangkum tugas, titik rawan (kuota, WIB, idempotency, urutan error), dan tiga bentrok antara pedoman internal dan soal, lalu meminta keputusan peserta sebelum mulai. |
| 3 | Memutuskan bentrok aturan | Peserta menyetujui: format error dan path ikut soal, komentar logic rumit berbahasa Indonesia, rate limiter dilewati. | Keputusan dicatat di `DECISIONS.md` D2. |
| 4 | Implementasi bertahap | Peserta meminta pekerjaan dikerjakan bertahap, dicommit satu per satu dari tahap dasar (migrasi, fitur) hingga test, dan semua hal penting dicatat di sini. | Riwayat commit disusun berurutan: fix → test → feat → test, tiap commit lulus `make lint` dan `make test`. |
| 5 | Membuktikan test concurrency bermakna | Bukan prompt peserta, melainkan langkah verifikasi yang dilakukan AI sendiri: mematikan `FOR UPDATE` pada program sementara lalu menjalankan test kuota. | Test gagal (12 dari 12 request lolos pada kuota 3), kode dikembalikan dengan `git checkout`, dan temuan ditulis di pesan commit. Ini bukti bahwa test benar-benar menangkap race, bukan sekadar lulus. |
| 6 | Penguatan kualitas | Peserta meminta validasi input, sanitasi input, error handling, dan transaksi database, masing-masing dengan commit dan proses pengecekannya, lalu memperjelas response validasi dan mencatat alasan dan commit-nya di `DECISIONS.md`. | Empat tahap (D13-D16), tiap tahap berisi commit kode lalu commit test. `make lint` dan `go test -race -count=1 ./...` dijalankan sebelum setiap commit. |
| 6 | Menambah data uji untuk berbagai kondisi | Peserta meminta data tabel seed agar bisa menguji berbagai kondisi data, alasannya dicatat di DECISIONS dan commitnya dicatat juga. | AI memeriksa skema dan seed lama, membuat `scripts/seed_kasus.sql` (19 tagihan, 11 program `KS*`, 2 pembayaran) dan target `make seed-kasus`, mencoba tiap kasus lewat `curl`, lalu mencatat D13. |
| 7 | Mengoptimalkan tanpa melanggar instruksi | Peserta menanyakan hal yang masih perlu dioptimalkan dan meminta bagian yang bertentangan dengan instruksi hanya dijadikan saran. | AI mengecek cakupan test, hash di DECISIONS, format commit, serta perilaku 404/405. Perubahan yang bertentangan dengan keputusan D2 dan D11 tidak dikerjakan, hanya disarankan. |
| 8 | Verifikasi akhir | Peserta meminta poin optimasi dikerjakan. | AI membuat ulang database dari nol, menjalankan `go test -race -count=5`, lalu mencoba alur README lewat API (bayar, retry key sama, key bentrok, rebutan kuota 5 WP untuk kuota 3). Test `httpx` ditambah untuk menutup celah cakupan. |

## Koreksi terhadap AI

Kapan output AI salah, kurang, atau tidak sesuai pola repo, dan bagaimana
kamu mengetahuinya serta memperbaikinya.

| # | Apa yang salah dari AI | Bagaimana kamu tahu | Perbaikan |
| --- | --- | --- | --- |
| 1 | AI menjalankan `go test` langsung (tanpa `TEST_DATABASE_URL`) untuk mengecek test concurrency. Semua test database ter-skip dan keluar `ok`, tampak hijau padahal tidak ada yang berjalan. | Waktu eksekusi hanya sekitar 1,6 detik dan `testutil.NewDB` memang men-skip tanpa variabel itu; AI sadar sebelum commit. | Semua verifikasi diulang lewat `make test` atau dengan `TEST_DATABASE_URL` diset, dibaca dengan `-v`. Hasil pertama dibuang dan tidak dipakai sebagai bukti. |
| 2 | Test `TestValidasiSuccess` memakai ekspektasi denda 24 bulan (`4.200.000 * 24 / 100`) untuk tagihan jatuh tempo 31 Agustus 2024 yang dibayar 20 Agustus 2025. | Test gagal: kode mengembalikan denda 504.000, bukan 1.008.000. Dihitung manual: 31 Agu 2024 ke 20 Agu 2025 adalah 12 bulan. | Yang salah ekspektasi test, bukan `HitungDenda` (yang sudah ada dan tidak disentuh). Test dikoreksi menjadi 504.000 dan total 4.494.000, dan nama kasusnya dijelaskan. |
| 3 | AI memakai `t.Context()` di test, padahal `go.mod` menyatakan Go 1.23 dan API itu baru ada di Go 1.24. | `go vet` / build gagal: "requires go1.24 or later (file is go1.23)". | Diganti `context.Background()` agar sesuai versi di `go.mod`, tanpa mengubah versi Go proyek. |
| 4 | `sed -i` ala GNU gagal di macOS (BSD sed) sehingga pembersihan field test yang tidak terpakai tidak terjadi; perintah berikutnya tetap lanjut dan test tampak lulus. | Pesan error `sed` muncul di output, dan file test masih memuat field yang sama saat diperiksa. | Perubahan diulang dengan skrip Python, lalu `gofmt` dan test dijalankan lagi sebelum commit. |
| 5 | Alias shell `head` ternyata tool HTTP milik Perl (bukan `head` biasa), sehingga output pemeriksaan awal dan eksperimen mutasi tidak terbaca. | Output berisi bantuan `Usage: head [-options] <url>...`. | Perintah diulang tanpa `head` (pakai `grep`/`sed -n`), dan eksperimen mutasi diulang sampai hasilnya terbaca. |
| 6 | AI sudah membuat beberapa commit sebelum peserta menyatakan "jangan dicommit dulu" dan meminta pengerjaan bertahap. Itu mendahului maksud peserta. | Peserta menegur lewat pesan di tengah pekerjaan. | AI berhenti commit, melaporkan keadaan persisnya (commit apa yang sudah ada, apa yang belum), menunggu persetujuan, lalu melanjutkan commit satu per satu sesuai instruksi. Tidak ada push yang dilakukan tanpa persetujuan. |
| 7 | Kode awal `Program.Aktif` (bawaan repo, bukan buatan AI) memakai `Before(BerlakuSampai)` sehingga hari terakhir program dianggap kedaluwarsa. AI hampir saja memakai fungsi itu apa adanya untuk validasi masa berlaku. | AI membandingkan kode dengan requirements §4 ("sampai dengan") dan menyadari test lama tidak menguji tanggal akhir sama sekali. | `CekBerlaku` dibuat inklusif, test lama tidak diubah, test baru ditambah di file terpisah. Dicatat di `DECISIONS.md` D1. |
| 8 | Implementasi awal `ntpd` memakai `lpad(nextval(...), 7, '0')`. `lpad` MEMOTONG angka yang lebih panjang dari 7 digit, sehingga setelah pembayaran ke-9.999.999 nomor bisa kembar dan insert gagal 500. Ini bug buatan AI sendiri, lolos dari test pertama karena tidak ada yang menguji batas itu. | Saat meninjau ulang requirements ("`ntpd` unik per pembayaran"), AI menjalankan `SELECT lpad('12345678', 7, '0')` dan hasilnya `1234567`. Test yang menyetel sequence ke 9.999.998 lalu membuat 3 pembayaran gagal dengan 500, sebelum diperbaiki. | Padding diganti `repeat('0', greatest(0, 7 - length(n))) || n` yang tidak memotong. Test ditambah di commit terpisah dan keputusannya dicatat di `DECISIONS.md` D6. |
| 9 | AI mempertimbangkan tabel counter kuota untuk mempercepat `count(*)` di dalam lock. | Diukur dulu di schema sementara: 8 ms pada 49.000 baris, dan counter berisiko tidak sinkron dengan tabel `pembayaran`. | Tidak diterapkan; hasil ukur dan alasannya dicatat di `DECISIONS.md` D4. |
| 10 | Desain awal endpoint validasi buatan AI membaca tagihan, program, dan pemakaian lewat tiga query terpisah tanpa transaksi. Pembayaran yang commit di antaranya membuat jawabannya gabungan dua keadaan. | Saat diminta menguatkan transaksi, AI menulis tes invarian (60 pasangan bayar dan validasi bersamaan). Dengan kode lama, tes gagal 6 dari 6 percobaan: `INSENTIF_SUDAH_DIPAKAI` untuk tagihan yang baru akan dibayar. | Validasi dibaca dalam satu transaksi REPEATABLE READ read-only. Tes yang sama kini lulus berulang. Dicatat di `DECISIONS.md` D16. |
| 11 | Helper `errorCode` di test insentif ditulis dengan tipe parameter yang salah (`interface{ String() string }`), padahal yang dikirim `*httptest.ResponseRecorder`. | `go vet` gagal sebelum test sempat jalan. | Tipe parameter diganti dan JSON dibaca dengan benar. Tidak ada kode produksi yang terpengaruh. |
| 10 | AI memasang trailer `Co-Authored-By` pada commit seed kasus, padahal `CLAUDE.md` menyatakan trailer belum diputuskan dan 22 commit sebelumnya tidak memakainya. | Disadari saat memeriksa pesan commit sebelum commit berikutnya. | Commit di-amend untuk menghapus trailer sebelum di-push; commit berikutnya dibuat tanpa trailer. |

## Catatan verifikasi

- `make lint` dan `make test` (dengan `-race`) lulus sebelum tiap commit.
- Test concurrency dijalankan berulang kali (terakhir `-count=5` dengan `-race` pada database yang dibuat ulang dari nol) dan lulus; satu lock sengaja dimatikan untuk memastikan test benar-benar menangkap bug.
- Seluruh credential di repo (`ebayar-dev`) adalah milik soal dan tidak ditambah oleh pekerjaan ini; tidak ada password atau secret baru yang di-hardcode.
