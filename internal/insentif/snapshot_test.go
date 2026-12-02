package insentif_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ebayar/internal/testutil"
)

func bayarRequest(srv http.Handler, kode, key, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tagihan/"+kode+"/bayar", strings.NewReader(body))
	req.Header.Set("Idempotency-Key", key)
	srv.ServeHTTP(rec, req)
	return rec
}

// A bill is paid with the program while the same bill is validated. Each bill
// has its own WP and the quota is large, so the only consistent answers for
// validasi are 200 (read before the payment) and TAGIHAN_SUDAH_LUNAS (read
// after it). INSENTIF_SUDAH_DIPAKAI or KUOTA_HABIS would mean validasi saw the
// bill as unpaid but the payment's usage as already recorded: a mix of two
// states, which a single snapshot rules out.
func TestValidasiNeverMixesStatesWhilePaymentsCommit(t *testing.T) {
	const pairs = 60
	db, srv := seed(t)
	for i := range pairs {
		testutil.Exec(t, db, `INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo)
			VALUES ($1, $2, $3, 'WP Uji', 2025, 1000000, '2025-08-31')`,
			fmt.Sprintf("31719000000000%02d", i), fmt.Sprintf("31710000000000%04d", i), fmt.Sprintf("PS%06d", i))
	}

	gate := make(chan struct{})
	var wg sync.WaitGroup
	validasi := make([]*httptest.ResponseRecorder, pairs)
	pembayaran := make([]*httptest.ResponseRecorder, pairs)
	for i := range pairs {
		kode := fmt.Sprintf("31719000000000%02d", i)
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-gate
			pembayaran[i] = bayarRequest(srv, kode, fmt.Sprintf("key-%d", i), `{"kode_insentif":"PBB10","jumlah_bayar":900000}`)
		}()
		go func() {
			defer wg.Done()
			<-gate
			validasi[i] = post(srv, fmt.Sprintf(`{"kode_bayar":"%s","kode_insentif":"PBB10"}`, kode))
		}()
	}
	close(gate)
	wg.Wait()

	for i := range pairs {
		if pembayaran[i].Code != http.StatusCreated {
			t.Fatalf("payment %d: status = %d, body = %s", i, pembayaran[i].Code, pembayaran[i].Body)
		}
		switch rec := validasi[i]; {
		case rec.Code == http.StatusOK:
		case rec.Code == http.StatusConflict && errorCode(t, rec) == "TAGIHAN_SUDAH_LUNAS":
		default:
			t.Fatalf("validasi %d saw an impossible state: status = %d, body = %s", i, rec.Code, rec.Body)
		}
	}
}
