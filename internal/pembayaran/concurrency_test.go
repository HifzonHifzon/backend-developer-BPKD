package pembayaran_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"ebayar/internal/testutil"
)

// runParallel calls fn(i) for i in [0, n) at the same moment (all goroutines
// wait on one gate) and returns the recorders in index order.
func runParallel(n int, fn func(i int) *httptest.ResponseRecorder) []*httptest.ResponseRecorder {
	out := make([]*httptest.ResponseRecorder, n)
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			out[i] = fn(i)
		}()
	}
	close(gate)
	wg.Wait()
	return out
}

func statusCounts(t *testing.T, recs []*httptest.ResponseRecorder) (byStatus map[int]int, byCode map[string]int) {
	t.Helper()
	byStatus, byCode = map[int]int{}, map[string]int{}
	for _, rec := range recs {
		byStatus[rec.Code]++
		if rec.Code != http.StatusCreated {
			byCode[errorCode(t, rec)]++
		}
	}
	return byStatus, byCode
}

func TestConcurrentPaymentsNeverExceedQuota(t *testing.T) {
	const kuota, requests = 3, 12
	db, srv := seed(t)
	testutil.Exec(t, db, `UPDATE program_insentif SET kuota = 3 WHERE kode = 'PBB10'`)
	for i := range requests {
		testutil.Exec(t, db, `INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo)
			VALUES ($1, $2, $3, 'WP Uji', 2025, 1000000, '2025-08-31')`,
			fmt.Sprintf("31719000000000%02d", i), fmt.Sprintf("31710000000000%04d", i), fmt.Sprintf("PQ%06d", i))
	}

	recs := runParallel(requests, func(i int) *httptest.ResponseRecorder {
		return bayar(srv, fmt.Sprintf("31719000000000%02d", i), fmt.Sprintf("key-%d", i),
			`{"kode_insentif":"PBB10","jumlah_bayar":900000}`)
	})

	byStatus, byCode := statusCounts(t, recs)
	if byStatus[http.StatusCreated] != kuota || byCode["KUOTA_HABIS"] != requests-kuota {
		t.Fatalf("status counts = %v, error codes = %v", byStatus, byCode)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran WHERE kode_insentif = 'PBB10'`); n != kuota {
		t.Fatalf("payments using the program = %d, want exactly %d", n, kuota)
	}
	if n := count(t, db, `SELECT count(DISTINCT ntpd) FROM pembayaran`); n != kuota {
		t.Fatalf("distinct ntpd = %d, want %d", n, kuota)
	}
	if n := count(t, db, `SELECT count(*) FROM tagihan WHERE status = 'LUNAS' AND nama_wp = 'WP Uji'`); n != kuota {
		t.Fatalf("LUNAS bills = %d, want %d (rejected payments must not mark bills paid)", n, kuota)
	}
}

func TestConcurrentPaymentsSameNPWPDUseProgramOnce(t *testing.T) {
	db, srv := seed(t)
	// P0000001 owns bills ...001 and ...002; both are paid at the same moment
	// with the same program, which one WP may use only once.
	bills := []struct{ kode, body string }{
		{"3171000000000001", `{"kode_insentif":"PBB10","jumlah_bayar":900000}`},
		{"3171000000000002", `{"kode_insentif":"PBB10","jumlah_bayar":12000000}`},
	}
	recs := runParallel(10, func(i int) *httptest.ResponseRecorder {
		b := bills[i%2]
		return bayar(srv, b.kode, fmt.Sprintf("key-%d", i), b.body)
	})

	byStatus, byCode := statusCounts(t, recs)
	if byStatus[http.StatusCreated] != 1 {
		t.Fatalf("status counts = %v, error codes = %v, want exactly one 201", byStatus, byCode)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran WHERE npwpd = 'P0000001' AND kode_insentif = 'PBB10'`); n != 1 {
		t.Fatalf("payments by P0000001 with PBB10 = %d, want 1", n)
	}
	for code := range byCode {
		if code != "INSENTIF_SUDAH_DIPAKAI" && code != "TAGIHAN_SUDAH_LUNAS" {
			t.Fatalf("unexpected error code %s (all codes: %v)", code, byCode)
		}
	}
}

func TestConcurrentPaymentsSameBillDifferentKeys(t *testing.T) {
	db, srv := seed(t)
	recs := runParallel(10, func(i int) *httptest.ResponseRecorder {
		return bayar(srv, "3171000000000001", fmt.Sprintf("key-%d", i), `{"jumlah_bayar":1000000}`)
	})

	byStatus, byCode := statusCounts(t, recs)
	if byStatus[http.StatusCreated] != 1 || byCode["TAGIHAN_SUDAH_LUNAS"] != 9 {
		t.Fatalf("status counts = %v, error codes = %v", byStatus, byCode)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}

func TestConcurrentRetriesWithSameKeyRecordOnePayment(t *testing.T) {
	db, srv := seed(t)
	body := `{"kode_insentif":"PBB10","jumlah_bayar":900000}`
	recs := runParallel(10, func(int) *httptest.ResponseRecorder {
		return bayar(srv, "3171000000000001", "retry-key", body)
	})

	for i, rec := range recs {
		if rec.Code != http.StatusCreated || rec.Body.String() != recs[0].Body.String() {
			t.Fatalf("response %d = %d %s, want the same 201 as the first (%s)", i, rec.Code, rec.Body, recs[0].Body)
		}
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}
