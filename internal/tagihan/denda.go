package tagihan

import "time"

// maksBulanDenda caps the penalty at 24 months (see docs/requirements.md §3).
const maksBulanDenda = 24

// HitungDenda returns the late-payment penalty: 1% of pokok for every month
// (or part of a month) after jatuhTempo, at most 24 months. The result is
// rounded down to whole Rupiah. Both dates are WIB calendar dates
// (see clock.TanggalWIB).
func HitungDenda(pokok int64, jatuhTempo, hariIni time.Time) int64 {
	bulan := bulanTerlambat(jatuhTempo, hariIni)
	if bulan > maksBulanDenda {
		bulan = maksBulanDenda
	}
	return pokok * int64(bulan) / 100
}

// bulanTerlambat counts started months between jatuhTempo and hariIni.
// Paying on the due date itself is not late.
func bulanTerlambat(jatuhTempo, hariIni time.Time) int {
	if !hariIni.After(jatuhTempo) {
		return 0
	}
	bulan := (hariIni.Year()-jatuhTempo.Year())*12 + int(hariIni.Month()-jatuhTempo.Month())
	if hariIni.Day() > jatuhTempo.Day() {
		bulan++
	}
	return max(bulan, 1)
}
