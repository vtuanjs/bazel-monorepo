package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	orgconfigdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"go.opentelemetry.io/contrib/instrumentation/runtime"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/config"
	middleware "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/middlewares"
	authtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/transport"
	authusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	eventstore "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store"
	featureflagrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository"
	featureflagtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/transport"
	featureflaguc "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/usecase"
	orgconfigrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository"
	orgconfigtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/transport"
	orgconfiguc "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/usecase"
	orgrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository"
	orgtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/transport"
	orgusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/usecase"
	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository"
	roletransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/transport"
	roleusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/usecase"
	rulerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository"
	ruletransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/transport"
	ruleuc "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/usecase"
	tokenrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	usertransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/transport"
	userusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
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
		ServiceName:  "iam",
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

	// Export Go runtime metrics (GC, heap, goroutines) via the global meter
	// provider so they surface on the /metrics endpoint alongside RPC metrics.
	if err := runtime.Start(); err != nil {
		log.Fatal(ctx, "runtime metrics", err)
	}

	pool, err := database.Connect(ctx, &database.Config{URL: cfg.Database.URL})
	if err != nil {
		log.Fatal(ctx, "database", err)
	}
	defer pool.Close()

	// ── Infrastructure ────────────────────────────────────────────
	jwtCfg, err := sharedjwt.NewConfig(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	if err != nil {
		log.Fatal(ctx, "jwt", err)
	}

	// Kafka is optional: when no brokers are configured the publisher stays nil
	// and Kafka-dependent paths are silently skipped.
	var kafkaPublisher kafka.Publisher
	if len(cfg.Kafka.Brokers) > 0 {
		kafkaClient := kafka.New(kafka.Config{Brokers: cfg.Kafka.Brokers})
		// Fail fast: Publish is async/lazy and never reports a bad broker, so
		// verify connectivity up front and panic if Kafka is unreachable.
		pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := kafkaClient.Ping(pingCtx); err != nil {
			cancel()
			log.Fatal(ctx, "kafka: connect", err)
		}
		cancel()
		defer kafkaClient.Close()
		kafkaPublisher = kafkaClient
	}

	// ── Repositories ──────────────────────────────────────────────
	userPostgres := userrepo.NewPostgres(pool)
	rolePostgres := rolerepo.NewPostgres(pool)
	tokenPostgres := tokenrepo.NewPostgres(pool)
	orgPostgres := orgrepo.NewPostgres(pool)
	featureFlagPostgres := featureflagrepo.NewPostgres(pool)
	orgConfigPostgres := orgconfigrepo.NewPostgres(pool)
	rulePostgres := rulerepo.NewPostgres(pool)

	// ── Usecases ─────────────────────────────────────────────────
	outboxEvents := eventstore.NewOutboxEvents()

	authCmd := authusecase.NewCommand(pool, userPostgres, tokenPostgres, jwtCfg, orgdb.New())
	userCmd := userusecase.NewCommand(pool, userPostgres, outboxEvents)
	userQry := userusecase.NewQuery(pool, userdb.New())
	roleCmd := roleusecase.NewCommand(rolePostgres)
	roleQry := roleusecase.NewQuery(pool, roledb.New())
	orgCmd := orgusecase.NewCommand(pool, orgPostgres)
	orgQry := orgusecase.NewQuery(pool, orgdb.New())
	featureFlagCmd := featureflaguc.NewCommand(pool, featureFlagPostgres)
	featureFlagQry := featureflaguc.NewQuery(pool, ffdb.New())
	orgConfigCmd := orgconfiguc.NewCommand(pool, orgconfigdb.New(), orgConfigPostgres)
	orgConfigQry := orgconfiguc.NewQuery(pool, orgconfigdb.New())
	ruleCmd := ruleuc.NewCommand(rulePostgres)
	ruleQry := ruleuc.NewQuery(pool, ruledb.New())

	// ── Transport (ConnectRPC) ─────────────────────────────────────
	// otelConnect runs outermost so every RPC gets a span + metrics covering
	// the whole interceptor chain. It uses the global tracer/meter providers
	// set by tracing.Init above.
	otelInterceptor, err := otelconnect.NewInterceptor()
	if err != nil {
		log.Fatal(ctx, "otelconnect", err)
	}
	// Order is outermost→innermost. NewAuditLogger must run *inner* to the auth
	// interceptor: auth enriches the context (user/org claims via SetAuthClaims)
	// and passes it downward to next, so only interceptors below it observe those
	// claims. The audit interceptor reads cserver.UserIDFromCtx to decide whether
	// to log, so it has to sit after auth or it sees an empty user ID and skips
	// every call.
	opts := []connect.HandlerOption{
		connect.WithInterceptors(otelInterceptor),
		connect.WithInterceptors(middleware.NewRateLimiter(4, 80)),
		buildAuthInterceptor(cfg.JWT.Secret, cfg.SecretWeb, cfg.SecretService),
		connect.WithInterceptors(middleware.NewAuditLogger(kafkaPublisher, "iam", log)),
	}

	mux := http.NewServeMux()

	// Liveness probe: a plain GET so k8s/Docker HTTP probes work without speaking
	// ConnectRPC. It bypasses the auth interceptor chain (those apply per RPC handler).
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

	// AuthService
	path, svc := iamv1connect.NewAuthServiceHandler(authtransport.NewHandler(authCmd, cfg.Server.RefreshCookieSameSite), opts...)
	mux.Handle(path, svc)

	// UserService
	path, svc = iamv1connect.NewUserServiceHandler(usertransport.NewHandler(userCmd, userQry), opts...)
	mux.Handle(path, svc)

	// RoleService
	path, svc = iamv1connect.NewRoleServiceHandler(roletransport.NewHandler(roleCmd, roleQry), opts...)
	mux.Handle(path, svc)

	// OrganizationService
	orgHandler := orgtransport.NewHandler(orgCmd, orgQry)
	path, svc = iamv1connect.NewOrganizationServiceHandler(orgHandler, opts...)
	mux.Handle(path, svc)

	// FeatureFlagService
	path, svc = iamv1connect.NewFeatureFlagServiceHandler(featureflagtransport.NewHandler(featureFlagCmd, featureFlagQry), opts...)
	mux.Handle(path, svc)

	// OrgConfigService
	path, svc = iamv1connect.NewOrgConfigServiceHandler(orgconfigtransport.NewHandler(orgConfigCmd, orgConfigQry), opts...)
	mux.Handle(path, svc)

	// RuleService
	path, svc = iamv1connect.NewRuleServiceHandler(ruletransport.NewHandler(ruleCmd, ruleQry), opts...)
	mux.Handle(path, svc)

	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Locale,
		middleware.NewErrorHandler(log),
		middleware.SecureHeaders,
		middleware.CORS(cfg.Server.AllowedOrigins...),
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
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
