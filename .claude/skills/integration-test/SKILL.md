---
name: integration-test
description: Write an integration test for a usecase method using testify/suite with transaction-based isolation (Gojek pattern). Triggers on "integration test", "add to temp_test", "test against real DB".
argument-hint: "<module> <usecase method to test>"
---

Write an integration test for **$ARGUMENTS** — calls the usecase directly against a real DB with no mocks. Each test runs inside a rolled-back transaction so it leaves no data behind.

## Steps

### 1. Read the usecase

In the module's `usecase/` package, open `abtraction.go`:

```
apps/iam-service/internal/modules/<module>/usecase/abtraction.go
```

Note:
- Which struct owns the method: `command` or `query`
- What fields the struct has (each is a dependency to wire)
- For `command`: fields are `domain.Repository` interfaces → wire via `repository.NewPostgres(db.New(tx))`
- For `query`: the `db` field is `orgdb.Querier` → wire via `db.New(tx)` directly

### 2. Check for existing integration_test.go

```bash
ls apps/iam-service/internal/modules/<module>/usecase/integration_test.go 2>/dev/null
```

- **Found**: add a new test method to the existing suite struct — do NOT create a second `TestXxxSuite` runner.
- **Not found**: create the file with the full suite scaffold below.

### 3. Wire the concrete dependencies

The `DBTX` interface in every generated `db` package accepts both `*pgxpool.Pool` and `pgx.Tx`. Pass `s.tx` so every SQL call in the test is within the same rolled-back transaction.

| Module | `db.New(s.tx)` import alias | `repository.NewPostgres(q)` import alias |
|---|---|---|
| organization | `orgdb "…/organization/repository/db"` | `orgrepo "…/organization/repository"` |
| user | `userdb "…/user/repository/db"` | `userrepo "…/user/repository"` |
| role | `roledb "…/role/repository/db"` | `rolerepo "…/role/repository"` |
| token | `tokendb "…/token/repository/db"` | `tokenrepo "…/token/repository"` |
| feature_flag | `ffdb "…/feature_flag/repository/db"` | `ffrepo "…/feature_flag/repository"` |
| org_config | `ocdb "…/org_config/repository/db"` | `ocrepo "…/org_config/repository"` |

For `auth.Command`, also construct a JWT config:
```go
jwtCfg, _ := sharedjwt.NewConfig("dev-secret", "15m", "7d")
```

Wire **only** the fields the target method actually uses; leave others nil.

### 4. Create integration_test.go (if new)

The shared `testutil.DBSuite` at `apps/iam-service/internal/testutil/suite.go` handles pool/tx/context lifecycle. Embed it — do not copy the lifecycle methods.

```go
//go:build integration

package usecase

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/testutil"
	domain      "<module-domain-import-path>"
	<module>db   "<module-db-import-path>"
	<module>repo "<module-repo-import-path>"
)

type <Module>Suite struct {
	testutil.DBSuite
	cmd *command // omit if module has no command
	qry *query   // omit if module has no query
}

func Test<Module>Suite(t *testing.T) {
	suite.Run(t, new(<Module>Suite))
}

func (s *<Module>Suite) SetupTest() {
	s.DBSuite.SetupTest() // initializes s.Tx and s.Ctx — must be first

	q := <module>db.New(s.Tx)
	s.cmd = NewCommand(<module>repo.NewPostgres(q))
	s.qry = NewQuery(q)
}
```

Rules:
- Build tag `//go:build integration` is mandatory — keeps these out of normal `bazel test //...`.
- Package is `package usecase` (same package, not `_test`) so test methods can access unexported structs directly.
- Always call `s.DBSuite.SetupTest()` first in the overriding `SetupTest` — it opens the transaction and sets `s.Tx`/`s.Ctx`.
- Wire deps against `s.Tx` (not `s.Pool`) so all SQL runs inside the rolled-back transaction.
- One suite struct per module, not per usecase.

### 5. Add test methods to the suite

Append inside the same file, one method per usecase behavior:

```go
func (s *<Module>Suite) Test<Method>_<Condition>() {
	// arrange
	in := domain.<InputType>{
		// TODO: fill in input fields
	}

	// act
	out, err := s.cmd.<Method>(s.Ctx, in)

	// assert
	s.NoError(err)
	s.NotEmpty(out.ID)
}
```

Naming: `Test<Method>_Success`, `Test<Method>_DuplicateName`, etc.

Leave input values as `"TODO: ..."` when the exact value is context-dependent — the user fills them in before running.

### 6. Run

```bash
# must be running first
just deps && just migrate iam-service

# run the suite
go test -tags=integration \
  ./apps/iam-service/internal/modules/<module>/usecase/... \
  -run Test<Module>Suite -v
```

No Bazel is needed for integration tests — `go test` with the build tag is the right runner here since Bazel doesn't forward `--define gotags=integration` without extra setup.

## Import ordering (goimports enforced)

`stdlib → third-party (github.com/jackc, testify, …) → internal (github.com/vtuanjsorg/monorepo/…)`

Base import path for all internal packages:
`github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/<module>/…`
