package insentif

import (
	"time"

	"ebayar/internal/tagihan"
)

// Perhitungan is the amount breakdown of paying one bill.
type Perhitungan struct {
	Pokok      int64
	Potongan   int64
	Denda      int64
	TotalBayar int64
}

// Hitung computes what the bill costs on hariIni (a WIB calendar date).
// program is nil when no incentive code is used. sudahDipakaiWP and terpakai
// describe the program usage (see Program.Evaluasi) and are ignored when
// program is nil.
//
// Penjelasan: denda dihitung dari pokok sebelum potongan (requirements §4
// rule 1) dan total = pokok - potongan + denda. Fungsi ini dipakai bersama
// oleh validasi dan pembayaran supaya angka kedua endpoint tidak bisa
// berbeda; pembayaran menolak jumlah_bayar yang tidak sama dengan hasilnya.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func Hitung(t tagihan.Tagihan, program *Program, hariIni time.Time, sudahDipakaiWP bool, terpakai int) (Perhitungan, error) {
	var potongan int64
	if program != nil {
		var err error
		potongan, err = program.Evaluasi(t.Pokok, hariIni, sudahDipakaiWP, terpakai)
		if err != nil {
			return Perhitungan{}, err
		}
	}
	denda := tagihan.HitungDenda(t.Pokok, t.JatuhTempo, hariIni)
	return Perhitungan{
		Pokok:      t.Pokok,
		Potongan:   potongan,
		Denda:      denda,
		TotalBayar: t.Pokok - potongan + denda,
	}, nil
}
