package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vtuanjsorg/apps/api-gateway/internal/config"
	"github.com/vtuanjsorg/apps/api-gateway/internal/handlers"
	"github.com/vtuanjsorg/apps/api-gateway/internal/migrations"
	database "github.com/vtuanjsorg/libs/go/pkg-database"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg := config.Load()

	// Handle "migrate" subcommand
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		dbCfg := database.LoadConfig()
		db, err := database.Connect(dbCfg)
		if err != nil {
			slog.Error("failed to connect to database", "err", err)
			os.Exit(1)
		}
		defer db.Close()

		if err := database.Migrate(db, migrations.FS, "sql"); err != nil {
			slog.Error("migration failed", "err", err)
			os.Exit(1)
		}
		slog.Info("migrations applied successfully")
		return
	}

	// Auto-migrate on startup when enabled
	if cfg.AutoMigrate == "true" {
		dbCfg := database.LoadConfig()
		db, err := database.Connect(dbCfg)
		if err != nil {
			slog.Warn("auto-migrate: failed to connect, skipping", "err", err)
		} else {
			defer db.Close()
			if err := database.Migrate(db, migrations.FS, "sql"); err != nil {
				slog.Warn("auto-migrate: migration failed, continuing", "err", err)
			}
		}
	}

	srv := handlers.NewServer(cfg)
	if err := srv.Run(ctx); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}
