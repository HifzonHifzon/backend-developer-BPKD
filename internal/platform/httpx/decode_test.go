package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sample struct {
	Kode   string `json:"kode"`
	Jumlah *int64 `json:"jumlah"`
}

func decode(body string) (*httptest.ResponseRecorder, error) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	var dst sample
	err := DecodeJSON(rec, req, &dst)
	return rec, err
}

func TestDecodeJSONValid(t *testing.T) {
	for name, body := range map[string]string{
		"object":              `{"kode":"A","jumlah":5}`,
		"trailing whitespace": "{\"kode\":\"A\"}\n  \t",
		"empty object":        `{}`,
		"null for pointer":    `{"jumlah":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decode(body); err != nil {
				t.Fatalf("DecodeJSON(%q) = %v", body, err)
			}
		})
	}
}

func TestDecodeJSONMessages(t *testing.T) {
	cases := []struct {
		name, body, wantMessage string
	}{
		{"empty body", ``, "Body request wajib diisi"},
		{"whitespace only", "  \n", "Body request wajib diisi"},
		{"syntax error", `{"kode":`, "Body request bukan JSON yang valid"},
		{"single quotes", `{'kode':'A'}`, "Body request bukan JSON yang valid"},
		{"not an object", `[1,2]`, "Body request harus berupa objek JSON"},
		{"unknown field", `{"kode":"A","lain":1}`, "Field 'lain' tidak dikenal"},
		{"unknown field with odd name", `{"` + strings.Repeat("x", 80) + `":1}`, "Body request memuat field yang tidak dikenal"},
		{"number for text", `{"kode":123}`, "Field 'kode' harus berupa teks"},
		{"string for number", `{"jumlah":"5"}`, "Field 'jumlah' harus berupa bilangan bulat"},
		{"fraction for integer", `{"jumlah":5.5}`, "Field 'jumlah' harus berupa bilangan bulat"},
		{"second object", `{"kode":"A"}{"kode":"B"}`, "Body request hanya boleh berisi satu objek JSON"},
		{"garbage after object", `{"kode":"A"} xyz`, "Body request hanya boleh berisi satu objek JSON"},
		{"too large", `{"kode":"` + strings.Repeat("a", maxBodyBytes) + `"}`, "Body request terlalu besar (maksimal 1 MiB)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := decode(tc.body)
			if err == nil {
				t.Fatalf("DecodeJSON(%.40q) accepted the body", tc.body)
			}
			// The error must render as the standard 400 VALIDASI_GAGAL body
			// carrying exactly the expected message, nothing internal.
			WriteError(rec, err)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			var got ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Error.Code != "VALIDASI_GAGAL" || got.Error.Message != tc.wantMessage {
				t.Fatalf("error = %+v, want VALIDASI_GAGAL %q", got.Error, tc.wantMessage)
			}
		})
	}
}
