//go:generate mockgen -source=types.go -destination=./mock/types.go -package=mock
package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is the minimal transaction interface: the DB query methods plus Commit
// and Rollback. pgx.Tx satisfies it. Keeping it as a first-class interface
// (rather than a type alias for pgx.Tx) lets mockgen generate MockDbtx for
// unit tests that need to assert Commit/Rollback behaviour.
type DBTX interface {
	DB
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type DB interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(context.Context, *pgx.Batch) pgx.BatchResults
}

// Pool is the connection pool: the DB query methods plus the pool-only Begin and
// Close. *pgxpool.Pool satisfies it. Code that owns transaction boundaries
// (calls transaction.WithTx) holds a Pool rather than the narrower DB interface,
// and holding the interface — not the concrete *pgxpool.Pool — lets the pool be
// substituted in tests with a fake that records Begin/Commit/Rollback to
// exercise transaction.WithTx's "no tx in ctx → start one" branch.
type Pool interface {
	DB
	Begin(ctx context.Context) (DBTX, error)
	Close()
}

// ErrNoRows is pgx's sentinel returned when a query finds no rows.
// Re-exported here so app code does not need to import pgx directly.
var ErrNoRows = pgx.ErrNoRows
