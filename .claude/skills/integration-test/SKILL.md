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
- For `command`: wire `NewCommand(s.Pool, <module>repo.NewPostgres(s.Pool), …)` — pass the pool; writes pick up the per-test tx from the context via `getDB`.
- For `query`: wire `NewQuery(s.Pool)` — pass the pool; the query's own `getDB` picks up the per-test tx, so reads see writes made earlier in the same test.

### 2. Check for existing integration_test.go

```bash
ls apps/iam-service/internal/modules/<module>/usecase/integration_test.go 2>/dev/null
```

- **Found**: add a new test method to the existing suite struct — do NOT create a second `TestXxxSuite` runner.
- **Not found**: create the file with the full suite scaffold below.

### 3. Wire the concrete dependencies

Wire every dependency with `s.Pool`. Both the write path (repo/command) and the read path (query) call `getDB(ctx)`, which returns the per-test tx stored in the context by `DBSuite.SetupTest` — so all SQL, reads and writes, runs inside the same rolled-back transaction without passing the tx explicitly.

| Module | generated-db import alias | repository import alias |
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

	// Wire everything with s.Pool. Writes (repo/command) and reads (query) both
	// pick up the per-test tx from the context via getDB, so they share one
	// rolled-back transaction — including read-after-write assertions.
	repo := <module>repo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}
```

Rules:
- Build tag `//go:build integration` is mandatory — keeps these out of normal `bazel test //...`.
- Package is `package usecase` (same package, not `_test`) so test methods can access unexported structs directly.
- Always call `s.DBSuite.SetupTest()` first in the overriding `SetupTest` — it opens the transaction and sets `s.Tx`/`s.Ctx`.
- Wire deps with `s.Pool` (command, repo, **and** query). `getDB(ctx)` picks the per-test tx up from the context on both the read and write paths, so all SQL runs inside the rolled-back transaction.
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
just deps && just migrate iam-service && just seed iam-service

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
