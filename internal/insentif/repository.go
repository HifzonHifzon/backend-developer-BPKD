package insentif

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository reads incentive programs from PostgreSQL.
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

// GetByKode loads one program. It returns ErrTidakDitemukan when the program
// does not exist.
func (r *Repository) GetByKode(ctx context.Context, kode string) (Program, error) {
	return getProgram(ctx, r.db, kode, "")
}

// GetByKodeTx is GetByKode inside tx, so the read belongs to the transaction's
// snapshot.
func (r *Repository) GetByKodeTx(ctx context.Context, tx pgx.Tx, kode string) (Program, error) {
	return getProgram(ctx, tx, kode, "")
}

// LockByKode loads one program inside tx and locks its row (FOR UPDATE) until
// tx ends. Every payment that uses the program takes this lock first, which
// serializes the quota and one-use-per-WP checks. It returns
// ErrTidakDitemukan when the program does not exist.
func (r *Repository) LockByKode(ctx context.Context, tx pgx.Tx, kode string) (Program, error) {
	return getProgram(ctx, tx, kode, " FOR UPDATE")
}

func getProgram(ctx context.Context, q querier, kode, lock string) (Program, error) {
	var p Program
	err := q.QueryRow(ctx, `
		SELECT kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai
		FROM program_insentif
		WHERE kode = $1`+lock, kode,
	).Scan(&p.Kode, &p.Nama, &p.Jenis, &p.Nilai, &p.MaksPotongan, &p.MinPokok, &p.Kuota, &p.BerlakuMulai, &p.BerlakuSampai)
	if errors.Is(err, pgx.ErrNoRows) {
		return Program{}, ErrTidakDitemukan
	}
	if err != nil {
		return Program{}, fmt.Errorf("get program insentif %s: %w", kode, err)
	}
	return p, nil
}

// Pemakaian reports how the program has been used so far: whether npwpd
// already paid with it, and how many successful payments used it in total.
// Pass a pgx.Tx that holds LockByKode when the answer must stay valid until
// the payment is written.
func Pemakaian(ctx context.Context, q querier, kode, npwpd string) (sudahDipakaiWP bool, terpakai int, err error) {
	err = q.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM pembayaran WHERE kode_insentif = $1 AND npwpd = $2),
			(SELECT count(*) FROM pembayaran WHERE kode_insentif = $1)`,
		kode, npwpd,
	).Scan(&sudahDipakaiWP, &terpakai)
	if err != nil {
		return false, 0, fmt.Errorf("get pemakaian insentif %s: %w", kode, err)
	}
	return sudahDipakaiWP, terpakai, nil
}
