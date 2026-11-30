# AGENTS.md

Panduan untuk AI coding assistant dan manusia yang bekerja di repo ini.

## Perintah

```bash
make db-up   # jalankan PostgreSQL lokal
make test    # go test -race ./... (butuh database)
make lint    # gofmt + go vet
```

Semua test harus hijau dan `make lint` bersih sebelum commit.

## Konvensi

- Kode, nama identifier, dan komentar dalam bahasa Inggris; istilah domain
  tetap Bahasa Indonesia (`tagihan`, `pokok`, `denda`, `insentif`).
  Pesan error untuk pengguna dalam Bahasa Indonesia.
- Satu paket per domain di `internal/<domain>/`: model + error (`<domain>.go`),
  `repository.go`, `handler.go`, dan test di sebelahnya.
- Error bisnis dideklarasikan dengan `apperr.New(kind, CODE, pesan)` di paket
  domain. Handler cukup memanggil `httpx.WriteError`; jangan menulis status
  code atau format error sendiri. Paket domain tidak meng-import `net/http`
  kecuali di `handler.go`.
- Error lain dibungkus konteks: `fmt.Errorf("get tagihan %s: %w", kode, err)`.
- Waktu selalu dari `clock.Clock` (jangan `time.Now()` di kode domain).
  Tanggal bisnis memakai `clock.TanggalWIB`.
- Uang dalam `int64` Rupiah penuh. Jangan memakai `float64` untuk uang.
- SQL memakai parameter (`$1`), tidak pernah string concatenation dari input.
- Perubahan skema = file migrasi baru di `migrations/` dengan nomor berikutnya.
  Jangan mengubah migrasi yang sudah ada.
- Test handler memakai `testutil.NewDB` dan `server.New` seperti
  `internal/tagihan/handler_test.go`.

## Larangan

- Jangan mengubah, menghapus, atau men-skip test yang sudah ada agar lulus.
  Jika menurutmu sebuah test salah, jelaskan di `DECISIONS.md`.
- Jangan menambah dependency tanpa alasan yang ditulis di `DECISIONS.md`.
- Jangan mengubah signature `server.New(db, clock)`, kolom yang sudah ada di
  tabel `tagihan` dan `program_insentif`, atau format response endpoint yang
  sudah ada. Menambah kolom/tabel baru lewat migrasi baru boleh.
- Jangan commit `.env` atau kredensial.
