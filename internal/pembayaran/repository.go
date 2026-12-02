package pembayaran

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"ebayar/internal/insentif"
	"ebayar/internal/platform/clock"
	"ebayar/internal/tagihan"
)

// Repository writes payments to PostgreSQL.
type Repository struct {
	db       *pgxpool.Pool
	tagihan  *tagihan.Repository
	insentif *insentif.Repository
}

// NewRepository creates a Repository backed by db.
func NewRepository(db *pgxpool.Pool, tagihanRepo *tagihan.Repository, insentifRepo *insentif.Repository) *Repository {
	return &Repository{db: db, tagihan: tagihanRepo, insentif: insentifRepo}
}

// Transaction limits and retry policy of Bayar.
const (
	// maxPercobaan is how many times Bayar runs the whole transaction when
	// PostgreSQL aborts it with a deadlock or serialization failure.
	maxPercobaan = 3
)

// lockTimeout is how long a payment waits for a row lock before it gives up.
// It stays below the HTTP server write timeout (10s) so the payment fails
// cleanly instead of finishing after the caller has already been dropped. It
// is a variable only so tests can shorten it.
var lockTimeout = 8 * time.Second

// Bayar runs bayarSekali and retries it, from the start, when PostgreSQL rolls
// the transaction back because of a deadlock (40P01) or serialization failure
// (40001). The fixed lock order makes both unlikely; the retry is the safety
// net. Other errors are returned as they are.
func (r *Repository) Bayar(ctx context.Context, clk clock.Clock, req Permintaan) (Hasil, error) {
	return denganRetry(ctx, maxPercobaan, func() (Hasil, error) {
		return r.bayarSekali(ctx, clk, req)
	})
}

// denganRetry calls fn up to maxTry times while it fails with a retryable
// transaction error, waiting a little longer after each failure.
func denganRetry(ctx context.Context, maxTry int, fn func() (Hasil, error)) (Hasil, error) {
	var hasil Hasil
	var err error
	for percobaan := 1; percobaan <= maxTry; percobaan++ {
		hasil, err = fn()
		if err == nil || !bisaDiulang(err) || percobaan == maxTry {
			return hasil, err
		}
		select {
		case <-ctx.Done():
			return Hasil{}, fmt.Errorf("retry bayar dibatalkan: %w", errors.Join(ctx.Err(), err))
		case <-time.After(time.Duration(percobaan) * 20 * time.Millisecond):
		}
	}
	return hasil, err
}

// bisaDiulang reports whether err is a deadlock or serialization failure.
func bisaDiulang(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "40001")
}

// bayarSekali records one payment and returns its stored outcome. A replay of an
// already successful request (same Idempotency-Key and body) returns the
// stored outcome without writing anything.
//
// Penjelasan: seluruh proses berjalan dalam SATU transaksi supaya status
// LUNAS, baris pembayaran, dan kunci idempotency selalu berhasil atau gagal
// bersama. Urutan lock dibuat tetap agar tidak terjadi deadlock:
//
//  1. advisory lock per Idempotency-Key, sehingga dua retry gateway yang
//     datang bersamaan dengan key sama diproses satu per satu dan yang kedua
//     melihat hasil yang pertama (bukan membuat pembayaran ganda);
//  2. baris tagihan (FOR UPDATE), sehingga satu tagihan tidak bisa dibayar
//     dua kali walaupun key-nya berbeda;
//  3. baris program insentif (FOR UPDATE), sehingga pengecekan kuota dan
//     "satu WP satu kali" dan insert pembayaran tidak bisa disela pembayaran
//     lain yang memakai program yang sama. Tanpa lock ini dua request
//     bersamaan sama-sama melihat sisa kuota 1 lalu keduanya lolos.
//
// Hanya hasil sukses yang disimpan: kunci idempotency ditulis di transaksi
// yang sama, jadi request gagal otomatis ter-rollback dan boleh diulang.
// Kunci yang sama dengan sidik jari request berbeda (tagihan, insentif, atau
// jumlah berbeda) ditolak IDEMPOTENCY_KEY_DIPAKAI.
//
// Author : hifzon
// Email  : hifzon746@gmail.com
func (r *Repository) bayarSekali(ctx context.Context, clk clock.Clock, req Permintaan) (Hasil, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return Hasil{}, fmt.Errorf("begin bayar %s: %w", req.KodeBayar, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Bound every lock wait of this transaction (advisory, tagihan, program).
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`, fmt.Sprintf("%dms", lockTimeout.Milliseconds())); err != nil {
		return Hasil{}, fmt.Errorf("set lock_timeout: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, req.IdempotencyKey); err != nil {
		return Hasil{}, fmt.Errorf("lock idempotency key: %w", err)
	}
	hash := sidikJari(req)
	if hasil, ditemukan, err := cariIdempotency(ctx, tx, req.IdempotencyKey, hash); err != nil || ditemukan {
		return hasil, err
	}

	t, err := r.tagihan.LockByKodeBayar(ctx, tx, req.KodeBayar)
	if err != nil {
		return Hasil{}, err
	}
	if err := t.CekBisaDibayar(); err != nil {
		return Hasil{}, err
	}

	var program *insentif.Program
	var sudahDipakai bool
	var terpakai int
	if req.KodeInsentif != nil {
		p, err := r.insentif.LockByKode(ctx, tx, *req.KodeInsentif)
		if err != nil {
			return Hasil{}, err
		}
		program = &p
		sudahDipakai, terpakai, err = insentif.Pemakaian(ctx, tx, p.Kode, t.NPWPD)
		if err != nil {
			return Hasil{}, err
		}
	}

	sekarang := clk.Now()
	hitung, err := insentif.Hitung(t, program, clock.TanggalWIB(sekarang), sudahDipakai, terpakai)
	if err != nil {
		return Hasil{}, err
	}
	if req.JumlahBayar != hitung.TotalBayar {
		return Hasil{}, ErrJumlahTidakSesuai
	}

	bukti, err := simpanPembayaran(ctx, tx, t, req.KodeInsentif, hitung, sekarang)
	if err != nil {
		return Hasil{}, err
	}
	body, err := json.Marshal(bukti)
	if err != nil {
		return Hasil{}, fmt.Errorf("marshal bukti %s: %w", bukti.NTPD, err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO idempotency_key (key, kode_bayar, request_hash, status_code, response_body)
		VALUES ($1, $2, $3, $4, $5)`,
		req.IdempotencyKey, req.KodeBayar, hash, http.StatusCreated, string(body),
	); err != nil {
		return Hasil{}, fmt.Errorf("simpan idempotency key: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Hasil{}, fmt.Errorf("commit bayar %s: %w", req.KodeBayar, err)
	}
	return Hasil{Status: http.StatusCreated, Body: body}, nil
}

// sidikJari fingerprints the parts of a request that define its meaning, so a
// replay can be told apart from a different request that reuses the key.
// Fields are length-prefixed to rule out ambiguous concatenations.
func sidikJari(req Permintaan) string {
	insentifKode := "-"
	if req.KodeInsentif != nil {
		insentifKode = "+" + *req.KodeInsentif
	}
	h := sha256.New()
	for _, f := range []string{req.KodeBayar, insentifKode, strconv.FormatInt(req.JumlahBayar, 10)} {
		fmt.Fprintf(h, "%d:%s|", len(f), f)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// cariIdempotency looks up key. It returns the stored outcome when the same
// request was already processed, ErrIdempotencyKeyDipakai when the key
// belongs to a different request, and ditemukan=false when the key is new.
func cariIdempotency(ctx context.Context, tx pgx.Tx, key, hash string) (hasil Hasil, ditemukan bool, err error) {
	var storedHash, body string
	var status int
	err = tx.QueryRow(ctx, `
		SELECT request_hash, status_code, response_body
		FROM idempotency_key
		WHERE key = $1`, key,
	).Scan(&storedHash, &status, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hasil{}, false, nil
	}
	if err != nil {
		return Hasil{}, false, fmt.Errorf("get idempotency key: %w", err)
	}
	if storedHash != hash {
		return Hasil{}, true, ErrIdempotencyKeyDipakai
	}
	return Hasil{Status: status, Body: []byte(body)}, true, nil
}

// simpanPembayaran inserts the payment, marks the bill LUNAS and returns the
// receipt. It must run inside the transaction that holds the bill lock.
//
// The ntpd sequence part is padded with zeros to 7 digits but never cut: lpad
// would truncate from the 10.000.000th payment on and produce duplicate ntpd.
func simpanPembayaran(ctx context.Context, tx pgx.Tx, t tagihan.Tagihan, kodeInsentif *string, h insentif.Perhitungan, sekarang time.Time) (Bukti, error) {
	dibayarPada := sekarang.In(clock.WIB).Truncate(time.Second)
	var ntpd string
	err := tx.QueryRow(ctx, `
		INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada)
		VALUES (
			(SELECT 'NTPD' || $1 || repeat('0', greatest(0, 7 - length(n))) || n
			 FROM (SELECT nextval('ntpd_seq')::text AS n) AS seq),
			$2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ntpd`,
		dibayarPada.Format("060102"), t.KodeBayar, t.NPWPD, kodeInsentif,
		h.Pokok, h.Potongan, h.Denda, h.TotalBayar, dibayarPada,
	).Scan(&ntpd)
	if err != nil {
		return Bukti{}, petakanKonflik(err, fmt.Errorf("insert pembayaran %s: %w", t.KodeBayar, err))
	}
	if _, err := tx.Exec(ctx, `UPDATE tagihan SET status = $1 WHERE kode_bayar = $2`, tagihan.StatusLunas, t.KodeBayar); err != nil {
		return Bukti{}, fmt.Errorf("update status tagihan %s: %w", t.KodeBayar, err)
	}
	return Bukti{
		NTPD:         ntpd,
		KodeBayar:    t.KodeBayar,
		KodeInsentif: kodeInsentif,
		Pokok:        h.Pokok,
		Potongan:     h.Potongan,
		Denda:        h.Denda,
		TotalBayar:   h.TotalBayar,
		DibayarPada:  dibayarPada.Format(time.RFC3339),
	}, nil
}

// petakanKonflik turns a unique violation into the matching business error.
// The locks in Bayar make these unreachable in normal operation; the unique
// indexes are the last line of defence, so a violation still gets the right
// answer instead of a 500. Any other error is returned as fallback.
func petakanKonflik(err, fallback error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return fallback
	}
	switch pgErr.ConstraintName {
	case "pembayaran_kode_bayar_key":
		return tagihan.ErrSudahLunas
	case "pembayaran_npwpd_insentif_uidx":
		return insentif.ErrSudahDipakai
	default:
		return fallback
	}
}
