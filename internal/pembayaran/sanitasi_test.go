package pembayaran_test

import (
	"net/http"
	"testing"
)

func TestBayarTrimsPaddedIncentiveCode(t *testing.T) {
	db, srv := seed(t)
	b := decodeBukti(t, bayar(srv, "3171000000000001", "key-pad", `{"kode_insentif":"  PBB10\n","jumlah_bayar":900000}`))
	if b.KodeInsentif == nil || *b.KodeInsentif != "PBB10" {
		t.Fatalf("kode_insentif = %v, want PBB10 without padding", b.KodeInsentif)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran WHERE kode_insentif = 'PBB10'`); n != 1 {
		t.Fatalf("payments stored with the clean code = %d, want 1", n)
	}
}

func TestBayarPaddedAndCleanCodeAreTheSameIdempotentRequest(t *testing.T) {
	db, srv := seed(t)
	first := bayar(srv, "3171000000000001", "key-same", `{"kode_insentif":"PBB10","jumlah_bayar":900000}`)
	// Same key, same meaning, only padded: it must replay, not be rejected as a different request.
	replay := bayar(srv, "3171000000000001", "key-same", `{"kode_insentif":" PBB10 ","jumlah_bayar":900000}`)
	if replay.Code != http.StatusCreated || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay = %d %s, want the first response %s", replay.Code, replay.Body, first.Body)
	}
	if n := count(t, db, `SELECT count(*) FROM pembayaran`); n != 1 {
		t.Fatalf("pembayaran rows = %d, want 1", n)
	}
}

func TestBayarSanitizationDoesNotLoosenValidation(t *testing.T) {
	_, srv := seed(t)
	cases := map[string]string{
		"only spaces":       `{"kode_insentif":"   ","jumlah_bayar":900000}`,
		"space inside":      `{"kode_insentif":"PBB 10","jumlah_bayar":900000}`,
		"control character": `{"kode_insentif":"PBB\u000010","jumlah_bayar":900000}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := bayar(srv, "3171000000000001", "key-"+name[:3], body); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "VALIDASI_GAGAL" {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
		})
	}
}
