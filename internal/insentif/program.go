// Package insentif handles PBB-P2 incentive programs (pengurangan pokok).
package insentif

import (
	"time"

	"ebayar/internal/platform/apperr"
)

// Jenis is the kind of reduction a program gives.
type Jenis string

// Program kinds, as stored in program_insentif.jenis.
const (
	JenisPersen  Jenis = "PERSEN"  // Nilai is a whole percentage, e.g. 10 = 10%
	JenisNominal Jenis = "NOMINAL" // Nilai is a fixed amount in Rupiah
)

// Program is one incentive program. BerlakuMulai and BerlakuSampai are WIB
// calendar dates. MaksPotongan is nil when the row has no cap stored.
type Program struct {
	Kode          string
	Nama          string
	Jenis         Jenis
	Nilai         int64
	MaksPotongan  *int64
	MinPokok      int64
	Kuota         int
	BerlakuMulai  time.Time
	BerlakuSampai time.Time
}

// Business errors of this package.
var (
	ErrTidakDitemukan = apperr.New(apperr.NotFound, "INSENTIF_TIDAK_DITEMUKAN", "Kode insentif tidak ditemukan")
)

// Aktif reports whether the program can be used on tanggal, a WIB calendar
// date (see clock.TanggalWIB).
func (p Program) Aktif(tanggal time.Time) bool {
	return !tanggal.Before(p.BerlakuMulai) && tanggal.Before(p.BerlakuSampai)
}
