// Package httpx holds the JSON request/response helpers shared by all handlers.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"ebayar/internal/platform/apperr"
)

const maxBodyBytes = 1 << 20

// ErrorResponse is the error body returned by every endpoint:
//
//	{"error": {"code": "TAGIHAN_TIDAK_DITEMUKAN", "message": "..."}}
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail is the inner object of ErrorResponse.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrInvalidJSON is returned by DecodeJSON for a body that cannot be parsed.
var ErrInvalidJSON = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request bukan JSON yang valid")

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json response", "err", err)
	}
}

// WriteRawJSON writes body, which must already be valid JSON, with the given
// status. Use it to replay a stored response byte for byte.
func WriteRawJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(body[:len(body):len(body)], '\n')); err != nil {
		slog.Error("write raw json response", "err", err)
	}
}

// WriteError writes err in the standard error format. Business errors keep
// their code; anything else is logged and hidden behind INTERNAL_ERROR.
func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		slog.Error("unhandled error", "err", err)
		WriteJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{Code: "INTERNAL_ERROR", Message: "Terjadi kesalahan pada server"},
		})
		return
	}
	WriteJSON(w, statusFor(appErr.Kind), ErrorResponse{
		Error: ErrorDetail{Code: appErr.Code, Message: appErr.Message},
	})
}

func statusFor(kind apperr.Kind) int {
	switch kind {
	case apperr.Invalid:
		return http.StatusBadRequest
	case apperr.NotFound:
		return http.StatusNotFound
	case apperr.Conflict:
		return http.StatusConflict
	case apperr.Unprocessable:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// DecodeJSON decodes a JSON request body into dst. Unknown fields and bodies
// larger than 1 MiB are rejected.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode body: %w", errors.Join(ErrInvalidJSON, err))
	}
	return nil
}
