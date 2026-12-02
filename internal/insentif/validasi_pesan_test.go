package insentif_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestValidasiInputMessages(t *testing.T) {
	_, srv := seed(t)
	cases := []struct {
		name, body, want string
	}{
		{"empty body", ``, "Body request wajib diisi"},
		{"missing kode bayar", `{"kode_insentif":"PBB10"}`, "Field 'kode_bayar' wajib diisi"},
		{"malformed kode bayar", `{"kode_bayar":"123","kode_insentif":"PBB10"}`, "Kode bayar harus 16 digit angka"},
		{"missing kode insentif", `{"kode_bayar":"3171000000000001"}`, "Field 'kode_insentif' wajib diisi"},
		{"empty kode insentif", `{"kode_bayar":"3171000000000001","kode_insentif":""}`, "Field 'kode_insentif' wajib diisi"},
		{"malformed kode insentif", `{"kode_bayar":"3171000000000001","kode_insentif":"PBB 10!"}`, "Field 'kode_insentif' hanya boleh berisi huruf, angka, '-' atau '_' (maksimal 32 karakter)"},
		{"unknown field", `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10","x":1}`, "Field 'x' tidak dikenal"},
		{"number for kode bayar", `{"kode_bayar":3171000000000001,"kode_insentif":"PBB10"}`, "Field 'kode_bayar' harus berupa teks"},
		{"extra data after object", `{"kode_bayar":"3171000000000001","kode_insentif":"PBB10"}{}`, "Body request hanya boleh berisi satu objek JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := post(srv, tc.body)
			var got struct {
				Error struct{ Code, Message string } `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode %q: %v", rec.Body, err)
			}
			if rec.Code != http.StatusBadRequest || got.Error.Code != "VALIDASI_GAGAL" || got.Error.Message != tc.want {
				t.Fatalf("status = %d, error = %+v, want 400 VALIDASI_GAGAL %q", rec.Code, got.Error, tc.want)
			}
		})
	}
}
