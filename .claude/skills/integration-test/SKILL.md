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
- For `query`: wire `NewQuery(s.Pool, <module>db.New())` — pass the pool; the query's own `getDB` picks up the per-test tx, so reads see writes made earlier in the same test.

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

The shared `testutil.DBSuite` at `libs/go/testutil/suite.go` handles pool/tx/context lifecycle. Embed it — do not copy the lifecycle methods.

```go
//go:build integration

package usecase

import (
	"testing"

	"github.com/stretchr/testify/suite"

	domain      "<module-domain-import-path>"
	<module>repo "<module-repo-import-path>"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type <Module>Suite struct {
	testutil.DBSuite
	cmd *Command // omit if module has no command
	qry *Query   // omit if module has no query
	// declare fixture IDs here (populated in SetupTest)
}

func Test<Module>Suite(t *testing.T) {
	suite.Run(t, new(<Module>Suite))
}

func (s *<Module>Suite) SetupTest() {
	s.DBSuite.SetupTest() // initializes s.Tx and s.Ctx — must be first

	// actor-id is set by DBSuite.SetupTest via SetAuthClaims.
	// Insert the FK row so write paths can set created_by_id.
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated)
		 VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	// Insert all fixtures the suite's tests share (IDs, FK rows, etc.).
	// Every row is rolled back automatically at TearDownTest.

	repo := <module>repo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool, <module>db.New())
}
```

Rules:
- Build tag `//go:build integration` is mandatory — keeps these out of normal `bazel test //...`.
- Package is `package usecase` (same package, not `_test`) so test methods can access unexported structs directly.
- Always call `s.DBSuite.SetupTest()` first in the overriding `SetupTest` — it opens the transaction and sets `s.Tx`/`s.Ctx`.
- Wire deps with `s.Pool` (command, repo, **and** query). `getDB(ctx)` picks the per-test tx up from the context on both the read and write paths, so all SQL runs inside the rolled-back transaction.
- One suite struct per module, not per usecase.

### 5. Insert all test data inline — never use seed

All fixtures must live inside `SetupTest` (shared across tests) or at the top of the individual test method (test-specific). **Do not reference seed row IDs, emails, or names.**

```go
// SetupTest: shared fixture
s.orgID = "org-integ-test-1"
_, err = s.Tx.Exec(s.Ctx,
    `INSERT INTO organizations (id, code, name, owner_id, created_by_id)
     VALUES ($1, 'INTEGTEST1', 'Integ Test Org', 'actor-id', 'actor-id')`,
    s.orgID,
)
s.Require().NoError(err)

// Individual test: test-specific fixture
func (s *FooSuite) TestFoo_DuplicateCode() {
    _, err := s.Tx.Exec(s.Ctx,
        `INSERT INTO organizations (id, code, name, owner_id, created_by_id)
         VALUES ('org-clash', 'CLASH', 'Clash Org', 'actor-id', 'actor-id')`,
    )
    s.Require().NoError(err)
    // now try to create another org with code 'CLASH' and assert duplicate error
}
```

### 6. Add test methods to the suite

Append inside the same file, one method per usecase behavior:

```go
func (s *<Module>Suite) Test<Method>_<Condition>() {
	// arrange — insert test-specific fixtures here if needed
	in := domain.<InputType>{
		// fill in input fields using fixture IDs from SetupTest
	}

	// act
	out, err := s.cmd.<Method>(s.Ctx, in)

	// assert — return value
	s.NoError(err)
	s.NotEmpty(out.ID)

	// assert — DB state (mandatory for write paths)
	var col string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT col FROM table WHERE id = $1`, out.ID,
	).Scan(&col))
	s.Equal("expected", col)
}
```

Naming: `Test<Method>_Success`, `Test<Method>_DuplicateName`, etc.

### 7. Run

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
