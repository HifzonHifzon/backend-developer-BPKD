// Package httpx holds the JSON request/response helpers shared by all handlers.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"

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

// DecodeJSON decodes a JSON request body into dst. Unknown fields, data after
// the first JSON value, and bodies larger than 1 MiB are rejected. Every
// failure is a VALIDASI_GAGAL (400) whose message says what is wrong.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode body: %w", errors.Join(bodyError(err), err))
	}
	// Only whitespace may follow the value. Token returns io.EOF in that case;
	// a second value ({"a":1}{"b":2}) or garbage would otherwise be ignored.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return fmt.Errorf("decode body: %w", errors.Join(errBodyTerlaluBesar, err))
		}
		return fmt.Errorf("decode body: %w", errors.Join(errBodyBerlebih, err))
	}
	return nil
}

var (
	errBodyKosong       = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request wajib diisi")
	errBodyTerlaluBesar = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request terlalu besar (maksimal 1 MiB)")
	errBodyBerlebih     = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request hanya boleh berisi satu objek JSON")
	errBodyBukanObjek   = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request harus berupa objek JSON")
)

// fieldNamePattern limits which unknown field names are echoed back in a
// message; anything else gets a generic message instead.
var fieldNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,40}$`)

// bodyError turns a json decoding error into the business error that tells
// the caller what to fix.
func bodyError(err error) error {
	var (
		typeErr  *json.UnmarshalTypeError
		tooLarge *http.MaxBytesError
	)
	switch {
	case errors.Is(err, io.EOF):
		return errBodyKosong
	case errors.As(err, &tooLarge):
		return errBodyTerlaluBesar
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return errBodyBukanObjek
		}
		return apperr.New(apperr.Invalid, "VALIDASI_GAGAL",
			fmt.Sprintf("Field '%s' harus berupa %s", typeErr.Field, jenisJSON(typeErr.Type)))
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		name, uerr := strconv.Unquote(strings.TrimPrefix(err.Error(), "json: unknown field "))
		if uerr != nil || !fieldNamePattern.MatchString(name) {
			return apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Body request memuat field yang tidak dikenal")
		}
		return apperr.New(apperr.Invalid, "VALIDASI_GAGAL", fmt.Sprintf("Field '%s' tidak dikenal", name))
	default:
		return ErrInvalidJSON
	}
}

// jenisJSON describes a Go type in the words used by API users.
func jenisJSON(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "teks"
	case reflect.Int, reflect.Int32, reflect.Int64:
		return "bilangan bulat"
	default:
		return "tipe yang sesuai"
	}
}

// Recover wraps next so that a panic in any handler becomes the standard
// 500 INTERNAL_ERROR response instead of a dropped connection.
//
// Penjelasan: tanpa ini, net/http menangkap panic sendiri lalu memutus koneksi
// tanpa body, sehingga gateway bank melihat error jaringan, bukan JSON standar,
// dan tidak bisa membedakannya dari timeout. Stack trace hanya ditulis ke log;
// body response tetap tidak membocorkan apa pun. http.ErrAbortHandler
// dilempar ulang karena itu sinyal sengaja dari net/http untuk menghentikan
// response.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			slog.Error("panic in handler", "method", r.Method, "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
			WriteError(w, fmt.Errorf("panic: %v", rec))
		}()
		next.ServeHTTP(w, r)
	})
}
