package tagihan

import (
	"net/http"
	"time"

	"ebayar/internal/platform/clock"
	"ebayar/internal/platform/httpx"
)

// Handler serves the /tagihan endpoints.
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
	mux.HandleFunc("GET /tagihan/{kode_bayar}", h.get)
}

// rincianResponse is the JSON body of GET /tagihan/{kode_bayar}.
type rincianResponse struct {
	KodeBayar  string `json:"kode_bayar"`
	NOP        string `json:"nop"`
	NPWPD      string `json:"npwpd"`
	NamaWP     string `json:"nama_wp"`
	TahunPajak int    `json:"tahun_pajak"`
	Pokok      int64  `json:"pokok"`
	Denda      int64  `json:"denda"`
	Total      int64  `json:"total"`
	JatuhTempo string `json:"jatuh_tempo"`
	Status     Status `json:"status"`
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	kodeBayar := r.PathValue("kode_bayar")
	if !ValidKodeBayar(kodeBayar) {
		httpx.WriteError(w, ErrKodeBayarTidakValid)
		return
	}

	t, err := h.repo.GetByKodeBayar(r.Context(), kodeBayar)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	var denda int64
	if t.Status == StatusBelumBayar {
		denda = HitungDenda(t.Pokok, t.JatuhTempo, clock.TanggalWIB(h.clock.Now()))
	}
	httpx.WriteJSON(w, http.StatusOK, rincianResponse{
		KodeBayar:  t.KodeBayar,
		NOP:        t.NOP,
		NPWPD:      t.NPWPD,
		NamaWP:     t.NamaWP,
		TahunPajak: t.TahunPajak,
		Pokok:      t.Pokok,
		Denda:      denda,
		Total:      t.Pokok + denda,
		JatuhTempo: t.JatuhTempo.Format(time.DateOnly),
		Status:     t.Status,
	})
}
