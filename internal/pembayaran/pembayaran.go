// Package pembayaran records PBB-P2 payments (POST /tagihan/{kode_bayar}/bayar).
package pembayaran

import (
	"regexp"

	"ebayar/internal/platform/apperr"
)

// Business errors of this package.
var (
	ErrIdempotencyKeyWajib   = apperr.New(apperr.Invalid, "IDEMPOTENCY_KEY_WAJIB", "Header Idempotency-Key wajib diisi (1-64 karakter: huruf, angka, '-' atau '_')")
	ErrIdempotencyKeyDipakai = apperr.New(apperr.Unprocessable, "IDEMPOTENCY_KEY_DIPAKAI", "Idempotency-Key sudah dipakai untuk permintaan yang berbeda")
	ErrJumlahTidakSesuai     = apperr.New(apperr.Unprocessable, "JUMLAH_TIDAK_SESUAI", "Jumlah bayar tidak sesuai dengan total yang harus dibayar")
	ErrJumlahBayarWajib      = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'jumlah_bayar' wajib diisi")
	ErrJumlahBayarNegatif    = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'jumlah_bayar' tidak boleh negatif")
	ErrKodeInsentifKosong    = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'kode_insentif' tidak boleh kosong; hilangkan field ini bila tidak memakai insentif")
)

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidIdempotencyKey reports whether key has the Idempotency-Key format.
func ValidIdempotencyKey(key string) bool {
	return idempotencyKeyPattern.MatchString(key)
}

// Permintaan is a validated payment request.
type Permintaan struct {
	KodeBayar      string
	KodeInsentif   *string // nil when no incentive is used
	JumlahBayar    int64
	IdempotencyKey string
}

// Hasil is the stored outcome of a payment request: the HTTP status and the
// exact JSON body that is returned again on every replay.
type Hasil struct {
	Status int
	Body   []byte
}

// Bukti is the JSON body of a successful payment.
type Bukti struct {
	NTPD         string  `json:"ntpd"`
	KodeBayar    string  `json:"kode_bayar"`
	KodeInsentif *string `json:"kode_insentif"`
	Pokok        int64   `json:"pokok"`
	Potongan     int64   `json:"potongan"`
	Denda        int64   `json:"denda"`
	TotalBayar   int64   `json:"total_bayar"`
	DibayarPada  string  `json:"dibayar_pada"`
}
