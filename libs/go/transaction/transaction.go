// Package transaction provides context-scoped database transaction helpers.
package transaction

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

type txKey struct{}

// SetTx stores tx in ctx and returns the updated context.
func SetTx(ctx context.Context, tx database.DBTX) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFromCtx returns the database.DBTX stored in ctx, or nil if none is present.
func TxFromCtx(ctx context.Context) database.DBTX {
	tx, _ := ctx.Value(txKey{}).(database.DBTX)
	return tx
}

// WithTx runs fn inside a transaction. If ctx already carries a transaction,
// fn is called directly with that ctx (no new tx, no retry). Otherwise a new
// transaction is started on dbtx, committed on success, and rolled back on error.
//
// Only errs.CodeConcurrentUpdateError is retried — a version-guarded UPDATE
// that matched no row, plus Postgres serialization failures (40001) and
// deadlocks (40P01), which are converted to it. Up to 3 attempts, exponential
// backoff from 10ms (via database.WithRetry). Every other error — including business-rule
// errs.CodeConflictError and errs.CodeRetryableError — is returned immediately.
func WithTx(ctx context.Context, dbtx database.Pool, fn func(txCtx context.Context) error) error {
	if TxFromCtx(ctx) != nil {
		return fn(ctx)
	}
	return database.WithRetry(ctx, func() error {
		return asConcurrentUpdate(runInTx(ctx, dbtx, fn))
	})
}

func runInTx(ctx context.Context, dbtx database.Pool, fn func(context.Context) error) (retErr error) {
	tx, err := dbtx.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	if err := fn(SetTx(ctx, tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// asConcurrentUpdate converts Postgres serialization failures and deadlocks
// into errs.CodeConcurrentUpdateError so "retry iff errs.IsConcurrentUpdateError"
// is the only rule.
func asConcurrentUpdate(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "40001": // serialization_failure
			return errs.NewConcurrentUpdateError("TX_SERIALIZATION_FAILURE", "transaction serialization failure, please retry", err)
		case "40P01": // deadlock_detected
			return errs.NewConcurrentUpdateError("TX_DEADLOCK_DETECTED", "transaction deadlock detected, please retry", err)
		}
	}
	return err
}
