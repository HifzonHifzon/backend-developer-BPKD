# Requirements — e-Bayar PBB-P2: Insentif & Pembayaran

Versi 1.3 · Pemilik: Bidang Pendapatan BPKD (fiktif, untuk keperluan tes)

Dokumen ini adalah sumber kebenaran aturan bisnis. Jika README atau kode
berbeda dengan dokumen ini, ikuti dokumen ini dan catat perbedaannya.

## 1. Konteks

Wajib Pajak (WP) membayar tagihan PBB-P2 secara online memakai **kode bayar**.
Menjelang jatuh tempo, Pemprov menjalankan **program insentif**: pengurangan
pokok pajak bagi WP yang membayar dalam periode tertentu. Program diumumkan
dengan kode (mis. `PBB10`) yang dimasukkan WP saat membayar.

Lalu lintas tertinggi terjadi pada hari-hari terakhir program dan jatuh tempo;
ribuan request bisa datang pada detik yang sama.

## 2. Aturan umum

- Semua nominal dalam **Rupiah penuh** (bilangan bulat, tanpa sen).
- Semua aturan tanggal (jatuh tempo, masa berlaku program) memakai
  **tanggal kalender WIB (Asia/Jakarta)**, karena itu yang tertulis di
  Peraturan dan diumumkan ke WP. Database dan server berjalan dalam UTC.
- Format error untuk semua endpoint sama dengan endpoint yang sudah ada:
  `{"error": {"code": "KODE_ERROR", "message": "Pesan untuk manusia"}}`.
- Pesan error dalam Bahasa Indonesia.

## 3. Tagihan & denda (sudah ada)

- Satu tagihan = satu NOP untuk satu tahun pajak, diidentifikasi dengan
  `kode_bayar` (16 digit).
- Satu WP (`npwpd`) bisa punya banyak tagihan (banyak NOP).
- Tagihan yang dibayar setelah jatuh tempo dikenai denda 1% dari pokok per
  bulan atau bagian bulan, maksimal 24 bulan. Membayar tepat pada tanggal
  jatuh tempo tidak terlambat.
- Tagihan hanya bisa dibayar **satu kali**. Setelah dibayar, status menjadi
  `LUNAS`.

## 4. Program insentif

| Atribut | Keterangan |
| --- | --- |
| `jenis` | `PERSEN` (nilai = persen bulat, mis. 10 = 10%) atau `NOMINAL` (nilai = Rupiah) |
| `maks_potongan` | Batas potongan program, jika ada |
| `min_pokok` | Pokok tagihan minimal agar program bisa dipakai |
| `kuota` | Jumlah total pembayaran yang boleh memakai program |
| `berlaku_mulai`, `berlaku_sampai` | Program berlaku dari `berlaku_mulai` sampai dengan `berlaku_sampai` |

Aturan:

1. Potongan dihitung **dari pokok saja**. Denda tetap dihitung penuh dari
   pokok sebelum potongan.
2. Sesuai Peraturan, **potongan insentif per tagihan maksimal Rp500.000**,
   apa pun jenis programnya. Jika `maks_potongan` program lebih kecil, yang
   berlaku yang lebih kecil.
3. Potongan tidak boleh melebihi pokok.
4. Program hanya bisa dipakai jika pokok tagihan ≥ `min_pokok`.
5. Satu WP (`npwpd`) hanya boleh memakai **satu kali** untuk program yang sama,
   walaupun WP itu punya beberapa tagihan.
6. Kuota adalah batas keras: jumlah pembayaran sukses yang memakai program
   **tidak boleh melebihi** `kuota`, dalam kondisi apa pun.
7. Total bayar = pokok − potongan + denda.

## 5. `POST /insentif/validasi`

Mengecek apakah kode insentif bisa dipakai untuk sebuah tagihan dan berapa
total yang harus dibayar. Endpoint ini **tidak** mengubah data apa pun.

Request:

```json
{ "kode_bayar": "3171000000000001", "kode_insentif": "PBB10" }
```

Response `200`:

```json
{
  "kode_bayar": "3171000000000001",
  "kode_insentif": "PBB10",
  "pokok": 1000000,
  "potongan": 100000,
  "denda": 0,
  "total_bayar": 900000
}
```

## 6. `POST /tagihan/{kode_bayar}/bayar`

Mencatat pembayaran tagihan (dipanggil oleh payment gateway bank setelah dana
diterima). `kode_insentif` opsional.

Request:

```json
{ "kode_insentif": "PBB10", "jumlah_bayar": 900000 }
```

- `jumlah_bayar` wajib sama dengan total bayar yang dihitung server. Jika
  berbeda, tolak dengan `JUMLAH_TIDAK_SESUAI`.
- **Wajib header `Idempotency-Key`** (1–64 karakter: huruf, angka, `-`, `_`).
  Gateway bank melakukan retry otomatis saat timeout, sehingga request yang
  sama bisa datang lebih dari sekali.
  - Request ulang dengan key yang sama dan body yang sama → kembalikan
    **response yang sama persis** (status dan body, termasuk `ntpd` yang sama)
    tanpa mencatat pembayaran baru.
  - Key yang sama dipakai untuk tagihan atau body yang berbeda → tolak dengan
    `IDEMPOTENCY_KEY_DIPAKAI`.
  - Hanya response sukses yang disimpan. Request yang gagal boleh diulang
    dengan key yang sama.
  - Header tidak ada atau formatnya salah → `IDEMPOTENCY_KEY_WAJIB`.

Response `201`:

```json
{
  "ntpd": "NTPD2509010000001",
  "kode_bayar": "3171000000000001",
  "kode_insentif": "PBB10",
  "pokok": 1000000,
  "potongan": 100000,
  "denda": 0,
  "total_bayar": 900000,
  "dibayar_pada": "2025-08-20T10:15:00+07:00"
}
```

- `ntpd` (Nomor Transaksi Penerimaan Daerah) unik per pembayaran.
- `kode_insentif` bernilai `null` jika tidak memakai insentif.
- `dibayar_pada` dalam format RFC 3339 dengan offset WIB.

## 7. Kode error

| HTTP | `code` | Kapan |
| --- | --- | --- |
| 400 | `VALIDASI_GAGAL` | Body/parameter tidak valid (format kode bayar, field wajib, tipe salah) |
| 400 | `IDEMPOTENCY_KEY_WAJIB` | Header `Idempotency-Key` tidak ada atau tidak valid (endpoint bayar) |
| 404 | `TAGIHAN_TIDAK_DITEMUKAN` | Kode bayar tidak ada |
| 404 | `INSENTIF_TIDAK_DITEMUKAN` | Kode insentif tidak ada |
| 409 | `TAGIHAN_SUDAH_LUNAS` | Tagihan sudah dibayar |
| 409 | `INSENTIF_SUDAH_DIPAKAI` | WP sudah pernah memakai program ini |
| 409 | `KUOTA_HABIS` | Kuota program sudah habis |
| 422 | `INSENTIF_BELUM_BERLAKU` | Tanggal (WIB) sebelum `berlaku_mulai` |
| 422 | `INSENTIF_KEDALUWARSA` | Tanggal (WIB) setelah `berlaku_sampai` |
| 422 | `POKOK_DI_BAWAH_MINIMUM` | Pokok tagihan < `min_pokok` |
| 422 | `JUMLAH_TIDAK_SESUAI` | `jumlah_bayar` ≠ total bayar (endpoint bayar) |
| 422 | `IDEMPOTENCY_KEY_DIPAKAI` | Key sudah dipakai untuk request lain |

Jika lebih dari satu aturan dilanggar, kembalikan error pertama sesuai urutan
pengecekan: validasi input → tagihan → status lunas → insentif ditemukan →
masa berlaku → minimum pokok → sudah dipakai WP → kuota → jumlah bayar.
