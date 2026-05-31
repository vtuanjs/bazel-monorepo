package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
	authtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/transport"
	authusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/config"
	middleware "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/middlewares"
	orgrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	roletransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/transport"
	roleusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/usecase"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
	tokenrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	usertransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/transport"
	userusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	shutdown, err := tracing.Init(ctx, tracing.Config{
		ServiceName:  "iam",
		OTLPEndpoint: cfg.OTLPEndpoint,
		MetricsPort:  cfg.MetricsPort,
	})
	if err != nil {
		slog.Error("failed to init telemetry", "err", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database ping: %v", err)
	}

	// ── Infrastructure ────────────────────────────────────────────
	jwtCfg, err := sharedjwt.NewConfig(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	// ── Repositories ──────────────────────────────────────────────
	userPostgres := userrepo.NewPostgres(userdb.New(pool))
	rolePostgres := rolerepo.NewPostgres(roledb.New(pool))
	tokenPostgres := tokenrepo.NewPostgres(tokendb.New(pool))
	_ = orgrepo.NewPostgres(orgdb.New(pool))

	// ── usecaselication ─────────────────────────────────────────────────
	authCmd := authusecase.NewCommand(userPostgres, tokenPostgres, jwtCfg)
	userCmd := userusecase.NewCommand(userPostgres, rolePostgres)
	userQry := userusecase.NewQuery(userPostgres)
	roleCmd := roleusecase.NewCommand(rolePostgres)
	roleQry := roleusecase.NewQuery(rolePostgres)

	// ── Transport (ConnectRPC) ─────────────────────────────────────
	authInterceptor := middleware.NewAuthWithPublicProcedures(
		cfg.JWT.Secret,
		iamv1connect.AuthServiceLoginProcedure,
		iamv1connect.AuthServiceRefreshProcedure,
	)

	opts := connect.WithInterceptors(authInterceptor)

	mux := http.NewServeMux()

	path, svc := iamv1connect.NewAuthServiceHandler(authtransport.NewHandler(authCmd), opts)
	mux.Handle(path, svc)

	path, svc = iamv1connect.NewUserServiceHandler(usertransport.NewHandler(userCmd, userQry), opts)
	mux.Handle(path, svc)

	path, svc = iamv1connect.NewRoleServiceHandler(roletransport.NewHandler(roleCmd, roleQry), opts)
	mux.Handle(path, svc)

	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.SecureLogger,
		middleware.ErrorHandler,
		middleware.SecureHeaders,
		middleware.CORS("*"),
		middleware.RateLimiter(100, 200),
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      h2c.NewHandler(handler, &http2.Server{}),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
	log.Println("shutdown complete")
}
