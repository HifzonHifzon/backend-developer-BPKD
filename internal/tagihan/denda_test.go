package tagihan

import (
	"testing"
	"time"
)

func tanggal(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestHitungDenda(t *testing.T) {
	jatuhTempo := tanggal(2025, 8, 31)
	cases := []struct {
		name    string
		pokok   int64
		hariIni time.Time
		want    int64
	}{
		{"before due date", 1_000_000, tanggal(2025, 8, 1), 0},
		{"on due date is not late", 1_000_000, tanggal(2025, 8, 31), 0},
		{"one day late counts as one month", 1_000_000, tanggal(2025, 9, 1), 10_000},
		{"part of second month", 1_000_000, tanggal(2025, 10, 1), 20_000},
		{"rounded down to whole rupiah", 1_234_567, tanggal(2025, 9, 1), 12_345},
		{"capped at 24 months", 1_000_000, tanggal(2030, 1, 1), 240_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HitungDenda(tc.pokok, jatuhTempo, tc.hariIni); got != tc.want {
				t.Fatalf("HitungDenda = %d, want %d", got, tc.want)
			}
		})
	}
}
