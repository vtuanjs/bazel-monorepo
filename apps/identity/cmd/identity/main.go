package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vtuanjsorg/apps/identity/internal/config"
	"github.com/vtuanjsorg/apps/identity/internal/handlers"
	"github.com/vtuanjsorg/apps/identity/internal/migrations"
	database "github.com/vtuanjsorg/libs/go/pkg-database"
	telemetry "github.com/vtuanjsorg/libs/go/pkg-telemetry"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	shutdown, err := telemetry.Init(ctx, telemetry.Config{
		ServiceName:  "identity",
		OTLPEndpoint: cfg.OTLPEndpoint,
		MetricsPort:  cfg.MetricsPort,
	})
	if err != nil {
		slog.Error("failed to init telemetry", "err", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		db, err := database.Connect(&database.Config{URL: cfg.DatabaseURL})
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

	if cfg.AutoMigrate {
		db, err := database.Connect(&database.Config{URL: cfg.DatabaseURL})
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
