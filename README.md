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
internal/insentif/    program insentif: model dan repository (belum ada endpoint)
internal/platform/    clock (waktu & WIB), apperr (error bisnis), httpx (JSON & format error)
internal/testutil/    database terisolasi per test
migrations/           skema SQL, diterapkan berurutan nama file
docs/                 requirements dan data contoh
```

## Pengumpulan

1. Commit semua pekerjaanmu.
2. Zip **seluruh folder repo ini, termasuk folder tersembunyi `.git`** (riwayat
   commit ikut dinilai), tanpa `node_modules/` dan `.venv/`. Buka zip-nya dan
   pastikan folder `.git` ada di dalamnya.
3. Beri nama `P-xxxx_backend-developer.zip` (P-xxxx = nomor ujianmu di lampiran
   pengumuman), lalu unggah lewat Google Form
   *Unggah Jawaban — Sesi II* paling lambat **16.15 WIB**. Waktu kirim di Google Form yang menjadi acuan.

Yang dinilai: kode, test, `DECISIONS.md`, dan `AI_LOG.md` yang sudah diisi. Setelah itu ada sesi live 35 menit untuk membahas keputusanmu dan mengerjakan perubahan kecil bersama.
