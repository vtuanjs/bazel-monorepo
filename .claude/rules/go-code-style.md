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
- Never pointer for: slices, maps, channels, strings, functions, interfaces — these already hold internal pointers
- Prefer `[]Book` over `[]*Book` unless you need to share/mutate individual elements

## Repository layer

### Interface contract

Repository interfaces live in `domain/repository.go` and must use only domain types — no pgx, pgconn, or DB-layer types:

```go
// domain/repository.go — domain types only
type OrgRepository interface {
    CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*Organization, error)
    GetOrganizationByID(ctx context.Context, id string) (*Organization, error)
    ListOrganizations(ctx context.Context, input ListOrganizationsInput) (*ListOrganizationsResult, error)
}
```

The concrete implementation lives in `repository/postgres.go` — pgx types are fine there.

### Constructor injects the Querier interface

The repo struct holds an `orgdb.Querier` field (module-aliased to avoid collision with the `db database.Ext` parameter). The constructor injects it. Never instantiate with a bare struct literal — the querier field stays nil and panics:

```go
import orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"

type orgRepo struct{ q orgdb.Querier }

func NewPostgres(q orgdb.Querier) *orgRepo { return &orgRepo{q} }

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

### nil row from `:one` → domain not-found error

The custom sqlc plugin returns `nil, nil` on no rows (never `pgx.ErrNoRows`). Always check for a nil row and return the domain error:

```go
row, err := r.q.GetOrganizationByID(ctx, params)
if err != nil {
    return nil, err
}
if row == nil {
    return nil, domain.ErrOrganizationNotFound
}
return orgToDomain(row), nil
```

### Unique constraint → domain duplicate error

Detect Postgres error code `23505` and translate it to the domain error. Keep the detection in a package-level helper:

```go
func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError
    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// in the method:
if err != nil {
    if isUniqueViolation(err) {
        return nil, domain.ErrOrgMemberAlreadyExists
    }
    return nil, err
}
```

### Optional string fields → pointer helper

Nullable string columns map to `*string` in the generated params. Use a local `ptrString` helper that returns nil for empty input — don't scatter `&s` conversions in every method:

```go
func ptrString(s string) *string {
    if s == "" { return nil }
    return &s
}
```

### JSONB columns

Store JSONB as `[]byte` in the DB layer; expose as `*string` in the domain. Convert in the mapper, not in the method body:

```go
// in orgToDomain:
var metadata *string
if len(row.Metadata) > 0 {
    s := string(row.Metadata)
    metadata = &s
}
```

### Pagination: List + Count always paired

A paginated list query must be paired with a count query. Cap the limit in the repo (not in the usecase); default to 50:

```go
func (r *orgRepo) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) (*domain.ListOrganizationsResult, error) {
    limit := int32(input.Limit)
    if limit <= 0 {
        limit = 50
    }
    rows, err := r.q.ListOrganizations(ctx, orgdb.ListOrganizationsParams{Limit: limit, Offset: int32(input.Skip)})
    if err != nil { return nil, err }
    total, err := r.q.CountOrganizations(ctx)
    if err != nil { return nil, err }
    items := make([]domain.Organization, len(rows))
    for i, row := range rows { items[i] = *orgToDomain(row) }
    return &domain.ListOrganizationsResult{Items: items, Total: int(total)}, nil
}
```
