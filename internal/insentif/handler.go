package insentif

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"ebayar/internal/platform/apperr"
	"ebayar/internal/platform/clock"
	"ebayar/internal/platform/httpx"
	"ebayar/internal/tagihan"
)

// Handler serves the /insentif endpoints.
type Handler struct {
	repo    *Repository
	tagihan *tagihan.Repository
	clock   clock.Clock
}

// NewHandler creates a Handler.
func NewHandler(repo *Repository, tagihanRepo *tagihan.Repository, clk clock.Clock) *Handler {
	return &Handler{repo: repo, tagihan: tagihanRepo, clock: clk}
}

// Register adds the handler's routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /insentif/validasi", h.validasi)
}

var kodeInsentifPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// ValidKodeInsentif reports whether kode has the incentive code format.
func ValidKodeInsentif(kode string) bool {
	return kodeInsentifPattern.MatchString(kode)
}

// Validation errors for the incentive code. Both are VALIDASI_GAGAL (400); the
// message tells the caller whether the field is missing or malformed.
var (
	ErrKodeInsentifWajib      = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'kode_insentif' wajib diisi")
	ErrKodeInsentifTidakValid = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'kode_insentif' hanya boleh berisi huruf, angka, '-' atau '_' (maksimal 32 karakter)")
	errKodeBayarWajib         = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Field 'kode_bayar' wajib diisi")
)

type validasiRequest struct {
	KodeBayar    string `json:"kode_bayar"`
	KodeInsentif string `json:"kode_insentif"`
}

// validasiResponse is the JSON body of POST /insentif/validasi.
type validasiResponse struct {
	KodeBayar    string `json:"kode_bayar"`
	KodeInsentif string `json:"kode_insentif"`
	Pokok        int64  `json:"pokok"`
	Potongan     int64  `json:"potongan"`
	Denda        int64  `json:"denda"`
	TotalBayar   int64  `json:"total_bayar"`
}

func (h *Handler) validasi(w http.ResponseWriter, r *http.Request) {
	var req validasiRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	// Sanitize: gateways sometimes pad codes with spaces or newlines. Only the
	// edges are trimmed; anything else that is not a valid code is rejected below.
	req.KodeBayar = strings.TrimSpace(req.KodeBayar)
	req.KodeInsentif = strings.TrimSpace(req.KodeInsentif)
	if req.KodeBayar == "" {
		httpx.WriteError(w, errKodeBayarWajib)
		return
	}
	if !tagihan.ValidKodeBayar(req.KodeBayar) {
		httpx.WriteError(w, tagihan.ErrKodeBayarTidakValid)
		return
	}
	if req.KodeInsentif == "" {
		httpx.WriteError(w, ErrKodeInsentifWajib)
		return
	}
	if !ValidKodeInsentif(req.KodeInsentif) {
		httpx.WriteError(w, ErrKodeInsentifTidakValid)
		return
	}

	hasil, err := h.hitung(r, req)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, validasiResponse{
		KodeBayar:    req.KodeBayar,
		KodeInsentif: req.KodeInsentif,
		Pokok:        hasil.Pokok,
		Potongan:     hasil.Potongan,
		Denda:        hasil.Denda,
		TotalBayar:   hasil.TotalBayar,
	})
}

// hitung runs the checks in the order fixed by docs/requirements.md §7
// (tagihan, status lunas, insentif, then Program.Evaluasi) without changing
// any data.
//
// Penjelasan: tagihan, program, dan pemakaian dibaca lewat tiga query. Bila
// ketiganya berjalan sebagai query terpisah, sebuah pembayaran yang commit di
// antaranya membuat hasilnya gabungan dua keadaan berbeda (mis. tagihan
// terbaca BELUM_BAYAR tetapi pemakaian insentif sudah terisi oleh pembayaran
// tagihan itu sendiri, sehingga muncul INSENTIF_SUDAH_DIPAKAI yang tidak masuk
// akal). Transaksi REPEATABLE READ read-only memberi satu snapshot untuk
// ketiganya dan menjamin endpoint ini tidak bisa menulis apa pun, sesuai
// requirements §5.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func (h *Handler) hitung(r *http.Request, req validasiRequest) (Perhitungan, error) {
	ctx := r.Context()
	tx, err := h.repo.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Perhitungan{}, fmt.Errorf("begin validasi insentif: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	t, err := h.tagihan.GetByKodeBayarTx(ctx, tx, req.KodeBayar)
	if err != nil {
		return Perhitungan{}, err
	}
	if err := t.CekBisaDibayar(); err != nil {
		return Perhitungan{}, err
	}
	p, err := h.repo.GetByKodeTx(ctx, tx, req.KodeInsentif)
	if err != nil {
		return Perhitungan{}, err
	}
	sudahDipakai, terpakai, err := Pemakaian(ctx, tx, p.Kode, t.NPWPD)
	if err != nil {
		return Perhitungan{}, err
	}
	hasil, err := Hitung(t, &p, clock.TanggalWIB(h.clock.Now()), sudahDipakai, terpakai)
	if err != nil {
		return Perhitungan{}, fmt.Errorf("validasi insentif %s untuk %s: %w", p.Kode, t.KodeBayar, err)
	}
	return hasil, nil
}
