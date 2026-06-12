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
- **Single write method per aggregate** — the repository and querier db exposes exactly one `Save<Entity>` method (upsert via `ON CONFLICT DO UPDATE`). There are no separate `Create<Entity>` / `Update<Entity>` write methods.
  - **Create**: build the domain entity directly from the input, then call `Save<Entity>`. No prior `Get` needed.
  - **Update / delete**: call `Get<Entity>ByIDForCmd` first to load the current state, apply mutations, then call `Save<Entity>` with the full entity.
  ```go
  // create
  func (c *command) CreateOrgConfig(ctx context.Context, input domain.CreateOrgConfigInput) error {
      cfg := domain.NewOrgConfig(input)
      cfg.CreatedByID = cserver.UserIDFromCtx(ctx)
      return c.repo.SaveOrgConfig(ctx, cfg)
  }

  // update
  func (c *command) UpdateOrgConfig(ctx context.Context, input domain.UpdateOrgConfigInput) error {
      cfg, err := c.repo.GetOrgConfigByIDForCmd(ctx, input.ID)
      if err != nil { return err }
      cfg.Value = input.Value
      cfg.UpdatedByID = cserver.UserIDFromCtx(ctx)
      return c.repo.SaveOrgConfig(ctx, *cfg)
  }
  ```

### `Get<Entity>ByIDForCmd` — naming and implementation

The method that loads an entity before a mutation is always named `Get<Entity>ByIDForCmd` on the domain interface.

**Domain interface** (`domain/repository.go`):
```go
type RoleRepository interface {
    GetRoleByIDForCmd(ctx context.Context, id string) (*Role, error)
    SaveRole(ctx context.Context, r *Role) (*Role, error)
}
```

**Repository implementation** (`repository/postgres.go`):
```go
func (r *roleRepo) GetRoleByIDForCmd(ctx context.Context, id string) (*domain.Role, error) {
    db := r.getDB(ctx)
    row, err := r.q.GetRoleByIDForCmd(ctx, db, roledb.GetRoleByIDForCmdParams{ID: id})
    if err != nil {
        return nil, err
    }
    if row == nil { // sqlc :one returns (nil, nil) on no rows — never errors.Is(err, ErrNoRows)
        return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
    }
    result := rowToDomain(row)
    return &result, nil
}
```

Rules:
- Domain method is always `Get<Entity>ByIDForCmd` (e.g. `GetRoleByIDForCmd`) — entity-prefixed to mirror the sqlc-generated querier method, so the name is identical across the querier, repo, and domain layers.
- Return `errs.NewNotFoundError` (never `nil, nil`) when the row is missing.
- Only call this from write-path (command) usecases; read-path callers query the DB directly.
- The `.sql` query shape for `Get<Entity>ByIDForCmd` (by id only, no `deleted_at IS NULL`, no `FOR UPDATE`) and `Save<Entity>` (no `WHERE` on the upsert) lives in `sqlc-queries.md` → **Command-path queries**.

## Constructors

- **Usecase** `command`/`query` structs are unexported. `NewCommand`/`NewQuery` return the **concrete** `*command`/`*query` (tests in the same package instantiate them directly). Both `command` and `query` hold `db database.DB` plus a `getDB(ctx)` helper so they pick up a context-scoped tx — see **DB and transaction plumbing**.
  ```go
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
- **Repository** `NewPostgres` accepts `database.DB` (satisfied by `*database.DBPool` and a transaction) and returns the **domain interface** `domain.<Module>Repository`, hiding the concrete struct:
  ```go
  type orgRepo struct{ db database.DB; q orgdb.Querier }
  func NewPostgres(db database.DB) domain.OrgRepository { return &orgRepo{db: db, q: orgdb.New()} }
  ```
  Never instantiate with a bare `&orgRepo{}` — fields stay nil and panic.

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
| `database` | `Connect`, `LoadConfig`, `IsUniqueViolation`, `DBTX`, `DB`, `DBPool`, `ErrNoRows` | pgx pool + re-exported pgx types |
| `errs` | `NewXxxError`, `Check`, `IsCode`, `IsKey` | Typed error codes |
| `jwt` | `GenerateAccessToken`, `GenerateRefreshToken`, `ParseJTI` | HMAC-SHA256 JWT |
| `must` | `Must[T]`, `OK` | Panic helpers (init/startup only) |
| `retry` | `Do(maxAttempts, baseDelay, fn)` | Exponential backoff |
| `tracing` | `Init`, `StartTracing` | OTel + Prometheus |
| `transaction` | `WithTx`, `TxFromCtx` | Context-scoped DB transactions w/ auto-retry |
| `val` | `Or[T]`, `PtrStr/Int32/...`, `DerefStr/...`, `TimeProto` | Pointer/zero-value helpers |
| `buf/iam/v1` | Generated stubs | IAM proto bindings |

- **errs**: all errors use `errs`. Codes: `CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError, CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError, CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError`. Test with `IsCode`/`IsKey`; never match message strings.
- **transaction**: `WithTx` opens a tx, stores it via `SetTx`, runs the callback, commits/rolls back, retries serialization (`40001`) + deadlock (`40P01`) up to 3×.
- **cserver**: setters return a new ctx; getters return zero on miss (never panic).

## DB and transaction plumbing

- **Never import pgx/pgxpool directly in app code.** Use `database` re-exports: `*database.DBPool` (not `*pgxpool.Pool`), `database.DBTX` (not `pgx.Tx`), `database.ErrNoRows` (not `pgx.ErrNoRows`). Only `libs/go/database` and `libs/go/transaction` import pgx.
- **`database.DB` vs `database.DBTX`** — don't confuse them:
  - `database.DB` is the minimal `Exec`/`Query`/`QueryRow` interface; both `*database.DBPool` and a transaction satisfy it. Use it for repo fields, `NewPostgres` params, and `getDB` returns. All querier methods take `db database.DB` as the 2nd param. (The sqlc-generated `<module>db.DBTX`, e.g. `orgdb.DBTX`, is structurally identical — always prefer the shared `database.DB` name, never the per-module alias.)
  - `database.DBTX` embeds full `pgx.Tx`; only real transactions satisfy it (`*database.DBPool` does **not**). Use it only for context-stored tx and test-suite `Tx` fields.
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
