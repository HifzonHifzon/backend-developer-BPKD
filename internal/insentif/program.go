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
	ErrBelumBerlaku   = apperr.New(apperr.Unprocessable, "INSENTIF_BELUM_BERLAKU", "Program insentif belum berlaku")
	ErrKedaluwarsa    = apperr.New(apperr.Unprocessable, "INSENTIF_KEDALUWARSA", "Program insentif sudah berakhir")
)

// CekBerlaku returns ErrBelumBerlaku or ErrKedaluwarsa when tanggal (a WIB
// calendar date) is outside the program period, nil otherwise.
//
// Penjelasan: requirements §4 menyebut program berlaku "sampai dengan"
// berlaku_sampai, jadi hari terakhir masih sah. Versi awal Aktif memakai
// Before(BerlakuSampai) sehingga hari terakhir salah dianggap kedaluwarsa,
// padahal di hari itulah lalu lintas pembayaran paling padat.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func (p Program) CekBerlaku(tanggal time.Time) error {
	switch {
	case tanggal.Before(p.BerlakuMulai):
		return ErrBelumBerlaku
	case tanggal.After(p.BerlakuSampai):
		return ErrKedaluwarsa
	default:
		return nil
	}
}

// Aktif reports whether the program can be used on tanggal, a WIB calendar
// date (see clock.TanggalWIB). Both BerlakuMulai and BerlakuSampai are
// inclusive.
func (p Program) Aktif(tanggal time.Time) bool {
	return p.CekBerlaku(tanggal) == nil
}
