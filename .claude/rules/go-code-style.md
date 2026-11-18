---
paths: ["**/*.go"]
---

# Go Code Style

> Short, must-follow rules. Each section points to a **canonical module** (`role` for the write
> path, `audit-log-service`/`user` for Kafka, …) — read that tested code for the full shape; don't reconstruct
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
- **State changes are domain methods** — named for the business action (`u.Block()`, `u.VerifyEmail()`, `u.ChangePassword(old, newHash)`), returning `error` when a rule can reject. They change only business state — audit fields go through a separate `u.MarkUpdated(actorID)` (sets `UpdatedByID` + `UpdatedAt = time.Now().UTC()`), called by the usecase alongside the action: `func(u *domain.User) error { u.Block(); u.MarkUpdated(actorID); return nil }`. `version` is never touched in the domain — the `UPDATE` bumps it (`version = version + 1 WHERE version = @version`). Usecases don't assign entity fields directly. Fields stay exported (the repo maps rows to them; auth reads them). Don't add per-field setters — `SetLocked(true)` is still a raw assignment. Timestamps are stamped inside the domain (`MarkUpdated`, `SoftDelete()` set `time.Now().UTC()` themselves) — don't pass `now` in. Pass in what the domain shouldn't fetch itself: the actor ID and an already-hashed password (hash outside the retry). Codes and tokens built from rules (TTL, randomness) get a domain constructor too (`domain.NewPasswordResetCode(userID, now)`). Canonical: `user/domain/user.go`, `user/domain/user_code.go`.
- **Usecase orchestrates** — sequences domain + repo calls (transactions, outbox, actor from ctx, hashing); no `if`/`switch` encoding business rules.
- **Actor ID belongs in the usecase**, never transport. The usecase reads it from context (`cserver.UserIDFromCtx(ctx)`) and sets `CreatedByID`/`UpdatedByID`/`DeletedByID`. Input DTOs must **not** expose those fields. In tests, inject via `cserver.SetAuthClaims(ctx, "actor-1", "jti", "")` (userID, jti, role) and assert the actor field in mock expectations.
- **No usecase port interfaces** — transport (handlers, Kafka consumers) holds the concrete `*usecase.Command` / `*usecase.Query` (exported structs from `usecase/abtraction.go`). There is no `domain/usecase.go`; add a small unexported interface inside transport only if one handler has logic worth testing in isolation.
- **Read path** — transport → `*usecase.Query` → sqlc `db/Querier` (`q.q.<Query>(ctx, q.getDB(ctx), …)`); transport never holds a querier or db. Never route reads through `repository/postgres.go`. Fetch a screen's data in one query (JOIN / `LATERAL` + `array_agg`) rather than several round-trips stitched together in Go — e.g. `user` `GetCurrentUser` (user + org + role ids/names). Query methods return domain DTOs via mappers in `usecase/query.go` (or `mapper.go`).
- **Write path** — always go through the `domain.<Module>Repository` interface; never call `db/Querier` directly for writes.

## Write path — three methods per aggregate

The `domain.<Module>Repository` interface exposes exactly three methods (`role` is the reference module):
`Get<Entity>ByID` (load by PK, `deleted_at IS NULL`, NotFound when missing), `Insert<Entity>` (create), `RetryUpdate<Entity>(ctx, id, mutateFn)` (optimistic-lock read-modify-write — **opens no transaction**).

- **Create**: a domain constructor that takes the input and actor (`domain.Create(in, actorID)`, wrapping `domain.New(...)`), then `Insert`. No prior `Get`. (`version` is DB-managed.)
- **Update / delete**: never load-then-save in the usecase — mutate inside the `RetryUpdate` closure (set fields, or `DeletedAt` for soft delete). Business rules in the closure; returning an error aborts with no retry.
- **The `version` check is what prevents lost updates, not the transaction** (READ COMMITTED lets two txs overwrite each other; `UPDATE … WHERE version = ?` turns the loser into `errs.CodeConcurrentUpdateError` → re-read → retry). A transaction is only for making **several writes** commit together.
- **`RetryUpdate` shape**: `database.WithRetry(ctx, func() error { Get<Entity>ByID(ctx) → mutateFn → version-guarded UPDATE via r.getDB(ctx) })`. No `WithTx`, no `Begin` — the single `UPDATE` is atomic on its own; `WithRetry` re-reads and retries only on `CodeConcurrentUpdateError`. Canonical: `user/repository/postgres.go: RetryUpdateUser`.
- **Transactions are opened by the usecase**, only when several writes must commit together (outbox, mark code used, another aggregate): `transaction.WithTx(ctx, c.db, …)` and pass `txCtx` — `getDB` makes the repo's read + UPDATE run in that tx. Canonical: `user/usecase/registration.go: VerifyEmail`, `user/usecase/password.go: ResetPassword`.
- **Only exception**: a `RetryUpdate` that itself issues **several** write statements (today only `organization` `RetryUpdateOrgMember`: member + its roles) wraps them in `transaction.WithTx` so it stays atomic when called without a usecase tx.
- **`mutateFn` should stay fast** — it re-runs on every conflict retry, and when the usecase opened a tx it holds that connection. Pure CPU work that needs the current state (e.g. bcrypt `Verify` against the stored hash) is fine in a no-tx `RetryUpdate`; anything with side effects is not.
  - Work that doesn't depend on the stored aggregate goes **before** `RetryUpdate` (runs once, not per retry), result passed into the closure. Canonical: `user/usecase/password.go: ChangePassword` (`Hash` outside, `Verify` against `u.Password` inside).
  - Non-idempotent side effects (charge, email, external create): never call inline — insert an outbox event in that tx.
  - Very hot single fields (`last_login`, counters): use a dedicated targeted `UPDATE … SET col = …` query, not `RetryUpdate` — a full-row CAS would conflict with every other update.
- Inside any `WithTx` closure, pass `txCtx` to repo calls, never the outer `ctx` — `ctx` makes `getDB` fall back to the pool and borrow a **second** connection while the tx holds one (pool-exhaustion deadlock under load).
- **Always guard `if err != nil { return nil, err }` before `domain.ToOutput(result)`** — `ToOutput(nil)` panics.
- Repo holds `database.Pool` (wired from main; `Begin` is only used where `WithTx` is called); `RetryUpdate` is a version-guarded CAS — branch on `err != nil` **first** (`ErrNoRows`→`errs.NewConcurrentUpdateError`, `IsUniqueViolation`→duplicate), then map success.
- Some repos expose extra methods beyond the three (e.g. `user`: `FindByEmail`, `SaveCode`, `FindCode`, `MarkCodeUsed`) — fine for side tables/lookups, but the aggregate itself is written only via `Insert`/`RetryUpdate`.

Canonical: the **`role`** module — `repository/postgres.go` (`GetRoleByID`/`InsertRole`/`RetryUpdateRole` via `database.WithRetry`), `usecase/command.go` (writes calling `Create`/`Update`/`SoftDelete` on the domain), `usecase/query.go`, `usecase/abtraction.go` (`command`/`query`/`getDB`). Read it instead of reconstructing. Gotcha: `UPDATE … RETURNING :one` emits raw `pgx.ErrNoRows` (a plain `SELECT :one` returns `nil,nil`) — that's why the conflict check is `errors.Is(err, database.ErrNoRows)`.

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
- `database.Pool` (has `Begin` — for code that calls `WithTx`) ⊃ `database.DB` (minimal `Exec`/`Query`/`QueryRow` — query fields, querier 2nd param) ; `database.DBTX` (= `pgx.Tx`, full tx — only the context-stored tx / test `Tx` fields).
- `getDB(ctx)` returns the context tx if present (`transaction.TxFromCtx`), else the field — used in repos, command **and** query usecases so reads pick up a per-test tx (read-after-write).
- Open transactions with `transaction.WithTx(ctx, c.db, fn)` only when several writes must commit together; repo calls inside use `txCtx`. It retries (up to 3×, via `database.WithRetry`) **only** `errs.CodeConcurrentUpdateError` — Postgres serialization failures/deadlocks are converted to it. Every other error, including `errs.CodeConflictError` and `errs.CodeRetryableError`, returns immediately.
- **Concurrent update vs conflict**: a version-guarded `UPDATE` that matched no row (`ErrNoRows`) → `errs.NewConcurrentUpdateError("<ENTITY>_UPDATE_CONFLICT", …)` (re-load fixes it; maps to `connect.CodeAborted`). A business rule, or a client-supplied stale `version` (`o.Version != version`) → `errs.NewConflictError` (retrying can't fix it). Never use `CodeConcurrentUpdateError` for business rules, and `CodeRetryableError` (generic, e.g. upstream outage → `Unavailable`) never re-runs a tx.

Canonical: `libs/go/database/` (`WithRetry`, `IsUniqueViolation`) + `libs/go/transaction/` (definitions); `role/usecase/abtraction.go` (`getDB`), `role/usecase/integration_test.go` (per-test tx isolation).

## Event-driven / Kafka

- Depend only on `libs/go/kafka` interfaces (`Publisher`/`Subscriber`/`Client`/`Message`) — never import `segmentio/kafka-go` outside `libs/go/kafka`. Context propagates over headers automatically.
- **Producer**: hold a `kafka.Publisher`; `nil` = no-op; publish **after** the tx commits; log-and-continue on failure (never fail the call). `Key` = aggregate id; `Topic` from a constant.
- **Consumer** = a `transport/consumer.go` that owns Kafka and passes **domain types** to the usecase. `Run` declares `kafka.Subscription`s → `kafka.RunSubscriptions`. Handler `return nil` acks / `return err` redelivers; skip malformed payloads (log + nil). Batch handlers are **not** retryable; set `MaxAttempts` only on single-message/idempotent handlers.
- **Event payload** = its own `<X>Event` type in `domain`, JSON-tagged, additive-only, with a `To<Aggregate>()` mapper. Cross-module events use a **local** mirror struct (no cross-module import).
- When delivery must be atomic with the DB write, use the **outbox** (`event_store` + `libs/go/outboxevent`) instead of best-effort publish.

Canonical: `libs/go/kafka/` (interfaces/client/runner); direct producer = `iam-service/internal/middlewares/audit_log_interceptor.go` (`publishAuditLog`); consumer = `apps/audit-log-service/internal/auditlog/consumer.go` (+ `handler.go`, tests `audit_log_test.go`/`integration_test.go`); outbox = `iam-service` `user/usecase/registration.go` (`RegisterUser`) + `event_store/outbox_event.go`; wiring = `cmd/api/main.go`.
→ To scaffold one: the **kafka-consumer** / **kafka-producer** skills (they chain `new-module`/`sqlc-writer`).

## Shared Go libs (`libs/go`)

Prefer these over rolling your own (prefix `github.com/vtuanjsorg/monorepo/libs/go/`): `api`, `chunk`, `crypto`, `cserver`, `database`, `errs`, `events`, `idutil`, `jwt`, `kafka`, `logger`, `must`, `outboxevent`/`errorevent`, `retry`, `testutil`, `tracing`, `transaction`, `val`. Proto stubs: `github.com/vtuanjsorg/monorepo/libs/gobuf/...`.

- **retry vs database.WithRetry**: `libs/go/retry` is a generic retry-any-error loop (e.g. SDK polling). For optimistic-lock DB writes use `database.WithRetry` — it retries only `CodeConcurrentUpdateError`.

- **errs**: all errors use `errs`; test with `IsCode`/`IsKey`, never message strings. Codes: `CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError, CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError, CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError, CodeConcurrentUpdateError`.
- **cserver**: setters return a new ctx; getters return zero on miss (never panic).
- **api** (proto helpers): use `api.NulableTimeToProto`, `api.StringValueToPtr`, `api.BoolValueToPtr`, `api.Int32ValueToPtr`, `api.Int64ValueToPtr` to convert between proto wrapper types and Go pointer types. These live in `libs/go/api/proto.go` — `api.TimeProto` / `val.TimeProto` do **not** exist.

Canonical: each package's dir + doc comments under `libs/go/`.
