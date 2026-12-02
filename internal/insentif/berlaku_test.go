package insentif

import (
	"errors"
	"testing"
	"time"
)

func TestCekBerlakuIsInclusiveOnBothEnds(t *testing.T) {
	p := Program{BerlakuMulai: tanggal(2025, 8, 1), BerlakuSampai: tanggal(2025, 8, 17)}
	cases := []struct {
		name    string
		tanggal time.Time
		want    error
	}{
		{"day before start", tanggal(2025, 7, 31), ErrBelumBerlaku},
		{"first day", tanggal(2025, 8, 1), nil},
		{"last day is still valid", tanggal(2025, 8, 17), nil},
		{"day after end", tanggal(2025, 8, 18), ErrKedaluwarsa},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.CekBerlaku(tc.tanggal); !errors.Is(got, tc.want) {
				t.Fatalf("CekBerlaku = %v, want %v", got, tc.want)
			}
			if got := p.Aktif(tc.tanggal); got != (tc.want == nil) {
				t.Fatalf("Aktif = %v, want %v", got, tc.want == nil)
			}
		})
	}
}
