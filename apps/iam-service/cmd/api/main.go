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

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/config"
	middleware "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/middlewares"
	authtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/transport"
	authusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	featureflagrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository"
	featureflagdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	featureflagtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/transport"
	featureflaguc "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/usecase"
	healthtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/health/transport"
	orgconfigrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository"
	orgconfigdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	orgconfigtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/transport"
	orgconfiguc "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/usecase"
	orgrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	orgtransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/transport"
	orgusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/usecase"
	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	roletransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/transport"
	roleusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/usecase"
	tokenrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	usertransport "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/transport"
	userusecase "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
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
	orgQuerier := orgdb.New(pool)
	orgPostgres := orgrepo.NewPostgres(orgQuerier)
	featureFlagPostgres := featureflagrepo.NewPostgres(featureflagdb.New(pool))
	orgConfigPostgres := orgconfigrepo.NewPostgres(orgconfigdb.New(pool))

	// ── Usecases ─────────────────────────────────────────────────
	authCmd := authusecase.NewCommand(userPostgres, tokenPostgres, jwtCfg)
	userCmd := userusecase.NewCommand(userPostgres)
	userQry := userusecase.NewQuery(userPostgres)
	roleCmd := roleusecase.NewCommand(rolePostgres)
	roleQry := roleusecase.NewQuery(rolePostgres)
	orgCmd := orgusecase.NewCommand(orgPostgres)
	orgQry := orgusecase.NewQuery(orgQuerier)
	featureFlagCmd := featureflaguc.NewCommand(featureFlagPostgres)
	featureFlagQry := featureflaguc.NewQuery(featureFlagPostgres)
	orgConfigCmd := orgconfiguc.NewCommand(orgConfigPostgres)
	orgConfigQry := orgconfiguc.NewQuery(orgConfigPostgres)

	// ── Transport (ConnectRPC) ─────────────────────────────────────
	// Auth interceptor — public procedures are exempt from JWT validation
	authInterceptor := middleware.NewAuthWithPublicProcedures(
		cfg.JWT.Secret,
		// AuthService — all public
		iamv1connect.AuthServiceLoginProcedure,
		iamv1connect.AuthServiceLoginCodeProcedure,
		iamv1connect.AuthServiceLoginByCodeProcedure,
		iamv1connect.AuthServiceRefreshLoginProcedure,
		iamv1connect.AuthServiceGenerateTokenProcedure,
		iamv1connect.AuthServiceLogoutProcedure,
		// UserService public procedures
		iamv1connect.UserServiceRegisterUserProcedure,
		iamv1connect.UserServiceVerifyEmailProcedure,
		iamv1connect.UserServiceResendVerificationProcedure,
		iamv1connect.UserServiceForgotPasswordProcedure,
		iamv1connect.UserServiceResetPasswordProcedure,
		// HealthService
		iamv1connect.HealthServiceCheckProcedure,
	)

	// opts: JWT required
	opts := connect.WithInterceptors(authInterceptor)
	optsSlice := []connect.HandlerOption{opts}

	// internalOpts: JWT + is_internal required
	internalOpts := connect.WithInterceptors(authInterceptor, middleware.NewRequireInternal())
	internalOptsSlice := []connect.HandlerOption{internalOpts}

	mux := http.NewServeMux()

	// AuthService
	path, svc := iamv1connect.NewAuthServiceHandler(authtransport.NewHandler(authCmd), opts)
	mux.Handle(path, svc)

	// UserService
	path, svc = iamv1connect.NewUserServiceHandler(usertransport.NewHandler(userCmd, userQry), opts)
	mux.Handle(path, svc)

	// RoleService
	path, svc = iamv1connect.NewRoleServiceHandler(roletransport.NewHandler(roleCmd, roleQry), opts)
	mux.Handle(path, svc)

	// HealthService
	path, svc = iamv1connect.NewHealthServiceHandler(healthtransport.NewHandler(), opts)
	mux.Handle(path, svc)

	// OrganizationService — JWT + is_internal
	orgHandler := orgtransport.NewHandler(orgCmd, orgQry)
	mux.Handle("/iam.v1.OrganizationService/CreateOrganization", connect.NewUnaryHandler("/iam.v1.OrganizationService/CreateOrganization", orgHandler.CreateOrganization, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/UpdateOrganization", connect.NewUnaryHandler("/iam.v1.OrganizationService/UpdateOrganization", orgHandler.UpdateOrganization, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/DeleteOrganization", connect.NewUnaryHandler("/iam.v1.OrganizationService/DeleteOrganization", orgHandler.DeleteOrganization, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/GetOrganization", connect.NewUnaryHandler("/iam.v1.OrganizationService/GetOrganization", orgHandler.GetOrganization, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/ListOrganizations", connect.NewUnaryHandler("/iam.v1.OrganizationService/ListOrganizations", orgHandler.ListOrganizations, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/CreateOrgRole", connect.NewUnaryHandler("/iam.v1.OrganizationService/CreateOrgRole", orgHandler.CreateOrgRole, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/UpdateOrgRole", connect.NewUnaryHandler("/iam.v1.OrganizationService/UpdateOrgRole", orgHandler.UpdateOrgRole, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/DeleteOrgRole", connect.NewUnaryHandler("/iam.v1.OrganizationService/DeleteOrgRole", orgHandler.DeleteOrgRole, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/GetOrgRole", connect.NewUnaryHandler("/iam.v1.OrganizationService/GetOrgRole", orgHandler.GetOrgRole, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/ListOrgRoles", connect.NewUnaryHandler("/iam.v1.OrganizationService/ListOrgRoles", orgHandler.ListOrgRoles, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/CreateOrgMember", connect.NewUnaryHandler("/iam.v1.OrganizationService/CreateOrgMember", orgHandler.CreateOrgMember, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/UpdateOrgMember", connect.NewUnaryHandler("/iam.v1.OrganizationService/UpdateOrgMember", orgHandler.UpdateOrgMember, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/DeleteOrgMember", connect.NewUnaryHandler("/iam.v1.OrganizationService/DeleteOrgMember", orgHandler.DeleteOrgMember, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/GetOrgMember", connect.NewUnaryHandler("/iam.v1.OrganizationService/GetOrgMember", orgHandler.GetOrgMember, internalOpts))
	mux.Handle("/iam.v1.OrganizationService/ListOrgMembers", connect.NewUnaryHandler("/iam.v1.OrganizationService/ListOrgMembers", orgHandler.ListOrgMembers, internalOpts))

	// FeatureFlagService — write RPCs (JWT + is_internal); Get/List/IsEnabled (JWT only)
	path, svc = featureflagtransport.NewFeatureFlagServiceHandler(featureflagtransport.NewHandler(featureFlagCmd, featureFlagQry), internalOptsSlice, optsSlice)
	mux.Handle(path, svc)

	// OrgConfigService — Set/Delete (JWT + is_internal); Get/List (JWT only)
	path, svc = orgconfigtransport.NewOrgConfigServiceHandler(orgconfigtransport.NewHandler(orgConfigCmd, orgConfigQry), internalOptsSlice, optsSlice)
	mux.Handle(path, svc)

	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.SecureLogger,
		middleware.ErrorHandler,
		middleware.SecureHeaders,
		middleware.CORS("*"),
		middleware.RateLimiter(4, 80),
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
