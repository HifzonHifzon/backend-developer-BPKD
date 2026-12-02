package insentif_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidasiTrimsPaddedCodes(t *testing.T) {
	_, srv := seed(t)
	bodies := map[string]string{
		"spaces":          `{"kode_bayar":" 3171000000000001 ","kode_insentif":" PBB10 "}`,
		"tab and newline": `{"kode_bayar":"3171000000000001\n","kode_insentif":"\tPBB10"}`,
		"already clean":   `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10"}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			rec := post(srv, body)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kode_insentif":"PBB10"`) || !strings.Contains(rec.Body.String(), `"kode_bayar":"3171000000000001"`) {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestValidasiSanitizationDoesNotLoosenValidation(t *testing.T) {
	_, srv := seed(t)
	cases := map[string]string{
		"only spaces as kode insentif": `{"kode_bayar":"3171000000000001","kode_insentif":"   "}`,
		"space inside the code":        `{"kode_bayar":"3171000000000001","kode_insentif":"PBB 10"}`,
		"only spaces as kode bayar":    `{"kode_bayar":"  ","kode_insentif":"PBB10"}`,
		"digit inside padded code":     `{"kode_bayar":"3171 000000000001","kode_insentif":"PBB10"}`,
		"control character":            `{"kode_bayar":"3171000000000001","kode_insentif":"PBB\u000010"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := post(srv, body); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "VALIDASI_GAGAL" {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
		})
	}
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return body.Error.Code
}
