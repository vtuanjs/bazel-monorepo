package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is the full transaction interface (pgx.Tx) with the sqlc exec methods
// made explicit for visibility. Only actual transactions implement this —
// *DBPool does not. Used to type-assert values stored in context by SetTx.
type DBTX interface {
	pgx.Tx
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DBPool is a type alias for pgxpool.Pool.
// Use *DBPool instead of *pgxpool.Pool in app code to avoid direct pgxpool imports.
type DBPool = pgxpool.Pool

type DB interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ErrNoRows is pgx's sentinel returned when a query finds no rows.
// Re-exported here so app code does not need to import pgx directly.
var ErrNoRows = pgx.ErrNoRows
