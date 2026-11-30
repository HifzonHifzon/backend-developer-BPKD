package clock

import (
	"testing"
	"time"
)

func TestTanggalWIBUsesJakartaCalendarDate(t *testing.T) {
	// 17:30 UTC on 31 Aug is already 00:30 WIB on 1 Sep.
	got := TanggalWIB(time.Date(2025, 8, 31, 17, 30, 0, 0, time.UTC))
	want := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("TanggalWIB = %v, want %v", got, want)
	}
}
