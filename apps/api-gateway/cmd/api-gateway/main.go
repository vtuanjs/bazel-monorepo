package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/vtuanjsorg/apps/api-gateway/internal/config"
	"github.com/vtuanjsorg/apps/api-gateway/internal/handlers"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg := config.Load()
	srv := handlers.NewServer(cfg)
	if err := srv.Run(ctx); err != nil {
		slog.Error("server failed", "err", err)
	}
}
