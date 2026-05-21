package database

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

// Migrate runs all pending database migrations using goose.
// fs is the embedded filesystem containing SQL migration files.
// dir is the directory within fs containing the .sql files.
func Migrate(db *sql.DB, fs embed.FS, dir string) error {
	goose.SetBaseFS(fs)
	defer goose.SetBaseFS(nil)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

// Seed runs seed SQL files using a separate goose tracking table (goose_seed_revisions)
// so seed history is tracked independently from schema migrations.
func Seed(db *sql.DB, fs embed.FS, dir string) error {
	goose.SetBaseFS(fs)
	defer goose.SetBaseFS(nil)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	goose.SetTableName("goose_seed_revisions")
	defer goose.SetTableName("goose_db_version")

	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("run seeds: %w", err)
	}

	return nil
}
