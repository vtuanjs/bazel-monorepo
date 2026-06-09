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
- `db database.Ext` — always second if present (optional)
- If a function needs more than 3 business parameters, group them into an input struct:

```go
// wrong — too many parameters
func (s *svc) CreateItem(ctx context.Context, db database.Ext, id, name, status string, order int) error

// correct — grouped into input struct
type CreateItemInput struct {
    ID     string
    Name   string
    Status string
    Order  int
}

func (s *svc) CreateItem(ctx context.Context, db database.Ext, input CreateItemInput) error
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

`Command` and `Query` structs are unexported (`command`, `query`). Their constructors return the corresponding domain port interface so external packages never depend on the concrete type:

```go
// usecase/abtraction.go
type command struct{ repo domain.OrgRepository }
type query   struct{ db   orgdb.Querier }

func NewCommand(repo domain.OrgRepository) domain.OrgCommandPort { return &command{repo: repo} }
func NewQuery(db orgdb.Querier)            domain.OrgQueryPort   { return &query{db: db} }

// wrong — exported struct leaks the concrete type
type Command struct{ repo domain.OrgRepository }
func NewCommand(repo domain.OrgRepository) *Command { return &Command{repo: repo} }
```

### Read path — call `db/` Querier directly

For queries, usecases call the sqlc-generated `db/Querier` directly. Do not route reads through `repository/postgres.go` — the extra indirection adds no value for reads.

Query methods must return domain types, not orgdb types. Add mapper functions in `usecase/mapper.go` to convert:

```go
// usecase/get_organization.go
func (q *query) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
    row, err := q.db.GetOrganizationByID(ctx, orgdb.GetOrganizationByIDParams{ID: id})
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

`NewPostgres` returns `domain.<Module>Repository`, not the concrete `*orgRepo`. This keeps the concrete type fully hidden and prevents callers from depending on it:

```go
import orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"

type orgRepo struct{ q orgdb.Querier }

func NewPostgres(q orgdb.Querier) domain.OrgRepository { return &orgRepo{q} }

// wrong — returns concrete type, leaks internal struct
func NewPostgres(q orgdb.Querier) *orgRepo { return &orgRepo{q} }
```

The repo struct holds an `orgdb.Querier` field (module-aliased to avoid collision with the `db database.Ext` parameter). Never instantiate with a bare struct literal — the querier field stays nil and panics:

```go
// wrong — leaves q nil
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
| `database` | `Connect(ctx, cfg)`, `LoadConfig()`, `IsUniqueViolation(err)` | pgx connection pool + error helpers |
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

`transaction.WithTx` reuses an existing `*sql.Tx` from context (no nesting) and retries on serialization failures (`40001`) and deadlocks (`40P01`) up to 3 times. Use `transaction.TxFromCtx(ctx)` inside handlers that need the active transaction.

### Context values (`cserver`)

Setters return a new `context.Context`; getters return zero values on a miss — never panic. Use `cserver.UserIDFromCtx(ctx)` inside usecases (never in transport) to read the actor identity.

