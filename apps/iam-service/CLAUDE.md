# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build & test
bazel build //apps/iam-service/...
bazel test //apps/iam-service/...

# Run a single test package
bazel test //apps/iam-service/internal/config:config_test

# Local dev (from repo root)
just deps                          # start Postgres, Redis, NATS
just dev iam-service               # hot reload
just migrate iam-service           # run migrations (sql/migration/)
just seed iam-service              # seed roles + admin (sql/seed/)

# Regenerate sqlc after editing queries under internal/modules/*/repository/queries/
bazel run //:gazelle -- update apps/iam-service   # after any import changes
```

## Architecture

IAM is a Go ConnectRPC service (HTTP/2 cleartext via h2c) on port **8083**. It owns authentication, users, roles, and organizations.

### Layer stack (per module)

```
transport/handler.go      ← ConnectRPC handler, maps proto ↔ usecase DTOs
usecase/abtraction.go     ← Command/Query port interfaces + struct constructors
usecase/*.go              ← one file per operation (login.go, create_user.go, …)
domain/                   ← pure types, factory funcs, errors, repo interfaces
repository/postgres.go    ← implements domain.Repository using the db/ Querier
repository/db/            ← sqlc-generated (do not edit by hand)
repository/queries/*.sql  ← sqlc source queries (edit these, then regenerate)
```

### Modules

| Module | Status | Notes |
|---|---|---|
| `auth` | active | Login / Refresh / Logout; issues JWT access + refresh token pair |
| `user` | active | CRUD + role assignment |
| `role` | active | CRUD; roles carry a `[]Permission` slice |
| `token` | active | Stores/revokes JWTs; accessed only by `auth` usecase |
| `organization` | scaffolded | Domain + repo exist; not wired into the HTTP mux yet |

### Wiring (main.go)

`main.go` wires everything manually (no DI framework):
1. Load config → init tracing → open pgxpool
2. `sharedjwt.NewConfig` from `libs/go/jwt`
3. Instantiate repos (`NewPostgres`) → usecases (`NewCommand`/`NewQuery`) → transport handlers
4. Register ConnectRPC handlers on an `http.ServeMux`
5. Wrap with `middleware.Chain`: RequestID → SecureLogger → ErrorHandler → SecureHeaders → CORS → RateLimiter
6. ConnectRPC interceptor `NewAuthWithPublicProcedures` validates Bearer JWTs on all procedures except `Login` and `Refresh`

### JWT auth

- HMAC-signed tokens; access tokens carry `sub` (userID), `jti`, `roles[]`, `kind:"ACCESS"`
- `middleware.NewAuthWithPublicProcedures` is a ConnectRPC UnaryInterceptorFunc applied at handler registration
- `middleware.NewRequireRole(roles...)` is a separate per-handler interceptor for RBAC gates
- After validation, claims land in context via `cserver.SetAuthClaims`; retrieve with `cserver.RolesFromCtx`

### sqlc

Queries live in `internal/modules/<module>/repository/queries/<module>.sql`. After editing:
```bash
cd apps/iam-service && sqlc generate
```
The generated files in `repository/db/` (`models.go`, `querier.go`, `*.sql.go`) must not be edited manually.

### Environment variables

| Variable | Default | Notes |
|---|---|---|
| `SERVER_PORT` | `8083` | |
| `DATABASE_URL` | — | pgx connection string |
| `JWT_SECRET` | — | HMAC signing key |
| `JWT_ACCESS_TTL` | `15m` | |
| `JWT_REFRESH_TTL` | `7d` | |
| `OTLP_ENDPOINT` | — | OpenTelemetry collector |
| `METRICS_PORT` | `:9093` | Prometheus scrape port |

### Patterns to follow

- **Usecase split**: write operations go into a `Command` struct; reads into a `Query` struct. Both are defined in `abtraction.go` and constructed there.
- **Repository**: `domain/<module>.go` defines the `Repository` interface; `repository/postgres.go` implements it. The `db/` layer is sqlc-generated and only the `Querier` interface should be referenced from `postgres.go`.
- **Errors**: use `errs.NewXxxError(code, message, cause)` from `libs/go/errs`; domain errors live in `domain/errors.go`.
- **Token pair issuance**: always goes through the private `issueTokenPair` helper in `auth/usecase/issue_token_pair.go`; never generate JWTs elsewhere.

