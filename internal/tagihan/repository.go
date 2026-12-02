package tagihan

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository reads and writes bills in PostgreSQL.
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a Repository backed by db.
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// querier is the part of pgxpool.Pool and pgx.Tx that the repository needs.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// GetByKodeBayar loads one bill. It returns ErrTidakDitemukan when the bill
// does not exist.
func (r *Repository) GetByKodeBayar(ctx context.Context, kodeBayar string) (Tagihan, error) {
	return get(ctx, r.db, kodeBayar, "")
}

// GetByKodeBayarTx is GetByKodeBayar inside tx, so the read belongs to the
// transaction's snapshot.
func (r *Repository) GetByKodeBayarTx(ctx context.Context, tx pgx.Tx, kodeBayar string) (Tagihan, error) {
	return get(ctx, tx, kodeBayar, "")
}

// LockByKodeBayar loads one bill inside tx and locks its row (FOR UPDATE)
// until tx ends, so two payments of the same bill cannot run side by side.
// It returns ErrTidakDitemukan when the bill does not exist.
func (r *Repository) LockByKodeBayar(ctx context.Context, tx pgx.Tx, kodeBayar string) (Tagihan, error) {
	return get(ctx, tx, kodeBayar, " FOR UPDATE")
}

func get(ctx context.Context, q querier, kodeBayar, lock string) (Tagihan, error) {
	var t Tagihan
	err := q.QueryRow(ctx, `
		SELECT kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status
		FROM tagihan
		WHERE kode_bayar = $1`+lock, kodeBayar,
	).Scan(&t.KodeBayar, &t.NOP, &t.NPWPD, &t.NamaWP, &t.TahunPajak, &t.Pokok, &t.JatuhTempo, &t.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Tagihan{}, ErrTidakDitemukan
	}
	if err != nil {
		return Tagihan{}, fmt.Errorf("get tagihan %s: %w", kodeBayar, err)
	}
	return t, nil
}
