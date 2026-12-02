package pembayaran

import (
	"net/http"
	"strings"

	"ebayar/internal/insentif"
	"ebayar/internal/platform/clock"
	"ebayar/internal/platform/httpx"
	"ebayar/internal/tagihan"
)

// Handler serves POST /tagihan/{kode_bayar}/bayar.
type Handler struct {
	repo  *Repository
	clock clock.Clock
}

// NewHandler creates a Handler.
func NewHandler(repo *Repository, clk clock.Clock) *Handler {
	return &Handler{repo: repo, clock: clk}
}

// Register adds the handler's routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /tagihan/{kode_bayar}/bayar", h.bayar)
}

type bayarRequest struct {
	KodeInsentif *string `json:"kode_insentif"`
	JumlahBayar  *int64  `json:"jumlah_bayar"`
}

func (h *Handler) bayar(w http.ResponseWriter, r *http.Request) {
	kodeBayar := r.PathValue("kode_bayar")
	if !tagihan.ValidKodeBayar(kodeBayar) {
		httpx.WriteError(w, tagihan.ErrKodeBayarTidakValid)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if !ValidIdempotencyKey(key) {
		httpx.WriteError(w, ErrIdempotencyKeyWajib)
		return
	}
	var body bayarRequest
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if body.JumlahBayar == nil {
		httpx.WriteError(w, ErrJumlahBayarWajib)
		return
	}
	if *body.JumlahBayar < 0 {
		httpx.WriteError(w, ErrJumlahBayarNegatif)
		return
	}
	if body.KodeInsentif != nil {
		// Sanitize before validating and before the idempotency fingerprint is
		// computed, so " PBB10 " and "PBB10" are the same request.
		trimmed := strings.TrimSpace(*body.KodeInsentif)
		body.KodeInsentif = &trimmed
		switch {
		case *body.KodeInsentif == "":
			httpx.WriteError(w, ErrKodeInsentifKosong)
			return
		case !insentif.ValidKodeInsentif(*body.KodeInsentif):
			httpx.WriteError(w, insentif.ErrKodeInsentifTidakValid)
			return
		}
	}

	hasil, err := h.repo.Bayar(r.Context(), h.clock, Permintaan{
		KodeBayar:      kodeBayar,
		KodeInsentif:   body.KodeInsentif,
		JumlahBayar:    *body.JumlahBayar,
		IdempotencyKey: key,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteRawJSON(w, hasil.Status, hasil.Body)
}
