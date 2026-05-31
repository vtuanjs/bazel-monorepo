package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vtuanjsorg/monorepo/apps/api-gateway/internal/config"
	"github.com/vtuanjsorg/monorepo/apps/api-gateway/internal/handlers"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err: ", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	shutdown, err := tracing.Init(ctx, tracing.Config{
		ServiceName:  "api-gateway",
		OTLPEndpoint: cfg.OTLPEndpoint,
		MetricsPort:  cfg.MetricsPort,
	})
	if err != nil {
		slog.Error("failed to init telemetry", "err", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	srv := handlers.NewServer(cfg)
	if err := srv.Run(ctx); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}
