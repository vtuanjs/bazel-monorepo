---
paths: ["**/*.go"]
---

# Go Code Style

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
- **Actor ID belongs in the usecase**, never transport. The usecase reads it from context:
  ```go
  func (c *command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
      role := domain.NewOrgRole(input)
      role.CreatedByID = cserver.UserIDFromCtx(ctx)
      return c.repo.SaveOrgRole(ctx, role)
  }
  ```
  Input DTOs must not expose `CreatedByID`/`UpdatedByID`/`DeletedByID` for the caller to set. In tests, inject via `cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")` and assert the actor field in mock expectations.
- **Read path** — transport layer calls the sqlc `db/Querier` directly (transport → querier db), passing `transport.db` directly to query methods. Only route through a usecase when the read involves meaningful orchestration or business logic; in that case the usecase passes `query.db` directly. Never route simple reads through `repository/postgres.go`. Query methods return domain types via mappers in `usecase/mapper.go`.
- **Write path** — always go through the `domain.<Module>Repository` interface; never call `db/Querier` directly for writes.
- **Write path is three methods per aggregate** (the `role` module is the reference implementation). The `domain.<Module>Repository` interface exposes exactly:
  ```go
  type RoleRepository interface {
      GetRoleByID(ctx context.Context, id string) (*Role, error)                                  // load by PK (deleted_at IS NULL); NotFound when missing
      InsertRole(ctx context.Context, r *Role) (*Role, error)                                      // create
      RetryRoleUpdate(ctx context.Context, id string, mutateFn func(*Role) error) (*Role, error)   // optimistic-lock read-modify-write
  }
  ```
  > Method name in code is `RetryUpdateRole` (verb-then-entity); pick one convention per repo and match the existing module.
  - **Create**: build the aggregate from input with `domain.New(...)`, set `CreatedByID`/`UpdatedByID` from `cserver.UserIDFromCtx(ctx)`, call `InsertRole`. No prior `Get`. (`version` is DB-managed — `DEFAULT 0` on insert — so the value `New` sets isn't persisted; it's read back from the row.)
  - **Update / delete**: never load-then-save in the usecase. Call `RetryUpdate<Entity>(ctx, id, mutateFn)`; the `mutateFn` closure receives the freshly-loaded aggregate and applies the change (set fields, or set `DeletedAt` for a soft delete). The repo does load → mutate → version-guarded update inside one retried transaction.
  ```go
  // create
  func (c *command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
      r := domain.New(in.Name, in.Group, in.Description) // version is DB-managed
      actorID := cserver.UserIDFromCtx(ctx)
      r.CreatedByID, r.UpdatedByID = actorID, actorID
      saved, err := c.roles.InsertRole(ctx, &r)
      if err != nil { return nil, err }
      return domain.ToOutput(saved), nil
  }

  // update — mutate inside the closure; guard err BEFORE ToOutput (ToOutput(nil) panics)
  func (c *command) Update(ctx context.Context, in domain.UpdateInput) (*domain.RoleOutput, error) {
      result, err := c.roles.RetryUpdateRole(ctx, in.ID, func(r *domain.Role) error {
          r.Name = in.Name
          r.Description = in.Description
          r.UpdatedByID = cserver.UserIDFromCtx(ctx)
          return nil
      })
      if err != nil { return nil, err }
      return domain.ToOutput(result), nil
  }

  // delete — soft delete via the same closure
  func (c *command) Delete(ctx context.Context, id string) error {
      _, err := c.roles.RetryUpdateRole(ctx, id, func(r *domain.Role) error {
          now := time.Now()
          r.DeletedAt = &now
          r.UpdatedByID = cserver.UserIDFromCtx(ctx)
          return nil
      })
      return err
  }
  ```
  - Business rules live in the `mutateFn` — returning an error from it aborts the transaction with no retry.
  - **Always guard `if err != nil { return nil, err }` before `domain.ToOutput(result)`** — `ToOutput` dereferences its argument and panics on a nil aggregate (the not-found / conflict path returns `(nil, err)`).
  - **Legacy modules** (`org_config`, `organization`, `user`, …) still use the older single-`Save<Entity>` + `Get<Entity>ByIDForCmd` pattern. Leave them as-is; use the three-method pattern above for new modules and when migrating.

### Repository write methods — `GetByID`, `Insert`, `RetryUpdate`

The aggregate carries a `Version int32` field (DB-managed: `DEFAULT 0` on insert, `version + 1` per update). Optimistic locking is a true compare-and-swap: `RetryUpdate` loads the current version, then issues a version-guarded `UPDATE … WHERE id = $1 AND version = $expected` — a stale version matches zero rows and becomes a retryable conflict.

**Repository implementation** (`repository/postgres.go`). The repo holds `database.Pool` (not `database.DB`) because `RetryUpdate` opens its own transaction — only the pool has `Begin`:
```go
type roleRepo struct {
    db database.Pool
    q  roledb.Querier
}
func NewPostgres(db database.Pool) domain.RoleRepository { return &roleRepo{db: db, q: roledb.New()} }

// GetRoleByID is the SAME read query as the read path (deleted_at IS NULL).
func (r *roleRepo) GetRoleByID(ctx context.Context, id string) (*domain.Role, error) {
    row, err := r.q.GetRoleByID(ctx, r.getDB(ctx), roledb.GetRoleByIDParams{ID: id})
    if err != nil {
        return nil, err
    }
    if row == nil { // sqlc :one returns (nil, nil) on no rows — never errors.Is(err, ErrNoRows)
        return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
    }
    result := rowToDomain(/* row..., */ row.Version)
    return &result, nil
}

func (r *roleRepo) RetryUpdateRole(ctx context.Context, id string, mutateFn func(*domain.Role) error) (*domain.Role, error) {
    var result *domain.Role
    err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
        ro, err := r.GetRoleByID(ctx, id) // current state + version
        if err != nil {
            return err
        }
        if err := mutateFn(ro); err != nil {
            return err // business rule failed — no retry
        }
        // Update<Entity> is the version-guarded UPDATE … WHERE id AND version.
        updated, err := r.q.UpdateRole(txCtx, transaction.TxFromCtx(txCtx), roledb.UpdateRoleParams{ /* fields from ro */, Version: ro.Version })
        if err != nil { // ← branch on err FIRST
            // UPDATE … RETURNING emits raw ErrNoRows on zero rows (the custom
            // sqlc plugin only converts ErrNoRows→nil for plain SELECTs). Zero
            // rows == version mismatch == another tx won → retryable conflict.
            if errors.Is(err, database.ErrNoRows) {
                return errs.NewConflictError("ROLE_UPDATE_CONFLICT", "role was updated by another transaction, please retry", nil)
            }
            if database.IsUniqueViolation(err) {
                return errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil)
            }
            return err
        }
        mapper := rowToDomain(/* updated..., */ updated.Version)
        result = &mapper
        return nil
    })
    if err != nil {
        return nil, err
    }
    return result, nil
}
```

Rules:
- `Get<Entity>ByID` is the **same** read query as the read path (`deleted_at IS NULL` guard) and returns `errs.NewNotFoundError` (never `nil, nil`) when missing. It is used both standalone and as the load step inside `RetryUpdate`. There is **no** separate `Get…ForCmd` query — soft-deleted rows are not loadable for mutation, so restore-via-update is unsupported (add a dedicated query if a module needs restore).
- `Insert<Entity>` calls the `Save<Entity>` insert/upsert and translates `database.IsUniqueViolation(err)` → `errs.NewDuplicateError`.
- `RetryUpdate` uses the dedicated **`Update<Entity>`** query (version-guarded CAS, `WHERE id AND version`), not `Save<Entity>`. **Important sqlc gotcha**: unlike a plain `SELECT :one` (which the plugin converts to `(nil, nil)` on no rows — so you never `errors.Is(err, ErrNoRows)` for reads), `UPDATE … RETURNING :one` returns **raw `pgx.ErrNoRows`** on zero rows. So `RetryUpdate` must `errors.Is(err, database.ErrNoRows)` (the re-export — never import pgx) and translate it to `errs.NewConflictError`.
- **`RetryUpdate` control flow is the easy thing to get wrong**: branch on `err != nil` first — translate `ErrNoRows`→conflict, `IsUniqueViolation`→duplicate, else return — THEN map on the **success** path. Inverting it (`if err == nil { return nil }` first) returns `(nil, nil)` on success (result never set) and panics on a nil row on error.
- The CAS guarantee is real: a concurrent commit before our update fails the `WHERE version` predicate (zero rows → conflict → retry); a concurrent commit after ours fails *its* predicate. No silent last-write-wins window.
- `transaction.WithTx` retries `CodeConflictError` (plus 40001/40P01) up to 3× — see **Shared Go libs → transaction**.
- The `.sql` shapes (`Get<Entity>ByID` read query, `Save<Entity>` upsert) live in `sqlc-queries.md` → **Command-path queries**.

## Constructors

- **Usecase** `command`/`query` structs are unexported. `NewCommand`/`NewQuery` return the **concrete** `*command`/`*query` (tests in the same package instantiate them directly). The `query` always holds `db database.DB` + a `getDB(ctx)` helper so reads pick up a context-scoped tx. The `command` holds `db`/`getDB` **only if it opens its own transaction** (orchestrating writes across multiple repos); a single-aggregate command that delegates writes to the repo's `RetryUpdate` holds **only the repo** (the repo owns the tx) — see `role`'s command.
  ```go
  // single-aggregate command (role) — no db: the repo owns transactions
  type command struct{ roles domain.RoleRepository }
  func NewCommand(roles domain.RoleRepository) *command { return &command{roles: roles} }

  // multi-repo command — holds db + getDB to open its own WithTx
  type command struct{ db database.DB; repo domain.OrgRepository }
  func NewCommand(db database.DB, repo domain.OrgRepository) *command { return &command{db: db, repo: repo} }
  func (c *command) getDB(ctx context.Context) database.DB {
      if tx := transaction.TxFromCtx(ctx); tx != nil { return tx }
      return c.db
  }

  type query struct{ db database.DB; q orgdb.Querier }
  func NewQuery(db database.DB) *query { return &query{db: db, q: orgdb.New()} }
  func (q *query) getDB(ctx context.Context) database.DB {
      if tx := transaction.TxFromCtx(ctx); tx != nil { return tx }
      return q.db
  }
  ```
- **Repository** `NewPostgres` returns the **domain interface** `domain.<Module>Repository`, hiding the concrete struct. A write-path repo that implements `RetryUpdate` takes `database.Pool` (it needs `Begin` for `WithTx`); a read-only/legacy repo may take the narrower `database.DB`:
  ```go
  // write-path repo (role pattern) — owns transaction boundaries
  type roleRepo struct{ db database.Pool; q roledb.Querier }
  func NewPostgres(db database.Pool) domain.RoleRepository { return &roleRepo{db: db, q: roledb.New()} }
  ```
  `database.Pool` satisfies `database.DB`, so `getDB(ctx) database.DB` and the querier calls still work unchanged. Never instantiate with a bare `&roleRepo{}` — fields stay nil and panic.

## Repository layer

- Repository interfaces live in `domain/repository.go` and use **only domain types** (no pgx/pgconn/db-layer types). The implementation in `repository/postgres.go` may use pgx types.
- **One named mapper per aggregate** — never cast/assign DB row fields inline:
  ```go
  func orgToDomain(row *orgdb.Organization) *domain.Organization {
      return &domain.Organization{ID: row.ID, Name: row.Name /* ... */}
  }
  ```
- **Unique constraint → duplicate error**: detect with `database.IsUniqueViolation(err)` (don't reimplement) and translate via `errs`. Don't define domain error vars for this. Error keys must be UPPERCASE:
  ```go
  if database.IsUniqueViolation(err) { return nil, errs.NewDuplicateError("MEMBER_ALREADY_EXISTS", "member already exists", nil) }
  ```

## Shared Go libs (`libs/go`)

Prefer these over rolling your own. Prefix: `github.com/vtuanjsorg/monorepo/libs/go/`.

| Package | Key exports | Purpose |
|---|---|---|
| `api` | `NewRPCError(err)`, `ResOK[T](msg)` | Internal errors → ConnectRPC responses |
| `auth` | `Validator`, `NoOpValidator`, `Claims` | Auth token validation |
| `chunk` | `Of[T](s, n)` | Split slices into chunks |
| `crypto` | `Hash`, `Verify` | bcrypt hashing |
| `cserver` | `SetAuthClaims`, `UserIDFromCtx`, `OrgIDFromCtx`, `RequestIDFromCtx` | Auth + request metadata in context |
| `database` | `Connect`, `LoadConfig`, `IsUniqueViolation`, `DBTX`, `DB`, `Pool`, `ErrNoRows` | pgx pool + re-exported pgx types |
| `errs` | `NewXxxError`, `Check`, `IsCode`, `IsKey` | Typed error codes |
| `jwt` | `GenerateAccessToken`, `GenerateRefreshToken`, `ParseJTI` | HMAC-SHA256 JWT |
| `must` | `Must[T]`, `OK` | Panic helpers (init/startup only) |
| `retry` | `Do(maxAttempts, baseDelay, fn)` | Exponential backoff |
| `tracing` | `Init`, `StartTracing` | OTel + Prometheus |
| `transaction` | `WithTx`, `TxFromCtx` | Context-scoped DB transactions w/ auto-retry |
| `val` | `Or[T]`, `PtrStr/Int32/...`, `DerefStr/...`, `TimeProto` | Pointer/zero-value helpers |
| `buf/iam/v1` | Generated stubs | IAM proto bindings |

- **errs**: all errors use `errs`. Codes: `CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError, CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError, CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError`. Test with `IsCode`/`IsKey`; never match message strings.
- **transaction**: `WithTx(ctx, dbtx database.Pool, fn)` opens a tx, stores it via `SetTx`, runs the callback, commits/rolls back, and retries serialization (`40001`), deadlock (`40P01`), **and optimistic-lock conflicts (`errs.CodeConflictError`)** up to 3×. If ctx already carries a tx, `fn` runs in it directly (no new tx, no retry). The retry predicate is `err == nil || (!isRetryable(err) && !errs.IsConflictError(err))` → return; i.e. retry on retryable-PG-error **or** conflict (an `OR`, not an `AND`).
- **cserver**: setters return a new ctx; getters return zero on miss (never panic).

## DB and transaction plumbing

- **Never import pgx/pgxpool directly in app code.** Use `database` re-exports: `database.Pool` (an **interface** — `DB` + the pool-only `Begin`/`Close`; `*pgxpool.Pool` satisfies it, and `database.Connect` returns one), `database.DBTX` (= `pgx.Tx`), `database.ErrNoRows` (not `pgx.ErrNoRows`). Only `libs/go/database` and `libs/go/transaction` import pgx.
- **`database.Pool` vs `database.DB` vs `database.DBTX`** — don't confuse them:
  - `database.Pool` is the pool **interface** (`DB` plus the pool-only `Begin`/`Close`); `*pgxpool.Pool` satisfies it. It has `Begin`, so a write-path repo that calls `transaction.WithTx` holds a `Pool` field and takes it in `NewPostgres`. Because it is an interface — not the concrete `*pgxpool.Pool` — unit tests can inject `testutil.NewMockDB()`, a fake that records `Begin`/`Commit`/`Rollback`, to exercise `WithTx`'s "no tx in ctx → start one" branch without a real DB.
  - `database.DB` is the minimal `Exec`/`Query`/`QueryRow` interface; both `database.Pool` and a transaction satisfy it. Use it for query-usecase fields, legacy repo fields, `getDB` returns, and the 2nd param of every querier method. (The sqlc-generated `<module>db.DBTX`, e.g. `orgdb.DBTX`, is structurally identical — always prefer the shared `database.DB` name, never the per-module alias.)
  - `database.DBTX` (= `pgx.Tx`) is the full transaction; only real transactions satisfy it (`database.Pool` does **not**). Use it only for the context-stored tx and test-suite `Tx` fields.
- **`getDB` helper** — used in postgres repos, command usecases, **and query usecases** to pick up a context-scoped transaction:
  ```go
  func (r *orgRepo) getDB(ctx context.Context) database.DB {
      if tx := transaction.TxFromCtx(ctx); tx != nil { return tx }
      return r.db
  }
  ```
  Query usecases use `getDB(ctx)` too, so reads pick up a context-scoped tx (e.g. a per-test tx — this is what makes integration-test read-after-write work). Only the transport read path passes its `.db` field directly.
- **Starting a transaction** in a command usecase — repo calls with `txCtx` auto-use the tx via `getDB`:
  ```go
  func (c *command) TransferMember(ctx context.Context, ...) error {
      return transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
          if _, err := c.repo.DeleteOrgMember(txCtx, ...); err != nil { return err }
          _, err := c.repo.CreateOrgMember(txCtx, ...)
          return err
      })
  }
  ```
- **Test isolation**: Integration tests store a per-test tx via `transaction.SetTx(s.Ctx, tx)` (suite `Tx` is `database.DBTX`) and roll it back in teardown. Both paths pick the tx up from the context via `getDB` — repos/command usecases on the write side, query usecases on the read side. Construct repos and usecases (command **and** query) with the **pool** (`s.Pool`), not the tx — the ctx carries the tx, so a query can read back a write made earlier in the same test (read-after-write).
