package insentif

import (
	"errors"
	"testing"
)

func ptr(v int64) *int64 { return &v }

func TestPotongan(t *testing.T) {
	cases := []struct {
		name  string
		p     Program
		pokok int64
		want  int64
	}{
		{"percent", Program{Jenis: JenisPersen, Nilai: 10}, 1_000_000, 100_000},
		{"percent rounded down", Program{Jenis: JenisPersen, Nilai: 10}, 1_234_567, 123_456},
		{"percent capped by regulation", Program{Jenis: JenisPersen, Nilai: 10}, 12_500_000, 500_000},
		{"program cap smaller than regulation", Program{Jenis: JenisPersen, Nilai: 5, MaksPotongan: ptr(250_000)}, 12_500_000, 250_000},
		{"program cap larger than regulation", Program{Jenis: JenisNominal, Nilai: 900_000, MaksPotongan: ptr(900_000)}, 5_000_000, 500_000},
		{"nominal", Program{Jenis: JenisNominal, Nilai: 80_000}, 1_000_000, 80_000},
		{"nominal never exceeds pokok", Program{Jenis: JenisNominal, Nilai: 80_000}, 50_000, 50_000},
		{"huge pokok does not overflow", Program{Jenis: JenisPersen, Nilai: 10}, 9_000_000_000_000_000_000, 500_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.Potongan(tc.pokok); got != tc.want {
				t.Fatalf("Potongan = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestEvaluasiCheckOrder(t *testing.T) {
	p := Program{
		Jenis: JenisPersen, Nilai: 10, MinPokok: 100_000, Kuota: 5,
		BerlakuMulai: tanggal(2025, 7, 1), BerlakuSampai: tanggal(2025, 8, 31),
	}
	hari := tanggal(2025, 8, 20)
	cases := []struct {
		name      string
		pokok     int64
		dipakai   bool
		terpakai  int
		want      error
		wantValue int64
	}{
		{"ok", 1_000_000, false, 4, nil, 100_000},
		{"below minimum", 99_999, false, 0, ErrPokokDiBawahMinimum, 0},
		{"used by npwpd", 1_000_000, true, 0, ErrSudahDipakai, 0},
		{"quota exhausted", 1_000_000, false, 5, ErrKuotaHabis, 0},
		{"used beats quota", 1_000_000, true, 5, ErrSudahDipakai, 0},
		{"minimum beats used", 99_999, true, 5, ErrPokokDiBawahMinimum, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := p.Evaluasi(tc.pokok, hari, tc.dipakai, tc.terpakai)
			if !errors.Is(err, tc.want) || got != tc.wantValue {
				t.Fatalf("Evaluasi = (%d, %v), want (%d, %v)", got, err, tc.wantValue, tc.want)
			}
		})
	}

	t.Run("period beats everything", func(t *testing.T) {
		_, err := p.Evaluasi(1, tanggal(2025, 9, 1), true, 5)
		if !errors.Is(err, ErrKedaluwarsa) {
			t.Fatalf("err = %v, want ErrKedaluwarsa", err)
		}
	})
	t.Run("zero quota is always exhausted", func(t *testing.T) {
		zero := p
		zero.Kuota = 0
		if _, err := zero.Evaluasi(1_000_000, hari, false, 0); !errors.Is(err, ErrKuotaHabis) {
			t.Fatalf("err = %v, want ErrKuotaHabis", err)
		}
	})
}
