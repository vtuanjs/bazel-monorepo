package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

// Config holds database connection configuration.
type Config struct {
	URL string
}

// LoadConfig loads database config from environment variables.
func LoadConfig() *Config {
	return &Config{
		URL: getEnv("DB_URL", "postgresql://postgres:dev@localhost:5432/vtuanjsorg"),
	}
}

// Connect opens and verifies a database connection.
func Connect(cfg *Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return db, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
