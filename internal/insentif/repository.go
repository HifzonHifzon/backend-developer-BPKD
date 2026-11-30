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

// GetByKode loads one program. It returns ErrTidakDitemukan when the program
// does not exist.
func (r *Repository) GetByKode(ctx context.Context, kode string) (Program, error) {
	var p Program
	err := r.db.QueryRow(ctx, `
		SELECT kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai
		FROM program_insentif
		WHERE kode = $1`, kode,
	).Scan(&p.Kode, &p.Nama, &p.Jenis, &p.Nilai, &p.MaksPotongan, &p.MinPokok, &p.Kuota, &p.BerlakuMulai, &p.BerlakuSampai)
	if errors.Is(err, pgx.ErrNoRows) {
		return Program{}, ErrTidakDitemukan
	}
	if err != nil {
		return Program{}, fmt.Errorf("get program insentif %s: %w", kode, err)
	}
	return p, nil
}
