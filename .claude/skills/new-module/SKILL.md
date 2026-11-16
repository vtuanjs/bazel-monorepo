---
name: new-module
description: Scaffold a new Go module under apps/<domain>-service/internal/modules/<module>/ following the entity-module template (domain/usecase/repository/transport layers + sqlc + mocks + main.go wiring). TRIGGERS: new module, scaffold module, add a module, create module, add <X> module to <domain>-service, bootstrap a domain module.
---

# New Module Scaffold

Creates a new module in `apps/<domain>-service/internal/modules/<module>/` matching the **`role`** template (the reference for the optimistic-lock write path; `org_config`/`feature_flag` are the older single-`Save` style — don't copy them for new modules).

**Read first** — this skill is the workflow; conventions live in the rules:
- `.claude/rules/go-code-style.md` — layer architecture, naming, `database.Pool`/`DB`/`DBTX`, command/query split, the three-method write path (`Get<Entity>ByID` + `Insert<Entity>` + `RetryUpdate<Entity>`), errs.
- `.claude/rules/sqlc-queries.md` — query shapes (use the **sqlc-setup** + **sqlc-writer** skills for the SQL steps).
- `.claude/rules/proto-style.md` — proto contracts (run `just proto` after edits).
- `apps/<domain>-service/CLAUDE.md` — layer stack + module boundaries.

## Decide first

- **Module name** — `snake_case` dir (e.g. `org_config`), matching the proto service domain.
- **Entity vs feature module** — *entity* modules own one aggregate and **never import another module's** domain/repo/usecase; cross-module reads go through *their own* sqlc query. *Feature* modules (like `auth`) orchestrate across entities and may import other modules' domain ports. This template is for an **entity** module.
- **Proto service** — the transport layer binds to a generated `<domain>v1connect.New<Module>ServiceHandler`. If it doesn't exist, define the service/RPCs in `proto/<domain>/v1/` first and run `just proto` (see `proto-style.md`).

## Files to hand-write

Package = the directory name (`domain`, `usecase`, `repository`, `transport`). Module path prefix: `github.com/vtuanjsorg/monorepo/apps/<domain>-service/internal/modules/<module>`.

**domain/**
- `dto.go` — input/result structs only: `<Op>Input`, `List<X>Result{ Items []<X>; Total int }`. No funcs/interfaces.
- `<module>.go` — aggregate struct (`<Entity>`) including a `Version int32` field, nullable fields as `*T`, factory `New<Entity>(..., version int32) <Entity>` returning a **value** (callers pass `1` on create).
- `repository.go` — `//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock` on line 1, then `type <Module>Repository interface` with the three write-path methods (domain types only, no pgx/db types):
  ```go
  Get<Entity>ByID(ctx context.Context, id string) (*<Entity>, error)
  Insert<Entity>(ctx context.Context, e *<Entity>) (*<Entity>, error)
  RetryUpdate<Entity>(ctx context.Context, id string, mutateFn func(*<Entity>) error) (*<Entity>, error)
  ```
- `usecase.go` — same `//go:generate` directive, then `<Module>CommandPort` (writes) + `<Module>QueryPort` (reads); method names match the proto RPCs.

**usecase/**
- `abtraction.go` — unexported `command{ repo domain.<Module>Repository }` + `NewCommand(repo domain.<Module>Repository) *command` (no `db`/`getDB` by default — `RetryUpdate` opens no transaction; add `db database.Pool` + `getDB` only if the command opens its own `WithTx` to make several writes atomic, e.g. outbox); unexported `query{ db database.DB; q <module>db.Querier }` + `NewQuery(db database.DB) *query` + `getDB(ctx) database.DB` helper. No interfaces in this file.
- `mapper.go` — `<entity>From<Query>Row(row <module>db.<Query>Row) domain.<Entity>` converters (by value).
- `<flow>.go` — grouped by business flow, not one file per op: reads in `query.go`; a small CRUD module keeps its writes in `command.go`, a larger one splits writes per flow (split past ~300 lines). Reference: `user/usecase` (`registration.go`, `password.go`, `account_status.go`, `query.go`). Commands hang off `*command`: **create** → `domain.New(...)` → set actor → `Insert<Entity>`; **update/delete** → `RetryUpdate<Entity>(ctx, id, func(e){ mutate; return nil })`, guarding `if err != nil { return nil, err }` before `ToOutput` (set actor from `cserver.UserIDFromCtx(ctx)` inside the closure). Queries hang off `*query` (call `q.q.<Query>(ctx, q.getDB(ctx), …)` → map → return; missing row → `errs.NewNotFoundError`, never `nil,nil`).

**repository/**
- `postgres.go` — unexported `<abbr>Repo{ db database.Pool; q <module>db.Querier }` (Pool, as wired from main), `NewPostgres(db database.Pool) domain.<Module>Repository`, `getDB(ctx) database.DB`, named mappers, the three interface methods. `Insert<Entity>` → `Save<Entity>`, translating `database.IsUniqueViolation` → `errs.NewDuplicateError`. `RetryUpdate<Entity>` wraps `database.WithRetry(ctx, …)` (**no** `WithTx`): load via `Get<Entity>ByID(ctx, …)` → `mutateFn` → version-guarded `Update<Entity>` on `r.getDB(ctx)` (passing `e.Version`) → branch on `err != nil` FIRST: `errors.Is(err, database.ErrNoRows)` → `errs.NewConcurrentUpdateError("<ENTITY>_UPDATE_CONFLICT", …)` (zero rows = stale version → retried), `database.IsUniqueViolation` → `errs.NewDuplicateError`, else return; map on success. Only if the method issues several write statements, wrap those in `transaction.WithTx`. See go-code-style.md for the full body and the ErrNoRows gotcha.
- `queries/<module>.sql` — written via the **sqlc-writer** skill (one file per table).

**transport/**
- `api.go` — `Handler{ cmd domain.<Module>CommandPort; qry domain.<Module>QueryPort }`, `NewHandler(cmd, qry) *Handler`, proto↔domain helpers (`to<Entity>Msg`, `from…Request`), and RPC methods `func (h *Handler) <RPC>(ctx, *connect.Request[iamv1.<Req>]) (*connect.Response[iamv1.<Resp>], error)` wrapping errors with `api.NewRPCError(err)` and returning `api.ResOK(...)`.

## Generated — do not hand-write

| Output | Command |
|---|---|
| `repository/db/*` (sqlc) | register module in `sqlc.yaml` (**sqlc-setup** skill), then `just sqlc iam-service` |
| `repository/mock/querier.go` | produced by `just sqlc iam-service` (sqlc `go_generate_mock`) |
| `domain/mock/{repository,usecase}.go` | `just mock iam-service` (from the two `//go:generate` directives) |
| `BUILD.bazel` (all dirs) | `bazel run //:gazelle` |

## Wire into the service

Edit `apps/<domain>-service/cmd/api/main.go` — add import aliases (`<module>repo`/`<module>uc`/`<module>transport`), then in sequence (mirror the existing `org_config` block):
```go
<m>Postgres := <module>repo.NewPostgres(pool)
<m>Cmd := <module>uc.NewCommand(pool, <m>Postgres)
<m>Qry := <module>uc.NewQuery(pool)
// ...
path, svc = <domain>v1connect.New<Module>ServiceHandler(<module>transport.NewHandler(<m>Cmd, <m>Qry), opts...)
mux.Handle(path, svc)
```

## Order of operations

1. Proto service/RPCs exist? If not, add to `proto/<domain>/v1/` → `just proto`.
2. Add the table to `apps/<domain>-service/sql/schema.sql` + a goose migration under `sql/migration/`.
3. Write `domain/` files (4).
4. Register module in `sqlc.yaml` (**sqlc-setup**) → write `queries/<module>.sql` (**sqlc-writer**) → `just sqlc <domain>-service`.
5. Write `usecase/` + `repository/postgres.go` + `transport/api.go`.
6. Wire `main.go`.
7. `bazel run //:gazelle` → `just mock <domain>-service` → `bazel build //apps/<domain>-service/...` → `bazel test //apps/<domain>-service/...`.
8. Add unit tests per the `integration-test` skill / `go-test-style.md`.

If the module also publishes or consumes Kafka events, add those with the **kafka-producer** / **kafka-consumer** skills after the module compiles.
