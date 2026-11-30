package insentif

import (
	"testing"
	"time"
)

func tanggal(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestProgramAktif(t *testing.T) {
	p := Program{
		Kode:          "PBB10",
		BerlakuMulai:  tanggal(2025, 7, 1),
		BerlakuSampai: tanggal(2025, 8, 31),
	}
	cases := []struct {
		name    string
		tanggal time.Time
		want    bool
	}{
		{"before start", tanggal(2025, 6, 30), false},
		{"on start date", tanggal(2025, 7, 1), true},
		{"middle of period", tanggal(2025, 8, 15), true},
		{"after end", tanggal(2025, 9, 1), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.Aktif(tc.tanggal); got != tc.want {
				t.Fatalf("Aktif(%s) = %v, want %v", tc.tanggal.Format(time.DateOnly), got, tc.want)
			}
		})
	}
}
