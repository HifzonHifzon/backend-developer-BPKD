package pembayaran_test

import (
	"net/http"
	"testing"
)

func TestBayarInputMessages(t *testing.T) {
	_, srv := seed(t)
	cases := []struct {
		name, kode, body, want string
	}{
		{"malformed kode bayar", "123", `{"jumlah_bayar":1}`, "Kode bayar harus 16 digit angka"},
		{"empty body", "3171000000000001", ``, "Body request wajib diisi"},
		{"missing amount", "3171000000000001", `{}`, "Field 'jumlah_bayar' wajib diisi"},
		{"null amount", "3171000000000001", `{"jumlah_bayar":null}`, "Field 'jumlah_bayar' wajib diisi"},
		{"negative amount", "3171000000000001", `{"jumlah_bayar":-5}`, "Field 'jumlah_bayar' tidak boleh negatif"},
		{"fractional amount", "3171000000000001", `{"jumlah_bayar":1000000.5}`, "Field 'jumlah_bayar' harus berupa bilangan bulat"},
		{"amount as text", "3171000000000001", `{"jumlah_bayar":"1000000"}`, "Field 'jumlah_bayar' harus berupa bilangan bulat"},
		{"empty incentive", "3171000000000001", `{"kode_insentif":"","jumlah_bayar":1}`, "Field 'kode_insentif' tidak boleh kosong; hilangkan field ini bila tidak memakai insentif"},
		{"malformed incentive", "3171000000000001", `{"kode_insentif":"PBB 10!","jumlah_bayar":1}`, "Field 'kode_insentif' hanya boleh berisi huruf, angka, '-' atau '_' (maksimal 32 karakter)"},
		{"unknown field", "3171000000000001", `{"jumlah_bayar":1,"jumlah":2}`, "Field 'jumlah' tidak dikenal"},
		{"extra data after object", "3171000000000001", `{"jumlah_bayar":1000000}{"jumlah_bayar":1}`, "Body request hanya boleh berisi satu objek JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := bayar(srv, tc.kode, "key-pesan", tc.body)
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "VALIDASI_GAGAL" {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
			var msg struct {
				Error struct{ Message string } `json:"error"`
			}
			mustJSON(t, rec.Body.Bytes(), &msg)
			if msg.Error.Message != tc.want {
				t.Fatalf("message = %q, want %q", msg.Error.Message, tc.want)
			}
		})
	}
}
