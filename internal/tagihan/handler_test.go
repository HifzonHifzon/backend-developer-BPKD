package tagihan_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ebayar/internal/platform/clock"
	"ebayar/internal/server"
	"ebayar/internal/testutil"
)

// 10:00 WIB, 1 Sep 2025 — one day after the due date used below.
var satuSeptember = clock.Fixed{T: time.Date(2025, 9, 1, 3, 0, 0, 0, time.UTC)}

func seedTagihan(t *testing.T) http.Handler {
	t.Helper()
	db := testutil.NewDB(t)
	testutil.Exec(t, db, `
		INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status) VALUES
		('3171000000000001', '317101000100100010', 'P0000001', 'Budi Santoso', 2025, 1000000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000002', '317101000100100020', 'P0000002', 'Siti Aminah',  2025, 2500000, '2025-08-31', 'LUNAS')`)
	return server.New(db, satuSeptember)
}

func TestGetTagihanIncludesDenda(t *testing.T) {
	srv := seedTagihan(t)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tagihan/3171000000000001", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var got struct {
		Pokok, Denda, Total int64
		JatuhTempo          string `json:"jatuh_tempo"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Pokok != 1_000_000 || got.Denda != 10_000 || got.Total != 1_010_000 {
		t.Fatalf("got pokok=%d denda=%d total=%d", got.Pokok, got.Denda, got.Total)
	}
	if got.JatuhTempo != "2025-08-31" {
		t.Fatalf("jatuh_tempo = %q", got.JatuhTempo)
	}
}

func TestGetTagihanLunasHasNoDenda(t *testing.T) {
	srv := seedTagihan(t)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tagihan/3171000000000002", nil))

	var got struct{ Denda, Total int64 }
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Denda != 0 || got.Total != 2_500_000 {
		t.Fatalf("got denda=%d total=%d", got.Denda, got.Total)
	}
}

func TestGetTagihanErrors(t *testing.T) {
	srv := seedTagihan(t)
	cases := []struct {
		name, path, code string
		status           int
	}{
		{"not found", "/tagihan/3171999999999999", "TAGIHAN_TIDAK_DITEMUKAN", http.StatusNotFound},
		{"invalid format", "/tagihan/ABC", "VALIDASI_GAGAL", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			var body struct {
				Error struct{ Code, Message string } `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Error.Code != tc.code || body.Error.Message == "" {
				t.Fatalf("error = %+v, want code %s with a message", body.Error, tc.code)
			}
		})
	}
}
