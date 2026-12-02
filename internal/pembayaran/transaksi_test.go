package pembayaran

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"ebayar/internal/insentif"
	"ebayar/internal/platform/clock"
	"ebayar/internal/tagihan"
	"ebayar/internal/testutil"
)

func TestDenganRetry(t *testing.T) {
	deadlock := &pgconn.PgError{Code: "40P01"}
	serialization := &pgconn.PgError{Code: "40001"}
	other := errors.New("boom")

	cases := []struct {
		name      string
		errs      []error // error returned by each call; nil = success
		wantCalls int
		wantErr   error
	}{
		{"success at once", []error{nil}, 1, nil},
		{"deadlock then success", []error{fmt.Errorf("wrap: %w", deadlock), nil}, 2, nil},
		{"serialization twice then success", []error{serialization, serialization, nil}, 3, nil},
		{"gives up after max attempts", []error{deadlock, deadlock, deadlock, nil}, maxPercobaan, deadlock},
		{"other errors are not retried", []error{other, nil}, 1, other},
		{"business errors are not retried", []error{tagihan.ErrSudahLunas, nil}, 1, tagihan.ErrSudahLunas},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			_, err := denganRetry(context.Background(), maxPercobaan, func() (Hasil, error) {
				e := tc.errs[calls]
				calls++
				return Hasil{}, e
			})
			if calls != tc.wantCalls || !errors.Is(err, tc.wantErr) {
				t.Fatalf("calls = %d, err = %v; want %d calls, err %v", calls, err, tc.wantCalls, tc.wantErr)
			}
		})
	}
}

func TestDenganRetryStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	_, err := denganRetry(ctx, maxPercobaan, func() (Hasil, error) {
		calls++
		cancel()
		return Hasil{}, &pgconn.PgError{Code: "40P01"}
	})
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("calls = %d, err = %v; want 1 call and context.Canceled", calls, err)
	}
}

func TestBayarGivesUpCleanlyWhenARowLockIsHeld(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.Exec(t, db, `
		INSERT INTO tagihan (kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo)
		VALUES ('3171000000000001', '317101000100100010', 'P0000001', 'Budi', 2025, 1000000, '2025-08-31')`)
	tagihanRepo := tagihan.NewRepository(db)
	repo := NewRepository(db, tagihanRepo, insentif.NewRepository(db))
	clk := clock.Fixed{T: time.Date(2025, 8, 20, 3, 0, 0, 0, time.UTC)}
	req := Permintaan{KodeBayar: "3171000000000001", JumlahBayar: 1_000_000, IdempotencyKey: "key-lock"}

	// Another transaction holds the bill row lock, as a concurrent payment would.
	holder, err := db.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin holder: %v", err)
	}
	if _, err := tagihanRepo.LockByKodeBayar(context.Background(), holder, req.KodeBayar); err != nil {
		t.Fatalf("hold lock: %v", err)
	}

	old := lockTimeout
	lockTimeout = 300 * time.Millisecond
	t.Cleanup(func() { lockTimeout = old })

	start := time.Now()
	_, err = repo.Bayar(context.Background(), clk, req)
	waited := time.Since(start)

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Fatalf("err = %v, want lock_not_available (55P03)", err)
	}
	if waited < 250*time.Millisecond || waited > 3*time.Second {
		t.Fatalf("waited %v, want about the 300ms lock timeout", waited)
	}

	// The failed attempt left nothing behind and did not store the key.
	var pembayaran, kunci int
	if err := db.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM pembayaran), (SELECT count(*) FROM idempotency_key)`).Scan(&pembayaran, &kunci); err != nil {
		t.Fatalf("count: %v", err)
	}
	if pembayaran != 0 || kunci != 0 {
		t.Fatalf("pembayaran = %d, idempotency_key = %d, want 0 and 0", pembayaran, kunci)
	}

	// Once the lock is released, the same request goes through.
	if err := holder.Rollback(context.Background()); err != nil {
		t.Fatalf("release lock: %v", err)
	}
	lockTimeout = old
	if _, err := repo.Bayar(context.Background(), clk, req); err != nil {
		t.Fatalf("retry after release: %v", err)
	}
}
