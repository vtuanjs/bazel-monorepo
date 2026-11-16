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

IAM is a Go ConnectRPC service (HTTP/2 cleartext via h2c) on port **4000**. It owns authentication, users, roles, and organizations.

### Layer stack (per module)

```
transport/api.go          ← ConnectRPC handler, maps proto ↔ domain DTOs
usecase/abtraction.go     ← Command/Query struct constructors (no interfaces)
usecase/*.go              ← one file per business flow (registration.go, password.go, query.go, …)
domain/usecase.go         ← <Module>CommandPort + <Module>QueryPort interfaces
domain/repository.go      ← <Module>Repository interface
domain/dto.go             ← input/output types used across layers
domain/<module>.go        ← aggregate types + factory funcs
domain/mock/              ← generated mocks for repository.go and usecase.go
repository/postgres.go    ← implements domain.<Module>Repository via db/ Querier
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
| `event_store` | active | Simple module — no domain/usecase/transport. Implements `libs/go/outboxevent` + `libs/go/errorevent` over `outbox_events` + `processed_events` |

#### `event_store` (simple module)

A flat, sqlc-backed module with **no** domain/usecase/transport layers. It just implements two shared-lib interfaces, taking the caller's `database.DBTX` per call (so events commit in the caller's transaction):

```
event_store/
  outbox_event.go      ← NewOutboxEvents() implements libs/go/outboxevent.OutboxEvents (Insert)
  processed_event.go   ← NewProcessingEvent() implements libs/go/errorevent.ProcessingEvent (Save)
  queries/event_store.sql
  db/                  ← sqlc-generated
```

- `outbox_events`: transactional outbox; Debezium ships rows to Kafka. The `header_*` columns mirror `libs/go/kafka.ContextToHeaders` one-to-one and are **separate columns, not jsonb** (Debezium's HeaderFrom SMT can't read jsonb keys). The Insert impl populates them via `kafka.ContextToHeaders(ctx)` keyed by the exported `kafka.Header*` constants; Debezium maps each column to its `x-*` header so a consumer rebuilds the context with `kafka.HeadersToContext`. Keep the column set and `kafka.ContextToHeaders` in sync.
- `processed_events`: idempotency + error tracking for consumed events (upsert keyed by event id).
- Add new tables/columns to both `sql/migration/` (goose) **and** `sql/schema.sql` (sqlc's schema source), then `just sqlc iam-service`.

**Outbox in use (write-path example).** `user/usecase/registration.go: RegisterUser` calls `outbox.Insert(txCtx, transaction.TxFromCtx(txCtx), …)` **inside** the `WithTx` closure, so the `UserRegisteredEvent` row commits atomically with the user insert (no dual-write, no lost event). `AggregateType` = `domain.TopicUserRegistered` (= the Kafka topic; Debezium's EventRouter routes by it); `AggregateID` = user id (partition key). New write paths that must emit events atomically should follow this pattern instead of best-effort `Publisher.Publish`.

**Relay (Debezium CDC).** Migration `011_debezium_outbox.sql` adds `debezium_heartbeat` (keeps the replication slot alive) **and** creates the `iam_outbox_pub` publication manually. The connector config is `local/debezium/iam-outbox-connector.json`; Postgres runs with `wal_level=logical` (see `local/docker-compose.yml`) and Debezium runs as the `connect` service (opt-in `outbox` compose profile). Bring it up and register it: `just outbox-up && just register-outbox-connector` (status: `just outbox-connector-status`). The publication is pre-created in the migration with `publication.autocreate.mode=disabled`, so the connector role needs no table-ownership/`CREATE` privileges to bootstrap it. `CREATE PUBLICATION` lives only in the goose migration, never in the sqlc-parsed `schema.sql`.

### Wiring (main.go)

`main.go` wires everything manually (no DI framework):
1. Load config → init tracing → open pgxpool
2. `sharedjwt.NewConfig` from `libs/go/jwt`
3. Instantiate repos (`NewPostgres`) → usecases (`NewCommand`/`NewQuery`) → transport handlers
4. Register ConnectRPC handlers on an `http.ServeMux`
5. Wrap with `middleware.Chain`: RequestID → SecureLogger → ErrorHandler → SecureHeaders → CORS → RateLimiter
6. ConnectRPC interceptor `NewAuthWithPublicProcedures` validates Bearer JWTs on all procedures except `Login` and `Refresh`

### JWT auth

- HMAC-signed tokens; access tokens carry `sub` (userID), `jti`, `role`, `org_roles[]`, `kind:"ACCESS"`
- `middleware.NewAuthWithPublicProcedures` is a ConnectRPC UnaryInterceptorFunc applied at handler registration
- `middleware.NewRequireRole(roles...)` is a separate per-handler interceptor for RBAC gates (matches against `cserver.OrgRolesFromCtx`)
- After validation, claims land in context via `cserver.SetAuthClaims` (single `role`) + `cserver.SetOrgContext` (org id/code + `org_roles[]`); retrieve with `cserver.RoleFromCtx` / `cserver.OrgRolesFromCtx`

### sqlc

Queries live in `internal/modules/<module>/repository/queries/<module>.sql`. After editing:
```bash
just sqlc iam-service
```
The generated files in `repository/db/` (`models.go`, `querier.go`, `*.sql.go`) must not be edited manually.

### Environment variables

| Variable | Default | Notes |
|---|---|---|
| `PORT` | `4000` | |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:4000,http://localhost:3000,http://localhost:3001` | CSV of web origins (4000 iam-service, 3000 iam-web, 3001 wms-web); credentialed (refresh-cookie) CORS forbids `*` |
| `DATABASE_URL` | — | pgx connection string |
| `JWT_SECRET` | — | HMAC signing key |
| `JWT_ACCESS_TTL` | `15m` | |
| `JWT_REFRESH_TTL` | `7d` | |
| `OTLP_ENABLED` | `false` | Master switch for trace export; traces export only when this is truthy **and** `OTLP_ENDPOINT` is set |
| `OTLP_ENDPOINT` | — | OpenTelemetry collector |
| `METRICS_PORT` | `:9001` | Prometheus scrape port |
| `LOG_PERSISTENCE` | `false` | When truthy, also write logs to a rotating file (in addition to stdout) |
| `LOG_DIR` | `logs` | Directory for the rotating log file (`<dir>/app.log`); used only when `LOG_PERSISTENCE` is on |
| `LOG_PRINT_LEVEL` | `WARN` | Minimum level printed to stdout (`DEBUG`/`INFO`/`WARN`/`ERROR`) |
| `LOG_FILE_LEVEL` | `INFO` | Minimum level written to the log file; independent of `LOG_PRINT_LEVEL` |
| `LOG_COLOR` | `false` | When truthy, print human-readable ANSI-coloured stdout (only when stdout is a TTY); the rotating file stays JSON |

### Module boundaries

Entity modules (`token/`, `user/`, `permission/`, …) are isolated — they own their own domain, repository, and usecase. The rules:

1. **No cross-module imports.** An entity module must never import the domain, repository, or usecase of another entity module.
2. **Cross-module data access via sqlc only.** If a module needs data owned by another module, add the SQL query to *its own* `repository/queries/` directory and run `just sqlc iam-service` to generate the db layer. Do not reach into the other module's repository.
3. **Feature modules own cross-cutting logic.** When a flow requires coordinating multiple entity modules (e.g. `auth/` orchestrating `token/` + `user/`), implement it as a *feature module*. Feature modules may import other modules' usecases and repositories via their `domain/` interfaces.

### Patterns to follow

- **Usecase split**: `command`/`query` structs and their constructors live in `usecase/abtraction.go` — no interfaces in that file.
- **Port interfaces**: `<Module>CommandPort` and `<Module>QueryPort` live in `domain/usecase.go`, not in the usecase package. Mocks are generated into `domain/mock/usecase.go`.
- **Repository naming**: the repository interface is named `<Module>Repository` (e.g. `UserRepository`, `RoleRepository`) and lives in `domain/repository.go`. Its mock is generated into `domain/mock/repository.go`.
- **DTOs**: input/output types belong in `domain/dto.go` (or inline in `domain/<module>.go` for org-style modules). Never define DTOs in the usecase package.
- **Token pair issuance**: always goes through the private `issueTokenPair` helper in `auth/usecase/issue_token_pair.go`; never generate JWTs elsewhere.
- **Mock regeneration**: after changing any interface in `domain/repository.go` or `domain/usecase.go`, run `just mock iam-service` to regenerate `domain/mock/`.

