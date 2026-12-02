package insentif

import (
	"time"

	"ebayar/internal/platform/apperr"
)

// MaksPotonganPeraturan is the legal cap on the discount of one bill, in
// whole Rupiah, whatever the program type (docs/requirements.md §4 rule 2).
const MaksPotonganPeraturan int64 = 500_000

// Business errors raised while evaluating a program against a bill.
var (
	ErrPokokDiBawahMinimum = apperr.New(apperr.Unprocessable, "POKOK_DI_BAWAH_MINIMUM", "Pokok tagihan di bawah batas minimum program insentif")
	ErrSudahDipakai        = apperr.New(apperr.Conflict, "INSENTIF_SUDAH_DIPAKAI", "Wajib pajak sudah pernah memakai program insentif ini")
	ErrKuotaHabis          = apperr.New(apperr.Conflict, "KUOTA_HABIS", "Kuota program insentif sudah habis")
)

// Potongan returns the discount this program gives on pokok.
//
// Penjelasan: potongan dihitung dari pokok saja (denda tidak ikut), dibulatkan
// ke bawah ke Rupiah penuh, lalu dibatasi tiga hal sekaligus: batas Peraturan
// Rp500.000, maks_potongan program (bila ada; yang lebih kecil menang), dan
// pokok itu sendiri. Persen dihitung sebagai (pokok/100)*nilai ditambah sisa
// pembagian agar hasilnya sama dengan pokok*nilai/100 tanpa risiko overflow
// int64. Tidak memakai float untuk uang.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func (p Program) Potongan(pokok int64) int64 {
	var potongan int64
	switch p.Jenis {
	case JenisPersen:
		potongan = pokok/100*p.Nilai + pokok%100*p.Nilai/100
	case JenisNominal:
		potongan = p.Nilai
	}
	batas := MaksPotonganPeraturan
	if p.MaksPotongan != nil && *p.MaksPotongan < batas {
		batas = *p.MaksPotongan
	}
	return max(0, min(potongan, batas, pokok))
}

// Evaluasi applies the program rules for a bill with the given pokok and
// returns the discount. The checks run in the order fixed by requirements §7:
// masa berlaku, minimum pokok, pemakaian oleh WP, kuota.
//
// hariIni is the WIB calendar date. sudahDipakaiWP tells whether the bill's
// npwpd already paid with this program. terpakai is the number of successful
// payments that used the program so far.
func (p Program) Evaluasi(pokok int64, hariIni time.Time, sudahDipakaiWP bool, terpakai int) (int64, error) {
	if err := p.CekBerlaku(hariIni); err != nil {
		return 0, err
	}
	if pokok < p.MinPokok {
		return 0, ErrPokokDiBawahMinimum
	}
	if sudahDipakaiWP {
		return 0, ErrSudahDipakai
	}
	if terpakai >= p.Kuota {
		return 0, ErrKuotaHabis
	}
	return p.Potongan(pokok), nil
}
