package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"go.opentelemetry.io/contrib/instrumentation/runtime"

	"github.com/vtuanjsorg/monorepo/apps/audit-log-service/internal/auditlog"
	"github.com/vtuanjsorg/monorepo/apps/audit-log-service/internal/config"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1/auditv1connect"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}

	log := logger.New(logger.Options{
		PrintLevel: cfg.Log.PrintLevel,
		FileLevel:  cfg.Log.FileLevel,
		Persist:    cfg.Log.Persistence,
		Dir:        cfg.Log.Dir,
		Color:      cfg.Log.Color,
	})
	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	shutdown, err := tracing.Init(ctx, tracing.Config{
		ServiceName:  "audit-log",
		OTLPEnabled:  cfg.OTLPEnabled,
		OTLPEndpoint: cfg.OTLPEndpoint,
		MetricsPort:  cfg.MetricsPort,
	})
	if err != nil {
		log.Fatal(ctx, "failed to init telemetry", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdown(ctx)
	}()

	if err := runtime.Start(); err != nil {
		log.Fatal(ctx, "runtime metrics", err)
	}

	pool, err := database.Connect(ctx, &database.Config{URL: cfg.Database.URL})
	if err != nil {
		log.Fatal(ctx, "database", err)
	}
	defer pool.Close()

	svc := auditlog.NewService(pool, log)

	// ── Kafka consumer (optional) ─────────────────────────────────
	// Kafka is optional: with no brokers configured the consumer is skipped and
	// only the RPC ingestion path stays active.
	if len(cfg.Kafka.Brokers) > 0 {
		kafkaClient := kafka.New(kafka.Config{Brokers: cfg.Kafka.Brokers})
		pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := kafkaClient.Ping(pingCtx); err != nil {
			cancel()
			log.Fatal(ctx, "kafka: connect", err)
		}
		cancel()
		defer kafkaClient.Close()

		consumer := auditlog.NewConsumer(svc, kafkaClient, cfg.Kafka.GroupID, log)
		go func() {
			if err := consumer.Run(ctx); err != nil && ctx.Err() == nil {
				log.Error(ctx, "audit consumer: exited", err)
			}
		}()
	}

	// ── Transport (ConnectRPC) ─────────────────────────────────────
	otelInterceptor, err := otelconnect.NewInterceptor()
	if err != nil {
		log.Fatal(ctx, "otelconnect", err)
	}

	opts := []connect.HandlerOption{
		connect.WithInterceptors(otelInterceptor),
		buildAuthInterceptor(cfg.SecretService),
	}

	mux := http.NewServeMux()

	// Liveness probe: a plain GET so k8s/Docker HTTP probes work without speaking
	// ConnectRPC. It bypasses the interceptor chain (no auth, no tracing noise).
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Readiness probe: reports 503 until the database is reachable.
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		var ok int
		if err := pool.QueryRow(r.Context(), "SELECT 1").Scan(&ok); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	path, handler := auditv1connect.NewAuditLogServiceHandler(auditlog.NewHandler(svc), opts...)
	mux.Handle(path, handler)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	srv.Protocols = new(http.Protocols)
	srv.Protocols.SetHTTP1(true)
	srv.Protocols.SetUnencryptedHTTP2(true)

	go func() {
		log.Info(ctx, "listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(ctx, "server", err)
		}
	}()

	<-ctx.Done()

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
	log.Info(ctx, "shutdown complete")
}
