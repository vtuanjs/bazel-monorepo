---
name: integration-test
description: Write an integration test for a usecase method, appending to temp_test.go. Triggers on "integration test", "add to temp_test", "test against real DB".
argument-hint: "<usecase method to test>"
---

Write an integration test for **$ARGUMENTS** — calls usecase directly against real DB, no gRPC/HTTP layer. Lives in `temp_test.go` in the usecase package.

## Steps

### 1. Read the usecase

Find which struct (`Command` or `Query`) owns the method, and which `domain.Repository` fields it accesses. Check `abtraction.go` in the module's `usecase/` package:

```
apps/iam/internal/modules/<module>/usecase/abtraction.go
```

### 2. Find or create temp_test.go

```bash
ls apps/iam/internal/modules/<module>/usecase/temp_test.go 2>/dev/null
```

- **Found**: reuse the existing `pool` setup already defined in the file
- **Not found**: create with the structure below; ask the user for the Postgres DSN (e.g. `postgresql://postgres:dev@localhost:5432/app`)

### 3. Map fields to concrete implementations

Each `Command`/`Query` field is a `domain.Repository` interface. Wire it from the module's `repository/` package using `NewPostgres(<module>db.New(pool))`:

| Field type | Constructor | Import aliases |
|---|---|---|
| `user/domain.Repository` | `userrepo.NewPostgres(userdb.New(pool))` | `userrepo`, `userdb` |
| `role/domain.Repository` | `rolerepo.NewPostgres(roledb.New(pool))` | `rolerepo`, `roledb` |
| `token/domain.Repository` | `tokenrepo.NewPostgres(tokendb.New(pool))` | `tokenrepo`, `tokendb` |
| `org/domain.Repository` | `orgrepo.NewPostgres(orgdb.New(pool))` | `orgrepo`, `orgdb` |

For `auth.Command`, also wire a `sharedjwt.Config`:
```go
jwtCfg, _ := sharedjwt.NewConfig("dev-secret", "15m", "7d")
```

Wire **only** the fields the target method actually uses; leave others nil.

### 4. Write the test

```go
package usecase_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/role/repository"
	roledb   "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/role/repository/db"
	domain   "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/domain"
	userusecase "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/usecase"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/repository"
	userdb   "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/repository/db"
)

func TestUserCommand_Create(t *testing.T) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, "postgresql://postgres:dev@localhost:5432/app")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	sut := userusecase.NewCommand(
		userrepo.NewPostgres(userdb.New(pool)),
		rolerepo.NewPostgres(roledb.New(pool)),
	)

	t.Run("Create", func(t *testing.T) {
		out, err := sut.Create(ctx, domain.CreateInput{
			Email:     "TODO: test@example.com",
			Password:  "TODO: password",
			FirstName: "TODO: First",
			LastName:  "TODO: Last",
		})
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("Create OK: %+v\n", out)
	})
}
```

- `package usecase_test` (black-box) is preferred; use `package usecase` only when accessing unexported fields
- Leave domain IDs / emails / inputs as `"TODO: ..."` — user fills in before running
- No JWT context injection needed — auth is enforced at the HTTP middleware layer, not inside usecases
- Define no-op types only if the usecase takes an interface for an external service (Kafka, email, etc.)

### 5. Verify and run

```bash
# Regenerate BUILD.bazel after adding imports
bazel run //:gazelle -- update apps/iam

# Verify compilation
bazel build //apps/iam/internal/modules/<module>/usecase/...

# Run against local Postgres (just deps must be running)
go test ./apps/iam/internal/modules/<module>/usecase/... -run ^Test<Struct>_<Method>$ -v
```

## Import ordering (goimports enforced)

`stdlib → third-party (github.com/jackc, connectrpc, …) → internal (github.com/vtuanjsorg/monorepo/…)`

Use module-scoped aliases to avoid base-name collisions between packages: `userrepo`/`userdb`, `rolerepo`/`roledb`, etc.
