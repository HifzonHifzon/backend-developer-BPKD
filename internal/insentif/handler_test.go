package insentif_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ebayar/internal/platform/clock"
	"ebayar/internal/server"
	"ebayar/internal/testutil"
)

// 10:00 WIB, 20 Aug 2025.
var duapuluhAgustus = clock.Fixed{T: time.Date(2025, 8, 20, 3, 0, 0, 0, time.UTC)}

func seed(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	db := testutil.NewDB(t)
	testutil.Exec(t, db, `
		INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status) VALUES
		('3171000000000001', '317101000100100010', 'P0000001', 'Budi Santoso', 2025,  1000000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000002', '317101000100100020', 'P0000001', 'Budi Santoso', 2025, 12500000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000004', '317402000200200040', 'P0000003', 'CV Maju Jaya',  2025,    85000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000005', '317505000300300050', 'P0000004', 'PT Sentosa',    2024,  4200000, '2024-08-31', 'BELUM_BAYAR'),
		('3171000000000006', '317505000300300060', 'P0000005', 'Rahmat',        2025,   750000, '2025-08-31', 'LUNAS')`)
	testutil.Exec(t, db, `
		INSERT INTO program_insentif (kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai) VALUES
		('PBB10',     'Diskon 10%',  'PERSEN',  10,    NULL,   100000, 50000, '2025-07-01', '2025-08-31'),
		('MERDEKA80', 'Rp80.000',    'NOMINAL', 80000, NULL,   500000, 1000,  '2025-08-01', '2025-08-17'),
		('UMKM5',     'UMKM 5%',     'PERSEN',  5,     250000, 0,      1,     '2025-07-01', '2025-12-31'),
		('AKHIR',     'Mulai besok', 'PERSEN',  10,    NULL,   0,      10,    '2025-08-21', '2025-12-31')`)
	return db, server.New(db, duapuluhAgustus)
}

func post(srv http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/insentif/validasi", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	srv.ServeHTTP(rec, req)
	return rec
}

func TestValidasiSuccess(t *testing.T) {
	_, srv := seed(t)
	cases := []struct {
		name, body                       string
		pokok, potongan, denda, totalBay int64
	}{
		{"percent", `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10"}`, 1_000_000, 100_000, 0, 900_000},
		{"regulation cap 500k", `{"kode_bayar":"3171000000000002","kode_insentif":"PBB10"}`, 12_500_000, 500_000, 0, 12_000_000},
		{"program cap", `{"kode_bayar":"3171000000000002","kode_insentif":"UMKM5"}`, 12_500_000, 250_000, 0, 12_250_000},
		{"penalty is 12 months of full pokok, not of the discounted pokok", `{"kode_bayar":"3171000000000005","kode_insentif":"UMKM5"}`, 4_200_000, 210_000, 504_000, 4_494_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := post(srv, tc.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
			var got struct {
				Pokok, Potongan, Denda int64
				TotalBayar             int64  `json:"total_bayar"`
				KodeBayar              string `json:"kode_bayar"`
				KodeInsentif           string `json:"kode_insentif"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Pokok != tc.pokok || got.Potongan != tc.potongan || got.Denda != tc.denda || got.TotalBayar != tc.totalBay {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestValidasiDoesNotChangeData(t *testing.T) {
	db, srv := seed(t)
	post(srv, `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10"}`)

	var n int
	if err := db.QueryRow(context.Background(), `SELECT count(*) FROM pembayaran`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pembayaran rows = %d, err = %v", n, err)
	}
	var status string
	if err := db.QueryRow(context.Background(), `SELECT status FROM tagihan WHERE kode_bayar = '3171000000000001'`).Scan(&status); err != nil || status != "BELUM_BAYAR" {
		t.Fatalf("status = %q, err = %v", status, err)
	}
}

func TestValidasiErrors(t *testing.T) {
	db, srv := seed(t)
	// P0000001 has already used UMKM5, which has quota 1: it is now exhausted
	// for everyone else, and used for P0000001 itself.
	testutil.Exec(t, db, `
		INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status)
		VALUES ('3171000000000099', '317101000100100099', 'P0000001', 'Budi Santoso', 2024, 500000, '2024-08-31', 'LUNAS');
		INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada)
		VALUES ('NTPD2408310000001', '3171000000000099', 'P0000001', 'UMKM5', 500000, 25000, 0, 475000, now())`)

	cases := []struct {
		name, body, code string
		status           int
	}{
		{"malformed json", `{`, "VALIDASI_GAGAL", 400},
		{"unknown field", `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10","x":1}`, "VALIDASI_GAGAL", 400},
		{"bad kode bayar", `{"kode_bayar":"123","kode_insentif":"PBB10"}`, "VALIDASI_GAGAL", 400},
		{"missing kode insentif", `{"kode_bayar":"3171000000000001"}`, "VALIDASI_GAGAL", 400},
		{"wrong type", `{"kode_bayar":3171000000000001,"kode_insentif":"PBB10"}`, "VALIDASI_GAGAL", 400},
		{"tagihan not found", `{"kode_bayar":"3171999999999999","kode_insentif":"PBB10"}`, "TAGIHAN_TIDAK_DITEMUKAN", 404},
		{"already paid", `{"kode_bayar":"3171000000000006","kode_insentif":"PBB10"}`, "TAGIHAN_SUDAH_LUNAS", 409},
		{"paid beats missing program", `{"kode_bayar":"3171000000000006","kode_insentif":"NOPE"}`, "TAGIHAN_SUDAH_LUNAS", 409},
		{"program not found", `{"kode_bayar":"3171000000000001","kode_insentif":"NOPE"}`, "INSENTIF_TIDAK_DITEMUKAN", 404},
		{"not yet valid", `{"kode_bayar":"3171000000000001","kode_insentif":"AKHIR"}`, "INSENTIF_BELUM_BERLAKU", 422},
		{"expired", `{"kode_bayar":"3171000000000001","kode_insentif":"MERDEKA80"}`, "INSENTIF_KEDALUWARSA", 422},
		{"below minimum", `{"kode_bayar":"3171000000000004","kode_insentif":"PBB10"}`, "POKOK_DI_BAWAH_MINIMUM", 422},
		{"npwpd already used it", `{"kode_bayar":"3171000000000001","kode_insentif":"UMKM5"}`, "INSENTIF_SUDAH_DIPAKAI", 409},
		{"quota exhausted", `{"kode_bayar":"3171000000000004","kode_insentif":"UMKM5"}`, "KUOTA_HABIS", 409},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := post(srv, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tc.status, rec.Body)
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

func TestValidasiUsesWIBCalendarDate(t *testing.T) {
	db, _ := seed(t)
	// 17:30 UTC on 17 Aug is 00:30 WIB on 18 Aug: MERDEKA80 ended on 17 Aug (WIB).
	srv := server.New(db, clock.Fixed{T: time.Date(2025, 8, 17, 17, 30, 0, 0, time.UTC)})
	rec := post(srv, `{"kode_bayar":"3171000000000001","kode_insentif":"MERDEKA80"}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "INSENTIF_KEDALUWARSA") {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}

	// 16:59 UTC on 17 Aug is 23:59 WIB on 17 Aug: still the last valid day.
	srv = server.New(db, clock.Fixed{T: time.Date(2025, 8, 17, 16, 59, 0, 0, time.UTC)})
	rec = post(srv, `{"kode_bayar":"3171000000000001","kode_insentif":"MERDEKA80"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}
