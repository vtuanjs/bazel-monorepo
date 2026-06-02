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
