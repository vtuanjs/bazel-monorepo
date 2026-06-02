---
paths: ["**/*_test.go"]
---

# Go Test Style

## Core rules

- **Never modify implementation code solely to make a test pass** without it reflecting real business logic. Tests must verify behavior, not be gamed (e.g., no `if testing { return nil }` branches).
- **When a test fails, determine which side is wrong first.** Read the implementation to understand the intended business behavior, then decide whether to fix the test assertion or the implementation. Fixing the wrong side produces a passing test that verifies incorrect behavior.
- **If the implementation is wrong, show a clear warning before changing it.** State what the current implementation does, what the correct behavior should be, and why — then wait for confirmation before editing. Never silently change implementation code.
- Tests must be simple: one assertion per behavior, no logic branches inside test cases.
- No duplicate tests: each sub-case must cover a distinct code path.
- **Coverage must exceed 80% per function under test** (error paths, nil cases, happy paths). A function with fewer than 80% of its branches covered must have additional test cases added before the code is considered done.

## Running tests

```bash
# Run all tests for a service
bazel test //apps/<service>/...

# Run a single package
bazel test //apps/<service>/internal/modules/<module>/usecase/...

# Run with coverage report
bazel coverage //apps/<service>/... --combined_report=lcov
# Coverage output: $(bazel info output_path)/_coverage/_coverage_report.dat

# Quick Go coverage (outside Bazel, for a fast local check)
go test -coverprofile=coverage.out ./apps/<service>/internal/modules/<module>/usecase/...
go tool cover -func=coverage.out
```

## Mock library

This project uses **`go.uber.org/mock/gomock`** — not testify/mock. Key differences:

- Create a controller per sub-test: `ctrl := gomock.NewController(t)` (auto-calls `Finish` via `t.Cleanup`)
- Instantiate mocks with generated constructors, e.g. `mock_user_domain.NewMockRepository(ctrl)`
- Set expectations with `.EXPECT()`: `s.mockUsers.EXPECT().FindByID(ctx, id).Return(user, nil)`
- Inspect arguments with `.Do(func(ctx context.Context, ...) {...})` chained on the expectation
- No `mock.AssertExpectationsForObjects` — `ctrl.Finish()` handles verification automatically

## Mock package locations (IAM)

Mocks are generated into `mock/` subdirectories alongside their source files. Import them with a disambiguating alias:

| Source interface | Generated mock package | Import alias |
|---|---|---|
| `user/domain/repository.go` | `user/domain/mock` | `mock_user_domain` |
| `role/domain/repository.go` | `role/domain/mock` | `mock_role_domain` |
| `token/domain/repository.go` | `token/domain/mock` | `mock_token_domain` |
| `organization/domain/repository.go` | `organization/domain/mock` | `mock_org_domain` |
| `auth/usecase/abtraction.go` | `auth/usecase/mock` | `mock_auth_usecase` |
| `user/usecase/abtraction.go` | `user/usecase/mock` | `mock_user_usecase` |
| `role/usecase/abtraction.go` | `role/usecase/mock` | `mock_role_usecase` |

Base import path: `github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/{module}/{layer}/mock`

## Structure

Use a sub-test-per-case style with a `newSuite` factory defined **inline inside the test function** (not at package level). Pass `*gomock.Controller` into `newSuite` so each sub-test owns its controller.

The `sut` field holds the concrete usecase struct (`*usecase.Command` or `*usecase.Query`), not an interface.

```go
import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/role/domain/mock"
    userdomain "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/domain"
    mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/domain/mock"
    "github.com/vtuanjsorg/monorepo/apps/iam/internal/modules/user/usecase"
    "go.uber.org/mock/gomock"
)

func TestCommand_AssignRole(t *testing.T) {
    t.Parallel()
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    type testSuite struct {
        sut       *usecase.Command
        mockUsers *mock_user_domain.MockRepository
        mockRoles *mock_role_domain.MockRepository
    }
    newSuite := func(ctrl *gomock.Controller) *testSuite {
        mockUsers := mock_user_domain.NewMockRepository(ctrl)
        mockRoles := mock_role_domain.NewMockRepository(ctrl)
        return &testSuite{
            sut:       usecase.NewCommand(mockUsers, mockRoles),
            mockUsers: mockUsers,
            mockRoles: mockRoles,
        }
    }

    t.Run("return error when user not found", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        // arrange
        s := newSuite(ctrl)
        in := userdomain.AssignRoleInput{UserID: "u1", RoleID: "r1"}
        s.mockUsers.EXPECT().FindByID(ctx, in.UserID).Return(nil, userdomain.ErrNotFound)
        // act
        _, err := s.sut.AssignRole(ctx, in)
        // assert
        assert.ErrorIs(t, err, userdomain.ErrNotFound)
    })

    t.Run("return error when role not found", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        // arrange
        s := newSuite(ctrl)
        in := userdomain.AssignRoleInput{UserID: "u1", RoleID: "r99"}
        s.mockUsers.EXPECT().FindByID(ctx, in.UserID).Return(&userdomain.User{}, nil)
        s.mockRoles.EXPECT().RoleExistsByID(ctx, in.RoleID).Return(false, nil)
        // act
        _, err := s.sut.AssignRole(ctx, in)
        // assert
        assert.ErrorIs(t, err, userdomain.ErrRoleNotFound)
    })

    t.Run("return error when role already assigned", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        // arrange
        s := newSuite(ctrl)
        in := userdomain.AssignRoleInput{UserID: "u1", RoleID: "r1"}
        u := &userdomain.User{Roles: []userdomain.Role{{ID: "r1"}}}
        s.mockUsers.EXPECT().FindByID(ctx, in.UserID).Return(u, nil)
        s.mockRoles.EXPECT().RoleExistsByID(ctx, in.RoleID).Return(true, nil)
        // act
        _, err := s.sut.AssignRole(ctx, in)
        // assert
        assert.ErrorIs(t, err, userdomain.ErrRoleAlreadyAssigned)
    })

    t.Run("return user output when role assigned successfully", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        // arrange
        s := newSuite(ctrl)
        in := userdomain.AssignRoleInput{UserID: "u1", RoleID: "r1"}
        u := &userdomain.User{ID: "u1"}
        s.mockUsers.EXPECT().FindByID(ctx, in.UserID).Return(u, nil)
        s.mockRoles.EXPECT().RoleExistsByID(ctx, in.RoleID).Return(true, nil)
        s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
        // act
        out, err := s.sut.AssignRole(ctx, in)
        // assert
        assert.Nil(t, err)
        assert.NotNil(t, out)
    })
}
```

Rules:
- Always call `t.Parallel()` at the top of every `TestXxx` function.
- Always use `context.WithTimeout` for the test context.
- Each sub-test is independent: create a new `ctrl` and call `newSuite(ctrl)` at the top of every `t.Run` block.
- Always use `// arrange`, `// act`, `// assert` comment sections inside each sub-test.
- Only include mock fields in `testSuite` that the usecase under test actually depends on.
- Use `gomock.Any()` when the exact argument value is not the focus of the test case.

## What to test (minimum coverage checklist)

For each function, cover:
1. Error from every external call (repo, downstream)
2. Nil / not-found returns from repos
3. Early-return / guard conditions (e.g. "already assigned")
4. Happy path — successful create
5. Happy path — successful update
6. Transaction failures (commit/rollback) where applicable

## Assertion style

- Use `assert.Equal(t, expected, actual)` for values.
- Use `assert.ErrorIs(t, err, target)` for sentinel errors.
- Use `assert.Nil` / `assert.NotNil` for pointer/interface presence.
- Use `assert.NotEmpty` for IDs generated inside the function.
- Chain `.Do(func(ctx context.Context, ...) {...})` on a gomock expectation to inspect arguments — keep the inline func focused on the fields that matter for the case.

## Naming

Sub-test names follow the pattern: `"return <result> when <condition>"`.

Examples:
- `"return error when failed to find user by email"`
- `"return error when user is inactive"`
- `"return token pair when login succeeds"`
