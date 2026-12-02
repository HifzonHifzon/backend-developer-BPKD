package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ebayar/internal/platform/apperr"
)

// Setiap Kind harus selalu dipetakan ke status yang sama, karena klien
// (gateway bank) memutuskan retry atau tidak berdasarkan status ini.
func TestWriteErrorMapsEveryKindToStatus(t *testing.T) {
	tests := []struct {
		kind apperr.Kind
		want int
	}{
		{apperr.Invalid, http.StatusBadRequest},
		{apperr.NotFound, http.StatusNotFound},
		{apperr.Conflict, http.StatusConflict},
		{apperr.Unprocessable, http.StatusUnprocessableEntity},
		{apperr.Kind(999), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		WriteError(rec, apperr.New(tt.kind, "KODE", "Pesan"))
		if rec.Code != tt.want {
			t.Errorf("kind %d: status = %d, want %d", tt.kind, rec.Code, tt.want)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("kind %d: Content-Type = %q", tt.kind, ct)
		}
	}
}

// Replay idempotency harus mengembalikan byte yang sama persis dengan yang
// tersimpan, dan tidak boleh mengubah isi slice milik pemanggil.
func TestWriteRawJSONReplaysBodyUnchanged(t *testing.T) {
	stored := []byte(`{"ntpd":"NTPD2509010000001","kode_insentif":null}`)
	rec := httptest.NewRecorder()
	WriteRawJSON(rec, http.StatusCreated, stored)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != string(stored) {
		t.Fatalf("body = %s, want %s", got, stored)
	}
	if string(stored) != `{"ntpd":"NTPD2509010000001","kode_insentif":null}` {
		t.Fatalf("stored body was modified: %s", stored)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
}

func TestDecodeJSONRejectsBadBodies(t *testing.T) {
	type dst struct {
		Nama string `json:"nama"`
	}
	tests := []struct {
		name string
		body string
	}{
		{"bukan json", "bukan json"},
		{"field tidak dikenal", `{"nama":"a","lain":1}`},
		{"tipe salah", `{"nama":123}`},
		{"body kosong", ``},
		{"lebih dari 1 MiB", `{"nama":"` + strings.Repeat("a", maxBodyBytes) + `"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(tt.body))

			err := DecodeJSON(rec, req, &dst{})
			if err == nil {
				t.Fatal("DecodeJSON error = nil, want error")
			}

			// Apa pun penyebabnya, klien harus menerima 400 VALIDASI_GAGAL
			// tanpa detail internal dari decoder.
			out := httptest.NewRecorder()
			WriteError(out, err)
			if out.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", out.Code)
			}
			var body ErrorResponse
			if err := json.Unmarshal(out.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Error.Code != "VALIDASI_GAGAL" {
				t.Fatalf("code = %q, want VALIDASI_GAGAL", body.Error.Code)
			}
			if strings.Contains(body.Error.Message, "json:") || strings.Contains(body.Error.Message, "unknown field") {
				t.Fatalf("message leaks decoder detail: %q", body.Error.Message)
			}
		})
	}
}

func TestDecodeJSONAcceptsValidBody(t *testing.T) {
	var dst struct {
		Nama string `json:"nama"`
	}
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"nama":"Budi"}`))
	if err := DecodeJSON(httptest.NewRecorder(), req, &dst); err != nil {
		t.Fatalf("DecodeJSON: %v", err)
	}
	if dst.Nama != "Budi" {
		t.Fatalf("nama = %q", dst.Nama)
	}
}
