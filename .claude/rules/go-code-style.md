---
paths: ["**/*.go"]
---

# Go Code Style

> Short, must-follow rules. Each section points to a **canonical module** (`role` for the write
> path, `log`/`user` for Kafka, …) — read that tested code for the full shape; don't reconstruct
> from memory, and don't paste code back into this file.

## Generated files — never hand-edit

`repository/db/` and `mock/` are fully generated.

| Changed | Regenerate with |
|---|---|
| SQL queries / schema | `just sqlc <app>` (e.g. `just sqlc iam-service`) |
| Interface added/changed | `just mock <app>` |
| Go imports added/removed | `bazel run //:gazelle` (before building) |

Every interface file needs this directive after `package`:
```go
//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
```

## After editing

- Format: `go fmt ./apps/<service>/...`
- Test: `bazel test //apps/<service>/...`

## Naming & enums

- String enums always UPPERCASE: `const Active Status = "ACTIVE"`.

## Function parameters

- Max 3 business params (excluding `ctx`/`db`). More → group into an input struct.
- `ctx context.Context` first; `db database.DB` second (if present).
- Only inputs get wrapped — simple scalar outputs don't.

```go
type CreateItemInput struct{ ID, Name, Status string; Order int }
func (s *svc) CreateItem(ctx context.Context, db database.DB, input CreateItemInput) error
```

## Pointer usage

- Pointers only for: receivers, modify-in-place args, large structs, disambiguating `(nil, err)`.
- Domain factory funcs (`New`, `NewXxx` in `domain/<module>.go`) return the value `T`, never `*T` — they always build a valid aggregate, so there's no "no data"/`(nil, err)` case to signal with `nil`. Callers take `&r` if a `*T` is needed downstream (e.g. passing to `SaveXxx`).
- Never for maps, channels, funcs, interfaces (already hold internal pointers).
- Nullable DB fields → `*string`/`*bool`/`*time.Time`/`*[]byte` (SQL NULL), in both sqlc models and mirroring domain types.
- sqlc `:many` returns `[]T` (value slice, `disable_result_slice_pointers: true`) — accept it in `repository/db/`. Domain list results use `[]T`; mappers receive each element by value directly.

## Layer architecture

- **Domain owns business logic** — validation, invariants, rules live in `domain/<module>.go`.
- **Usecase orchestrates** — sequences domain + repo calls; no `if`/`switch` encoding business rules.
- **Actor ID belongs in the usecase**, never transport. The usecase reads it from context (`cserver.UserIDFromCtx(ctx)`) and sets `CreatedByID`/`UpdatedByID`/`DeletedByID`. Input DTOs must **not** expose those fields. In tests, inject via `cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")` and assert the actor field in mock expectations.
- **Read path** — transport calls the sqlc `db/Querier` directly (transport → querier db), passing `transport.db` to query methods. Route through a usecase only for meaningful orchestration; then the usecase passes `query.db` directly. Never route simple reads through `repository/postgres.go`. Query methods return domain types via mappers in `usecase/mapper.go`.
- **Write path** — always go through the `domain.<Module>Repository` interface; never call `db/Querier` directly for writes.

## Write path — three methods per aggregate

The `domain.<Module>Repository` interface exposes exactly three methods (`role` is the reference module):
`Get<Entity>ByID` (load by PK, `deleted_at IS NULL`, NotFound when missing), `Insert<Entity>` (create), `RetryUpdate<Entity>(ctx, id, mutateFn)` (optimistic-lock read-modify-write).

- **Create**: `domain.New(...)`, set `CreatedByID`/`UpdatedByID` from ctx, call `Insert`. No prior `Get`. (`version` is DB-managed.)
- **Update / delete**: never load-then-save in the usecase — mutate inside the `RetryUpdate` closure (set fields, or `DeletedAt` for soft delete). Business rules in the closure; returning an error aborts with no retry.
- **Always guard `if err != nil { return nil, err }` before `domain.ToOutput(result)`** — `ToOutput(nil)` panics.
- Repo holds `database.Pool` (needs `Begin`); `RetryUpdate` is a version-guarded CAS — branch on `err != nil` **first** (`ErrNoRows`→conflict, `IsUniqueViolation`→duplicate), then map success.
- **Legacy modules** (`org_config`, `organization`, `user`, …) use the older single-`Save` + `Get…ForCmd` pattern — leave as-is; use the three-method pattern for new modules.

Canonical: the **`role`** module — `repository/postgres.go` (`GetRoleByID`/`InsertRole`/`RetryUpdateRole`), `usecase/{create,update,delete}_role.go`, `usecase/abtraction.go` (`command`/`query`/`getDB`). Read it instead of reconstructing. Gotcha: `UPDATE … RETURNING :one` emits raw `pgx.ErrNoRows` (a plain `SELECT :one` returns `nil,nil`) — that's why the conflict check is `errors.Is(err, database.ErrNoRows)`.

## Repository layer

- Repository interfaces live in `domain/repository.go` and use **only domain types** (no pgx/pgconn/db-layer types). The impl in `repository/postgres.go` may use pgx types.
- **One named mapper per aggregate** — never cast/assign DB row fields inline. Mappers take **value** types and return **value** types (never pointers); callers take `&result` when a `*T` is needed:
  ```go
  func orgToDomain(row orgdb.Organization) domain.Organization {
      return domain.Organization{ID: row.ID, Name: row.Name /* ... */}
  }
  ```
- **Unique constraint → duplicate error**: detect with `database.IsUniqueViolation(err)` (don't reimplement) and translate via `errs`. Don't define domain error vars for this. Error keys must be UPPERCASE:
  ```go
  if database.IsUniqueViolation(err) { return nil, errs.NewDuplicateError("MEMBER_ALREADY_EXISTS", "member already exists", nil) }
  ```

## DB & transactions

- **Never import pgx/pgxpool in app code** — use `database` re-exports (`database.Pool`, `database.DB`, `database.DBTX`, `database.ErrNoRows`).
- `database.Pool` (has `Begin` — for repos that call `WithTx`) ⊃ `database.DB` (minimal `Exec`/`Query`/`QueryRow` — query fields, querier 2nd param) ; `database.DBTX` (= `pgx.Tx`, full tx — only the context-stored tx / test `Tx` fields).
- `getDB(ctx)` returns the context tx if present (`transaction.TxFromCtx`), else the field — used in repos, command **and** query usecases so reads pick up a per-test tx (read-after-write).
- Open transactions with `transaction.WithTx(ctx, c.db, fn)`; repo calls inside use `txCtx`. It auto-retries serialization/deadlock **and** conflicts (`errs.CodeConflictError`) up to 3×.

Canonical: `libs/go/database/` + `libs/go/transaction/` (definitions); `role/usecase/abtraction.go` (`getDB`), `role/usecase/integration_test.go` (per-test tx isolation).

## Event-driven / Kafka

- Depend only on `libs/go/kafka` interfaces (`Publisher`/`Subscriber`/`Client`/`Message`) — never import `segmentio/kafka-go` outside `libs/go/kafka`. Context propagates over headers automatically.
- **Producer**: hold a `kafka.Publisher`; `nil` = no-op; publish **after** the tx commits; log-and-continue on failure (never fail the call). `Key` = aggregate id; `Topic` from a constant.
- **Consumer** = a `transport/consumer.go` that owns Kafka and passes **domain types** to the usecase. `Run` declares `kafka.Subscription`s → `kafka.RunSubscriptions`. Handler `return nil` acks / `return err` redelivers; skip malformed payloads (log + nil). Batch handlers are **not** retryable; set `MaxAttempts` only on single-message/idempotent handlers.
- **Event payload** = its own `<X>Event` type in `domain`, JSON-tagged, additive-only, with a `To<Aggregate>()` mapper. Cross-module events use a **local** mirror struct (no cross-module import).
- When delivery must be atomic with the DB write, use the **outbox** (`event_store` + `libs/go/outboxevent`) instead of best-effort publish.

Canonical: `libs/go/kafka/` (interfaces/client/runner); direct producer = `middlewares/audit_log_interceptor.go` (`publishAuditLog`); consumer = `log/transport/consumer.go`; outbox = `user/usecase/create_user.go` + `event_store/outbox_event.go`; wiring = `cmd/api/main.go`; tests = `log/transport/consumer_test.go`.
→ To scaffold one: the **kafka-consumer** / **kafka-producer** skills (they chain `new-module`/`sqlc-writer`).

## Shared Go libs (`libs/go`)

Prefer these over rolling your own (prefix `github.com/vtuanjsorg/monorepo/libs/go/`): `api`, `auth`, `chunk`, `crypto`, `cserver`, `database`, `errs`, `jwt`, `kafka`, `outboxevent`/`errorevent`, `must`, `retry`, `tracing`, `transaction`, `val`, `buf/iam/v1`.

- **errs**: all errors use `errs`; test with `IsCode`/`IsKey`, never message strings. Codes: `CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError, CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError, CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError`.
- **cserver**: setters return a new ctx; getters return zero on miss (never panic).
- **api** (proto helpers): use `api.TimeProto`, `api.StringValueToPtr`, `api.BoolValueToPtr`, `api.Int32ValueToPtr`, `api.Int64ValueToPtr` to convert between proto wrapper types and Go pointer types. These live in `libs/go/api/proto.go` — **never use `val.TimeProto`** (it does not exist).

Canonical: each package's dir + doc comments under `libs/go/`.
