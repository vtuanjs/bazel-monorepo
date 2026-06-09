---
paths: ["**/*.go"]
---

# Go Code Style

## After editing

- **Format**: run `go fmt ./apps/<service>/...` from the repo root (e.g. `go fmt ./apps/iam-service/...`)
- **Build**: if you added/removed imports, run `bazel run //:gazelle` to regenerate BUILD files before building
- **Mock generation**: if you added/changed an interface file, run `go generate ./apps/<service>/...` to regenerate mocks
- **Test**: run `bazel test //apps/<service>/...` (or the relevant lib target) to verify nothing broke

## Interfaces

- Every interface file must have this directive at the top (after the `package` line):
  ```go
  //go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
  ```
- After modifying any interface, run `go generate ./apps/<service>/...` from the repo root to regenerate mocks

## Naming & enums

- **String enums**: always UPPERCASE — `const Active Status = "ACTIVE"`, never `"active"`

## Function parameters

- Max 3 parameters per function (excluding `ctx` and `db`)
- `ctx context.Context` — always first if present
- `db DBTX` — always second if present (optional; see [DB and transaction plumbing](#db-and-transaction-plumbing))
- If a function needs more than 3 business parameters, group them into an input struct:

```go
// wrong — too many parameters
func (s *svc) CreateItem(ctx context.Context, db DBTX, id, name, status string, order int) error

// correct — grouped into input struct
type CreateItemInput struct {
    ID     string
    Name   string
    Status string
    Order  int
}

func (s *svc) CreateItem(ctx context.Context, db DBTX, input CreateItemInput) error
```

- Simple scalar outputs don't need wrapping; only inputs follow this rule

## Pointer usage

- Use pointers only for: receivers, modify-in-place args, large structs, disambiguating `(nil, err)` returns
- Never pointer for: maps, channels, functions, interfaces — these already hold internal pointers
- **Nullable DB fields**: use `*string`, `*bool`, `*time.Time`, `*[]byte` to represent SQL NULL — both in sqlc-generated models and domain types that mirror them
- **sqlc `:many` queries generate `[]*T`** — accept this in the `repository/db/` layer; do not fight it
- **Domain list results use `[]T`** (non-pointer slice) — mapper functions convert `[]*T` from the db layer to `[]T` for domain types

## Layer architecture

### Domain owns business logic

Validation, invariants, and rules belong in `domain/<module>.go`. Usecases must not contain business logic — call domain functions instead.

### Usecase is an orchestrator

A usecase sequences calls to domain functions and repository/db methods. It must not contain `if`/`switch` that encode business rules.

### Current user ID belongs in the usecase, not the transport

Never extract the actor identity in the transport handler and pass it as a parameter. The usecase is responsible for reading it from context:

```go
// wrong — transport extracts and passes userID
func (h *Handler) CreateOrgRole(ctx context.Context, req *connect.Request[...]) (...) {
    userID := cserver.UserIDFromCtx(ctx)
    h.cmd.CreateOrgRole(ctx, domain.CreateOrgRoleInput{..., CreatedByID: userID})
}

// correct — usecase reads from context
func (c *command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
    input.CreatedByID = cserver.UserIDFromCtx(ctx)
    return c.repo.CreateOrgRole(ctx, input)
}
```

- Input DTOs must not include `CreatedByID`/`UpdatedByID`/`DeletedByID` as fields the caller sets — the usecase sets them internally
- In tests, inject the actor via `cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, false)` and assert the full struct (including the actor field) in mock expectations

### Usecase structs are private; constructors return domain port interfaces

`Command` and `Query` structs are unexported (`command`, `query`). Both hold a `db *pgxpool.Pool` for transaction support. Their constructors return the corresponding domain port interface so external packages never depend on the concrete type:

```go
// usecase/abtraction.go
type command struct {
    db   *pgxpool.Pool
    repo domain.OrgRepository
}
type query struct {
    db      *pgxpool.Pool
    querier orgdb.Querier
}

func NewCommand(db *pgxpool.Pool, repo domain.OrgRepository) domain.OrgCommandPort {
    return &command{db: db, repo: repo}
}
func NewQuery(db *pgxpool.Pool) domain.OrgQueryPort {
    return &query{db: db, querier: orgdb.New(db)}
}

// wrong — exported struct leaks the concrete type
type Command struct{ repo domain.OrgRepository }
func NewCommand(repo domain.OrgRepository) *Command { return &Command{repo: repo} }
```

For usecases that call sqlc `db/Querier` directly (query path), add a `getDB` helper to resolve the active transaction or fall back to the pool — see [DB and transaction plumbing](#db-and-transaction-plumbing).

### Read path — call `db/` Querier directly

For queries, usecases call the sqlc-generated `db/Querier` directly. Do not route reads through `repository/postgres.go` — the extra indirection adds no value for reads.

Query methods must return domain types, not orgdb types. Add mapper functions in `usecase/mapper.go` to convert. Always resolve the active DB connection via `getDB` before calling the querier:

```go
// usecase/get_organization.go
func (q *query) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
    db := q.getDB(ctx)
    row, err := q.querier.GetOrganizationByID(ctx, db, orgdb.GetOrganizationByIDParams{ID: id})
    // ...
    return orgToDomain(row), nil
}
```

### Write path — always go through `repository/postgres.go`

Mutations must use the repository interface (`domain.<Module>Repository`). Never call `db/Querier` directly for writes.

## Repository layer

### Interface contract

Repository interfaces live in `domain/repository.go` and must use only domain types — no pgx, pgconn, or DB-layer types:

```go
// domain/repository.go — domain types only
type OrgRepository interface {
    CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*Organization, error)
    GetOrganizationByID(ctx context.Context, id string) (*Organization, error)
}
```

The concrete implementation lives in `repository/postgres.go` — pgx types are fine there.

### Constructor returns the domain interface

`NewPostgres` accepts a `DBTX` (the module's `db/` package interface, satisfied by both `*pgxpool.Pool` and `pgx.Tx`) and returns `domain.<Module>Repository`. This keeps the concrete type fully hidden and allows the repo to participate in the transaction pattern:

```go
import orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"

type orgRepo struct {
    db orgdb.DBTX
    q  orgdb.Querier
}

func NewPostgres(db orgdb.DBTX) domain.OrgRepository {
    return &orgRepo{db: db, q: orgdb.New(db)}
}

// wrong — returns concrete type, leaks internal struct
func NewPostgres(db orgdb.DBTX) *orgRepo { return &orgRepo{db: db, q: orgdb.New(db)} }
```

Repo methods resolve the active DB connection via `getDB` before calling the querier — see [DB and transaction plumbing](#db-and-transaction-plumbing). Never instantiate with a bare struct literal — the fields stay nil and panic:

```go
// wrong — leaves db and q nil
repo := &orgRepo{}
```

### Explicit mapper functions

Write one named mapper per aggregate. Never cast or assign DB row fields inline in method bodies:

```go
func orgToDomain(row *orgdb.Organization) *domain.Organization {
    return &domain.Organization{
        ID:      row.ID,
        Name:    row.Name,
        // ...
    }
}
```

### Unique constraint → duplicate error

Detect Postgres error code `23505` and translate it using `errs`. Use `database.IsUniqueViolation` from `libs/go/database` — do not rewrite this helper locally. Do not define domain-level error vars (e.g. `domain.ErrOrgMemberAlreadyExists`):

```go
import "github.com/vtuanjsorg/monorepo/libs/go/database"

// in the method:
if err != nil {
    if database.IsUniqueViolation(err) {
        return nil, errs.NewDuplicateError("member already exists", nil)
    }
    return nil, err
}
```

## Shared Go libs (`libs/go`)

Always prefer these shared packages over rolling your own. Import path prefix: `github.com/vtuanjsorg/monorepo/libs/go/`.

| Package | Key exports | Purpose |
|---|---|---|
| `api` | `NewRPCError(err)`, `ResOK[T](msg)` | Map internal errors to ConnectRPC responses |
| `auth` | `Validator`, `NoOpValidator`, `Claims` | Shared auth token validation interface |
| `chunk` | `Of[T](s, n)` | Split slices into chunks of size n |
| `crypto` | `Hash(plain)`, `Verify(plain, hash)` | bcrypt password hashing |
| `cserver` | `SetAuthClaims`, `UserIDFromCtx`, `OrgIDFromCtx`, `RequestIDFromCtx` | Store/retrieve auth + request metadata in context |
| `database` | `Connect(ctx, cfg)`, `LoadConfig()`, `IsUniqueViolation(err)`, `DBTX`, `DBPool`, `ErrNoRows` | pgx connection pool, error helpers, and re-exported pgx types (see two-level DBTX design) |
| `errs` | `NewXxxError()`, `Check()`, `IsCode()`, `IsKey()` | Typed error codes (see below) |
| `jwt` | `GenerateAccessToken`, `GenerateRefreshToken`, `ParseJTI` | HMAC-SHA256 JWT with access/refresh distinction |
| `must` | `Must[T](v, err)`, `OK(err)` | Panic helpers for init/startup code only |
| `retry` | `Do(maxAttempts, baseDelay, fn)` | Exponential backoff retry |
| `tracing` | `Init(ctx, cfg)`, `StartTracing(ctx, name)` | OpenTelemetry + Prometheus metrics |
| `transaction` | `WithTx(ctx, db, fn)`, `TxFromCtx(ctx)` | Context-scoped DB transactions with auto-retry |
| `val` | `Or[T]`, `PtrStr/Int32/Int64/Bool/Float64`, `DerefStr/Int32/Int64/Bool/Float64`, `TimeProto(*time.Time)` | Pointer + zero-value helpers; `TimeProto` converts `*time.Time` → `*timestamppb.Timestamp` |
| `buf/iam/v1` | Generated ConnectRPC stubs | IAM service proto bindings |

### Error system (`errs`)

All errors must use `errs`. Available codes:

```
CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError,
CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError,
CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError
```

Use `errs.Check(err)` to unwrap, `errs.IsCode(err, code)` to test by code, `errs.IsKey(err, key)` for key disambiguation. Never match on error message strings.

### Transaction pattern (`transaction`)

`transaction.WithTx` starts a `pgx.Tx`, stores it in context via `SetTx`, runs the callback, and commits or rolls back. It retries on serialization failures (`40001`) and deadlocks (`40P01`) up to 3 times. Use `transaction.TxFromCtx(ctx)` inside handlers that need the active transaction. See [DB and transaction plumbing](#db-and-transaction-plumbing) for the full pattern.

### Context values (`cserver`)

Setters return a new `context.Context`; getters return zero values on a miss — never panic. Use `cserver.UserIDFromCtx(ctx)` inside usecases (never in transport) to read the actor identity.

## DB and transaction plumbing

### Never import pgx or pgxpool directly in app code

App code (service packages under `apps/`) must not import `github.com/jackc/pgx/v5` or `github.com/jackc/pgx/v5/pgxpool` directly. Use the re-exported types from `libs/go/database` instead:

| Need | Use | Not |
|---|---|---|
| Pool type | `*database.DBPool` | `*pgxpool.Pool` |
| Transaction type (context / suite) | `database.DBTX` | `pgx.Tx` |
| No-rows sentinel | `database.ErrNoRows` | `pgx.ErrNoRows` |

Only `libs/go/database` and `libs/go/transaction` import pgx packages directly.

### Two-level DBTX design

There are two different DBTX-shaped interfaces in play — do not confuse them:

**`database.DBTX`** (in `libs/go/database`) — embeds the full `pgx.Tx` interface, so only actual transactions implement it. Used to type context-stored transactions (`transaction.SetTx` / `TxFromCtx`) and the `Tx` field in test suites. `*database.DBPool` does **not** satisfy this interface.

**`<module>db.DBTX`** (sqlc-generated, e.g. `orgdb.DBTX`) — only requires `Exec`, `Query`, `QueryRow`. Both `*database.DBPool` and `database.DBTX` satisfy this minimal interface. This is the type used in `NewPostgres`, repo struct fields, and `getDB` return values.

```
                         satisfies orgdb.DBTX?   satisfies database.DBTX?
*database.DBPool            ✓                          ✗
database.DBTX               ✓                          ✓
```

All sqlc-generated querier methods take `db <module>db.DBTX` as their second parameter.

### The `getDB` helper

Every struct that calls sqlc querier methods directly must have a `getDB` helper. It returns the active transaction from context if one exists, otherwise falls back to the pool/DBTX field:

```go
func (r *orgRepo) getDB(ctx context.Context) orgdb.DBTX {
    if tx := transaction.TxFromCtx(ctx); tx != nil {
        return tx
    }
    return r.db
}
```

Add this method to:
- **Postgres repo structs** — when any method calls `r.q.SomeMethod(ctx, db, ...)`
- **Usecase query structs** — when any query method calls the querier directly (read path)
- **Usecase command structs** — when any method calls the querier directly (not via the repo interface)

### Repo struct layout

```go
type orgRepo struct {
    db orgdb.DBTX    // pool passed at construction; overridden by tx at call time
    q  orgdb.Querier // created once via orgdb.New(db) in NewPostgres
}

// Accept orgdb.DBTX (the module-local alias); *database.DBPool satisfies it.
func NewPostgres(db orgdb.DBTX) domain.OrgRepository {
    return &orgRepo{db: db, q: orgdb.New(db)}
}

func (r *orgRepo) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
    db := r.getDB(ctx)
    row, err := r.q.InsertOrganization(ctx, db, orgdb.InsertOrganizationParams{...})
    // ...
}
```

### Usecase struct layout

```go
type command struct {
    db   *pgxpool.Pool
    repo domain.OrgRepository
}

// Starting a transaction in a command usecase:
func (c *command) TransferMember(ctx context.Context, ...) error {
    return transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
        // repo methods called with txCtx automatically use the tx via getDB
        if _, err := c.repo.DeleteOrgMember(txCtx, ...); err != nil {
            return err
        }
        _, err := c.repo.CreateOrgMember(txCtx, ...)
        return err
    })
}
```

### Test isolation

Integration tests store a per-test transaction in context via `transaction.SetTx` so all repo calls automatically use it and roll back after the test. The suite's `Tx` field is typed as `database.DBTX`:

```go
// testutil/suite.go
s.Ctx = transaction.SetTx(s.Ctx, tx)  // tx is database.DBTX

// integration test setup — pass the pool, not the tx
repo := userrepo.NewPostgres(s.Pool)
cmd  := NewCommand(s.Pool, repo)
// calls inside the test use s.Ctx, which carries the tx → automatic rollback
```

In **unit tests** (mocks), construct the struct directly and skip `db`:

```go
newSuite := func(ctrl *gomock.Controller) *testSuite {
    mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
    return &testSuite{
        sut:      &command{repo: mockRepo},  // db is nil — no WithTx in unit tests
        mockRepo: mockRepo,
    }
}
```

For query unit tests that mock the `Querier`, use `gomock.Any()` for the `db` argument since the pool is nil and the exact value doesn't matter:

```go
s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(row, nil)
```

