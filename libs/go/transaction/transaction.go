// Package transaction provides context-scoped database transaction helpers.
package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

type txKey struct{}

const (
	maxAttempts = 3
	baseDelay   = 10 * time.Millisecond
)

// SetTx stores tx in ctx and returns the updated context.
func SetTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFromCtx returns the *sql.Tx stored in ctx, or nil if none is present.
func TxFromCtx(ctx context.Context) *sql.Tx {
	tx, _ := ctx.Value(txKey{}).(*sql.Tx)
	return tx
}

// WithTx runs fn inside a transaction. If ctx already carries a transaction,
// fn is called directly with that ctx (no new tx, no retry). Otherwise a new
// transaction is started on db, committed on success, and rolled back on error.
// Serialization failures (40001) and deadlocks (40P01) are retried up to 3 times
// with exponential backoff starting at 10ms.
func WithTx(ctx context.Context, db *sql.DB, fn func(txCtx context.Context) error) error {
	if TxFromCtx(ctx) != nil {
		return fn(ctx)
	}

	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(baseDelay * (1 << (attempt - 1)))
		}
		if err = runInTx(ctx, db, fn); err == nil || !isRetryable(err) {
			return err
		}
	}
	return fmt.Errorf("transaction failed after %d attempts: %w", maxAttempts, err)
}

func runInTx(ctx context.Context, db *sql.DB, fn func(context.Context) error) (retErr error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	if err := fn(SetTx(ctx, tx)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func isRetryable(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "40001", // serialization_failure
			"40P01": // deadlock_detected
			return true
		}
	}
	return false
}
