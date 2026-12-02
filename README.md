# e-Bayar PBB-P2 — Tes Take-Home Backend Developer

Layanan API untuk pembayaran PBB-P2 online di lingkungan BPKD (data dan
aturan dalam repo ini fiktif). Saat ini layanan baru bisa menampilkan rincian
tagihan. Tugas kamu menambahkan fitur **program insentif** dan **pembayaran**.

Kamu **boleh dan diharapkan memakai AI coding assistant**. Yang kami nilai
adalah hasil akhirnya dan cara kamu mengarahkan AI: ketelitian, kebenaran,
dan kode yang mudah dirawat.

## Tugas

Implementasikan dua endpoint sesuai `docs/requirements.md`:

1. `POST /insentif/validasi` — cek kode insentif dan hitung total bayar.
2. `POST /tagihan/{kode_bayar}/bayar` — catat pembayaran tagihan.

Ketentuan:

- Baca **seluruh** `docs/requirements.md`; aturan bisnis lengkap ada di sana.
- Ikuti pola kode yang sudah ada (lihat `AGENTS.md`).
- Tulis test untuk perilaku yang kamu buat.
- Jika menemukan hal yang tidak jelas atau saling bertentangan, ambil keputusan
  yang bisa kamu pertanggungjawabkan dan **catat di `DECISIONS.md`**.
- Catat prompt penting dan koreksi yang kamu lakukan terhadap AI di `AI_LOG.md`.
- Commit secara bertahap (jangan satu commit besar di akhir).

Waktu pengerjaan 3 jam, sesuai sesi tes (Sesi II, pukul 13.00–16.00 WIB).

## Setup

Kebutuhan: Go 1.23+, Docker (atau Podman) dengan Compose, `psql` (opsional, untuk seed).

```bash
make db-up        # PostgreSQL di 127.0.0.1:5433, migrasi jalan otomatis saat pertama kali
make test         # semua test (butuh database dari langkah di atas)
make seed         # isi data contoh
make seed-kasus   # data tambahan untuk uji berbagai kondisi (lihat scripts/seed_kasus.sql)
make run          # API di http://localhost:8080
curl localhost:8080/tagihan/3171000000000001
```

Jika migrasi baru kamu tambahkan setelah database berjalan, jalankan
`make db-down && make db-up` untuk membuat ulang database lokal.

## Struktur

```
cmd/api/              entry point HTTP server
internal/server/      wiring semua handler (server.New)
internal/tagihan/     tagihan: model, repository, handler, denda
internal/insentif/    program insentif: model, aturan potongan, repository, handler (POST /insentif/validasi)
internal/pembayaran/  pencatatan pembayaran dengan idempotency (POST /tagihan/{kode_bayar}/bayar)
internal/platform/    clock (waktu & WIB), apperr (error bisnis), httpx (JSON & format error)
internal/testutil/    database terisolasi per test
migrations/           skema SQL, diterapkan berurutan nama file
docs/                 requirements dan data contoh
```

## Dokumentasi API

Basis URL lokal: `http://localhost:8080`. Aturan bisnis lengkap ada di
`docs/requirements.md`; bagian ini merangkum cara memakainya. Nominal dalam
Rupiah penuh (bilangan bulat). Contoh respons di bawah memakai tanggal
20 Agustus 2025 (sebelum jatuh tempo, sehingga denda 0); pada tanggal lain
`denda` dan `total_bayar` berbeda, jadi ambil angkanya dari
`/insentif/validasi` atau `GET /tagihan/{kode_bayar}`.

| Method | Path | Fungsi |
| --- | --- | --- |
| GET | `/healthz` | Cek layanan hidup |
| GET | `/tagihan/{kode_bayar}` | Rincian tagihan beserta denda |
| POST | `/insentif/validasi` | Cek kode insentif dan hitung total bayar (tidak mengubah data) |
| POST | `/tagihan/{kode_bayar}/bayar` | Catat pembayaran tagihan |

Tidak ada autentikasi pada layanan ini (di luar lingkup soal). Request body
berupa JSON (`Content-Type: application/json`).

### `GET /healthz`

```json
200 {"status":"ok"}
```

### `GET /tagihan/{kode_bayar}`

`kode_bayar` di path, 16 digit angka. Tanpa body.

```json
200
{
  "kode_bayar": "3171000000000001",
  "nop": "317101000100100010",
  "npwpd": "P0000001",
  "nama_wp": "Budi Santoso",
  "tahun_pajak": 2025,
  "pokok": 1000000,
  "denda": 0,
  "total": 1000000,
  "jatuh_tempo": "2025-08-31",
  "status": "BELUM_BAYAR"
}
```

### `POST /insentif/validasi`

Request (kedua field wajib, berupa teks; `kode_insentif` hanya huruf, angka,
`-`, `_`, maksimal 32 karakter; spasi di tepi dibuang):

```json
{
  "kode_bayar": "3171000000000001",
  "kode_insentif": "PBB10"
}
```

Response:

```json
200
{
  "kode_bayar": "3171000000000001",
  "kode_insentif": "PBB10",
  "pokok": 1000000,
  "potongan": 100000,
  "denda": 0,
  "total_bayar": 900000
}
```

### `POST /tagihan/{kode_bayar}/bayar`

Header wajib `Idempotency-Key` (1-64 karakter: huruf, angka, `-`, `_`).

Request dengan insentif:

```json
{
  "kode_insentif": "PBB10",
  "jumlah_bayar": 900000
}
```

Request tanpa insentif (hilangkan `kode_insentif`, atau isi `null`):

```json
{
  "jumlah_bayar": 1000000
}
```

`jumlah_bayar` wajib bilangan bulat, tidak negatif, dan sama dengan total bayar
hitungan server. `kode_insentif` tidak boleh string kosong.

Response:

```json
201
{
  "ntpd": "NTPD2508200000001",
  "kode_bayar": "3171000000000001",
  "kode_insentif": "PBB10",
  "pokok": 1000000,
  "potongan": 100000,
  "denda": 0,
  "total_bayar": 900000,
  "dibayar_pada": "2025-08-20T10:15:00+07:00"
}
```

`kode_insentif` bernilai `null` bila tidak memakai insentif. Mengirim ulang
request yang sama (key dan body sama) mengembalikan response yang persis sama
dengan status 201 dan tanpa pembayaran baru.

### Format error

Semua endpoint memakai bentuk yang sama; `message` berbahasa Indonesia dan
menjelaskan apa yang harus diperbaiki, tanpa detail internal:

```json
{
  "error": {
    "code": "JUMLAH_TIDAK_SESUAI",
    "message": "Jumlah bayar tidak sesuai dengan total yang harus dibayar"
  }
}
```

Arti kelompok status dan alasannya ada di `DECISIONS.md` (D11).

| Status | Arti | `code` |
| --- | --- | --- |
| 400 | Request rusak: JSON tidak valid, field tidak dikenal atau salah tipe, format kode salah, header key hilang | `VALIDASI_GAGAL`, `IDEMPOTENCY_KEY_WAJIB` |
| 404 | Rujukan tidak ada | `TAGIHAN_TIDAK_DITEMUKAN`, `INSENTIF_TIDAK_DITEMUKAN` |
| 409 | Bertabrakan dengan keadaan data | `TAGIHAN_SUDAH_LUNAS`, `INSENTIF_SUDAH_DIPAKAI`, `KUOTA_HABIS` |
| 422 | Melanggar aturan bisnis | `INSENTIF_BELUM_BERLAKU`, `INSENTIF_KEDALUWARSA`, `POKOK_DI_BAWAH_MINIMUM`, `JUMLAH_TIDAK_SESUAI`, `IDEMPOTENCY_KEY_DIPAKAI` |
| 500 | Kesalahan server, aman diulang dengan key yang sama | `INTERNAL_ERROR` |

Bila lebih dari satu aturan dilanggar, yang dikembalikan adalah yang pertama
menurut urutan di `docs/requirements.md` bagian 7. Route yang tidak ada (404)
dan method yang salah (405) masih memakai jawaban bawaan `net/http`.

## Pengumpulan

1. Commit semua pekerjaanmu.
2. Zip **seluruh folder repo ini, termasuk folder tersembunyi `.git`** (riwayat
   commit ikut dinilai), tanpa `node_modules/` dan `.venv/`. Buka zip-nya dan
   pastikan folder `.git` ada di dalamnya.
3. Beri nama `P-xxxx_backend-developer.zip` (P-xxxx = nomor ujianmu di lampiran
   pengumuman), lalu unggah lewat Google Form
   *Unggah Jawaban — Sesi II* paling lambat **16.15 WIB**. Waktu kirim di Google Form yang menjadi acuan.

Yang dinilai: kode, test, `DECISIONS.md`, dan `AI_LOG.md` yang sudah diisi. Setelah itu ada sesi live 35 menit untuk membahas keputusanmu dan mengerjakan perubahan kecil bersama.
