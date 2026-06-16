package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	URL string
}

func LoadConfig() *Config {
	return &Config{
		URL: getEnv("DB_URL", "postgresql://postgres:dev@localhost:5432/vtuanjsorg"),
	}
}

// pgxPoolAdapter wraps *pgxpool.Pool to satisfy Pool: its Begin returns
// (DBTX, error) instead of (pgx.Tx, error), which Go's interface rules require
// to be an exact match.
type pgxPoolAdapter struct{ *pgxpool.Pool }

func (a *pgxPoolAdapter) Begin(ctx context.Context) (DBTX, error) {
	return a.Pool.Begin(ctx)
}

func Connect(ctx context.Context, cfg *Config) (Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return &pgxPoolAdapter{pool}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
