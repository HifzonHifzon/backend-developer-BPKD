package pembayaran_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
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
		('3171000000000003', '317402000200200030', 'P0000002', 'Siti Aminah',  2025,  1000000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000004', '317402000200200040', 'P0000003', 'CV Maju Jaya', 2025,    85000, '2025-08-31', 'BELUM_BAYAR'),
		('3171000000000005', '317505000300300050', 'P0000004', 'PT Sentosa',   2024,  4200000, '2024-08-31', 'BELUM_BAYAR'),
		('3171000000000006', '317505000300300060', 'P0000005', 'Rahmat',       2025,   750000, '2025-08-31', 'LUNAS')`)
	testutil.Exec(t, db, `
		INSERT INTO program_insentif (kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai) VALUES
		('PBB10',     'Diskon 10%',  'PERSEN',  10,    NULL,   100000, 50000, '2025-07-01', '2025-08-31'),
		('MERDEKA80', 'Rp80.000',    'NOMINAL', 80000, NULL,   500000, 1000,  '2025-08-01', '2025-08-17'),
		('UMKM5',     'UMKM 5%',     'PERSEN',  5,     250000, 0,      1,     '2025-07-01', '2025-12-31'),
		('AKHIR',     'Mulai besok', 'PERSEN',  10,    NULL,   0,      10,    '2025-08-21', '2025-12-31')`)
	return db, server.New(db, duapuluhAgustus)
}

// bayar sends POST /tagihan/{kode}/bayar. An empty key sends no header.
func bayar(srv http.Handler, kode, key, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tagihan/"+kode+"/bayar", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	srv.ServeHTTP(rec, req)
	return rec
}

func count(t *testing.T, db *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", sql, err)
	}
	return n
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body, err)
	}
	if body.Error.Message == "" {
		t.Fatalf("error without message: %s", rec.Body)
	}
	return body.Error.Code
}

type bukti struct {
	NTPD         string  `json:"ntpd"`
	KodeBayar    string  `json:"kode_bayar"`
	KodeInsentif *string `json:"kode_insentif"`
	Pokok        int64   `json:"pokok"`
	Potongan     int64   `json:"potongan"`
	Denda        int64   `json:"denda"`
	TotalBayar   int64   `json:"total_bayar"`
	DibayarPada  string  `json:"dibayar_pada"`
}

func decodeBukti(t *testing.T, rec *httptest.ResponseRecorder) bukti {
	t.Helper()
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var b bukti
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return b
}

var ntpdPattern = regexp.MustCompile(`^NTPD250820[0-9]{7}$`)

func TestBayarWithoutInsentif(t *testing.T) {
	db, srv := seed(t)
	rec := bayar(srv, "3171000000000001", "key-1", `{"jumlah_bayar":1000000}`)
	b := decodeBukti(t, rec)

	if !ntpdPattern.MatchString(b.NTPD) {
		t.Fatalf("ntpd = %q", b.NTPD)
	}
	if b.KodeInsentif != nil || b.Pokok != 1_000_000 || b.Potongan != 0 || b.Denda != 0 || b.TotalBayar != 1_000_000 {
		t.Fatalf("bukti = %+v", b)
	}
	if b.DibayarPada != "2025-08-20T10:00:00+07:00" {
		t.Fatalf("dibayar_pada = %q", b.DibayarPada)
	}
	if !strings.Contains(rec.Body.String(), `"kode_insentif":null`) {
		t.Fatalf("kode_insentif must be an explicit null: %s", rec.Body)
	}
	if n := count(t, db, `SELECT count(*) FROM tagihan WHERE kode_bayar = '3171000000000001' AND status = 'LUNAS'`); n != 1 {
		t.Fatal("tagihan must be LUNAS after payment")
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d", n)
	}
}

func TestBayarWithInsentif(t *testing.T) {
	_, srv := seed(t)
	b := decodeBukti(t, bayar(srv, "3171000000000001", "key-1", `{"kode_insentif":"PBB10","jumlah_bayar":900000}`))
	if b.KodeInsentif == nil || *b.KodeInsentif != "PBB10" || b.Potongan != 100_000 || b.TotalBayar != 900_000 {
		t.Fatalf("bukti = %+v", b)
	}
}

func TestBayarLateAddsPenaltyFromFullPokok(t *testing.T) {
	_, srv := seed(t)
	// 12 months late: denda = 12% of 4.200.000 = 504.000; UMKM5 gives 210.000.
	b := decodeBukti(t, bayar(srv, "3171000000000005", "key-1", `{"kode_insentif":"UMKM5","jumlah_bayar":4494000}`))
	if b.Denda != 504_000 || b.Potongan != 210_000 || b.TotalBayar != 4_494_000 {
		t.Fatalf("bukti = %+v", b)
	}
}

func TestBayarReplayReturnsIdenticalResponse(t *testing.T) {
	db, srv := seed(t)
	body := `{"kode_insentif":"PBB10","jumlah_bayar":900000}`
	first := bayar(srv, "3171000000000001", "key-1", body)
	second := bayar(srv, "3171000000000001", "key-1", body)

	if second.Code != first.Code || second.Body.String() != first.Body.String() {
		t.Fatalf("replay differs:\nfirst  %d %s\nsecond %d %s", first.Code, first.Body, second.Code, second.Body)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}

func TestBayarReplayIgnoresCurrentBillState(t *testing.T) {
	_, srv := seed(t)
	body := `{"jumlah_bayar":1000000}`
	first := bayar(srv, "3171000000000001", "key-1", body)
	// The bill is LUNAS now, but the retry of the same request still succeeds.
	replay := bayar(srv, "3171000000000001", "key-1", body)
	if replay.Code != http.StatusCreated || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay = %d %s", replay.Code, replay.Body)
	}
}

func TestBayarKeyReusedForDifferentRequest(t *testing.T) {
	db, srv := seed(t)
	decodeBukti(t, bayar(srv, "3171000000000001", "key-1", `{"jumlah_bayar":1000000}`))

	cases := []struct{ name, kode, body string }{
		{"other bill", "3171000000000003", `{"jumlah_bayar":1000000}`},
		{"other amount", "3171000000000001", `{"jumlah_bayar":1}`},
		{"other incentive", "3171000000000001", `{"kode_insentif":"PBB10","jumlah_bayar":1000000}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := bayar(srv, tc.kode, "key-1", tc.body)
			if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "IDEMPOTENCY_KEY_DIPAKAI" {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
		})
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}

func TestBayarFailedRequestIsNotStoredAndCanBeRetried(t *testing.T) {
	db, srv := seed(t)
	rec := bayar(srv, "3171000000000001", "key-1", `{"jumlah_bayar":999}`)
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "JUMLAH_TIDAK_SESUAI" {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if n := count(t, db, `SELECT count(*) FROM idempotency_key`); n != 0 {
		t.Fatalf("idempotency rows = %d, want 0", n)
	}
	if n := count(t, db, `SELECT count(*) FROM tagihan WHERE status = 'LUNAS' AND kode_bayar = '3171000000000001'`); n != 0 {
		t.Fatal("a rejected payment must leave the bill unpaid")
	}
	// Same key, now with the right amount.
	decodeBukti(t, bayar(srv, "3171000000000001", "key-1", `{"jumlah_bayar":1000000}`))
}

func TestBayarPayingTwiceWithDifferentKeys(t *testing.T) {
	db, srv := seed(t)
	decodeBukti(t, bayar(srv, "3171000000000001", "key-1", `{"jumlah_bayar":1000000}`))
	rec := bayar(srv, "3171000000000001", "key-2", `{"jumlah_bayar":1000000}`)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "TAGIHAN_SUDAH_LUNAS" {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}

func TestBayarIdempotencyKeyFormat(t *testing.T) {
	_, srv := seed(t)
	keys := map[string]string{
		"missing":   "",
		"too long":  strings.Repeat("a", 65),
		"space":     "key 1",
		"slash":     "key/1",
		"non ascii": "kunci-é",
	}
	for name, key := range keys {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/tagihan/3171000000000001/bayar", strings.NewReader(`{"jumlah_bayar":1000000}`))
			if key != "" {
				req.Header.Set("Idempotency-Key", key)
			}
			srv.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "IDEMPOTENCY_KEY_WAJIB" {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
		})
	}
	// Boundary values are accepted: 64 characters and every allowed symbol.
	decodeBukti(t, bayar(srv, "3171000000000001", strings.Repeat("a", 63)+"-", `{"jumlah_bayar":1000000}`))
	decodeBukti(t, bayar(srv, "3171000000000003", "A_b-9", `{"jumlah_bayar":1000000}`))
}

func TestBayarErrors(t *testing.T) {
	db, srv := seed(t)
	// UMKM5 has quota 1 and P0000001 already used it.
	testutil.Exec(t, db, `
		INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status)
		VALUES ('3171000000000099', '317101000100100099', 'P0000001', 'Budi Santoso', 2024, 500000, '2024-08-31', 'LUNAS');
		INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada)
		VALUES ('NTPD2408310000001', '3171000000000099', 'P0000001', 'UMKM5', 500000, 25000, 0, 475000, now())`)

	cases := []struct {
		name, kode, body, code string
		status                 int
	}{
		{"malformed json", "3171000000000001", `{`, "VALIDASI_GAGAL", 400},
		{"empty body", "3171000000000001", ``, "VALIDASI_GAGAL", 400},
		{"unknown field", "3171000000000001", `{"jumlah_bayar":1000000,"x":1}`, "VALIDASI_GAGAL", 400},
		{"missing amount", "3171000000000001", `{}`, "VALIDASI_GAGAL", 400},
		{"negative amount", "3171000000000001", `{"jumlah_bayar":-1}`, "VALIDASI_GAGAL", 400},
		{"fractional amount", "3171000000000001", `{"jumlah_bayar":1000000.5}`, "VALIDASI_GAGAL", 400},
		{"amount as string", "3171000000000001", `{"jumlah_bayar":"1000000"}`, "VALIDASI_GAGAL", 400},
		{"empty incentive code", "3171000000000001", `{"kode_insentif":"","jumlah_bayar":1000000}`, "VALIDASI_GAGAL", 400},
		{"bad kode bayar", "123", `{"jumlah_bayar":1000000}`, "VALIDASI_GAGAL", 400},
		{"tagihan not found", "3171999999999999", `{"jumlah_bayar":1000000}`, "TAGIHAN_TIDAK_DITEMUKAN", 404},
		{"already paid", "3171000000000006", `{"jumlah_bayar":750000}`, "TAGIHAN_SUDAH_LUNAS", 409},
		{"paid beats missing program", "3171000000000006", `{"kode_insentif":"NOPE","jumlah_bayar":1}`, "TAGIHAN_SUDAH_LUNAS", 409},
		{"program not found", "3171000000000001", `{"kode_insentif":"NOPE","jumlah_bayar":1000000}`, "INSENTIF_TIDAK_DITEMUKAN", 404},
		{"not yet valid", "3171000000000001", `{"kode_insentif":"AKHIR","jumlah_bayar":900000}`, "INSENTIF_BELUM_BERLAKU", 422},
		{"expired", "3171000000000001", `{"kode_insentif":"MERDEKA80","jumlah_bayar":920000}`, "INSENTIF_KEDALUWARSA", 422},
		{"below minimum", "3171000000000004", `{"kode_insentif":"PBB10","jumlah_bayar":76500}`, "POKOK_DI_BAWAH_MINIMUM", 422},
		{"npwpd already used it", "3171000000000001", `{"kode_insentif":"UMKM5","jumlah_bayar":950000}`, "INSENTIF_SUDAH_DIPAKAI", 409},
		{"quota exhausted", "3171000000000004", `{"kode_insentif":"UMKM5","jumlah_bayar":80750}`, "KUOTA_HABIS", 409},
		{"quota beats wrong amount", "3171000000000004", `{"kode_insentif":"UMKM5","jumlah_bayar":1}`, "KUOTA_HABIS", 409},
		{"wrong amount", "3171000000000001", `{"kode_insentif":"PBB10","jumlah_bayar":1000000}`, "JUMLAH_TIDAK_SESUAI", 422},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := bayar(srv, tc.kode, "key-"+strings.ReplaceAll(tc.name, " ", "-"), tc.body)
			if rec.Code != tc.status || errorCode(t, rec) != tc.code {
				t.Fatalf("status = %d, want %d (%s), body = %s", rec.Code, tc.status, tc.code, rec.Body)
			}
		})
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d: a failed request must not write a payment", n)
	}
}

func TestBayarUsesWIBCalendarDate(t *testing.T) {
	db, _ := seed(t)
	// 00:30 WIB on 18 Aug: MERDEKA80 ended on 17 Aug.
	late := server.New(db, clock.Fixed{T: time.Date(2025, 8, 17, 17, 30, 0, 0, time.UTC)})
	rec := bayar(late, "3171000000000001", "key-1", `{"kode_insentif":"MERDEKA80","jumlah_bayar":920000}`)
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "INSENTIF_KEDALUWARSA" {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	// 23:59 WIB on 17 Aug: the last valid day.
	last := server.New(db, clock.Fixed{T: time.Date(2025, 8, 17, 16, 59, 0, 0, time.UTC)})
	b := decodeBukti(t, bayar(last, "3171000000000001", "key-2", `{"kode_insentif":"MERDEKA80","jumlah_bayar":920000}`))
	if b.Potongan != 80_000 || b.DibayarPada != "2025-08-17T23:59:00+07:00" {
		t.Fatalf("bukti = %+v", b)
	}
}

func TestBayarNTPDStaysUniqueBeyondSevenDigitSequence(t *testing.T) {
	db, srv := seed(t)
	// Put the sequence right before the 7-digit limit: the 3rd payment needs 8 digits.
	testutil.Exec(t, db, `SELECT setval('ntpd_seq', 9999998)`)

	seen := map[string]bool{}
	for i, kode := range []string{"3171000000000001", "3171000000000003", "3171000000000004"} {
		jumlah := map[string]string{"3171000000000001": "1000000", "3171000000000003": "1000000", "3171000000000004": "85000"}[kode]
		b := decodeBukti(t, bayar(srv, kode, fmt.Sprintf("key-%d", i), `{"jumlah_bayar":`+jumlah+`}`))
		if seen[b.NTPD] {
			t.Fatalf("ntpd %s issued twice", b.NTPD)
		}
		seen[b.NTPD] = true
	}
	if !seen["NTPD2508209999999"] || !seen["NTPD25082010000000"] {
		t.Fatalf("ntpd values = %v, want the 7-digit limit followed by an 8-digit number", seen)
	}
}

func mustJSON(t *testing.T, data []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(data, dst); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
}
