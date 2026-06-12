---
paths: ["**/*_test.go"]
---

# Go Test Style

## Core rules

- **Same package as the code under test** — `package usecase`, not `usecase_test` (tests need unexported access).
- **Never edit implementation just to pass a test.** No `if testing { return nil }` gaming.
- **When a test fails, decide which side is wrong first.** Read the implementation to learn the intended behavior, then fix the test or the code. If the implementation is wrong, **show a warning** (what it does / what's correct / why) and wait for confirmation before editing — never silently change implementation code.
- One assertion per behavior; no logic branches inside test cases; no duplicate sub-cases.
- **Coverage > 80% per function** (happy, error, nil paths). Add cases until met before considering done.

## Mocks — `go.uber.org/mock/gomock` (not testify/mock)

- New controller per sub-test: `ctrl := gomock.NewController(t)` (auto-`Finish` via cleanup).
- Generated constructors mirror the interface name, e.g. `mock_org_domain.NewMockOrgRepository(ctrl)`.
- Expectations: `s.mockUsers.EXPECT().FindByID(ctx, id).Return(user, nil)`.
- Inspect args by chaining `.Do(func(...){...})`. Use `gomock.Any()` when a value isn't the focus.
- No `AssertExpectations` — `ctrl.Finish()` verifies automatically.

### Mock package locations (IAM)

Generated into `mock/` beside the source. Base path: `github.com/vtuanjsorg/monorepo/apps/{app}/internal/modules/{module}/{layer}/mock`. Import with a disambiguating alias:

| Source | Mock package | Alias |
|---|---|---|
| `<module>/domain/{repository,usecase}.go` | `<module>/domain/mock` | `mock_<module>_domain` |
| `<module>/repository/querier.go` | `<module>/repository/mock` | `mock_<module>_repo` |
| `auth/usecase/abtraction.go` | `auth/usecase/mock` | `mock_auth_usecase` |

`<module>` ∈ user, role, token, organization→`org`, feature_flag, org_config. Mock type names mirror the interface: `UserRepository` → `MockUserRepository` / `NewMockUserRepository`.

## Running tests

```bash
bazel test //apps/<service>/...                                   # all
bazel test //apps/<service>/internal/modules/<module>/usecase/... # one package
just coverage-path ./apps/<service>/internal/modules/<module>/... # coverage report, excludes mock/ and db/, fails if below 80%
```

## File layout

One test file per usecase file (`create_user.go` → `create_user_test.go`). Never aggregate into `command_test.go`.

## Structure

Sub-test-per-case with a `newSuite` factory defined **inline inside the test function**. Pass `*gomock.Controller` in so each sub-test owns its controller. `sut` holds the concrete unexported struct (`*command` / `*query`) — instantiate it directly (same package), setting only the fields this test needs:

```go
func TestCommand_AssignRole(t *testing.T) {
    t.Parallel()
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    type testSuite struct {
        sut       *command
        mockUsers *mock_user_domain.MockUserRepository
        mockRoles *mock_role_domain.MockRoleRepository
    }
    newSuite := func(ctrl *gomock.Controller) *testSuite {
        mockUsers := mock_user_domain.NewMockUserRepository(ctrl)
        mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
        return &testSuite{
            sut:       &command{users: mockUsers, roles: mockRoles}, // db nil — no WithTx in unit tests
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

    t.Run("return user output when role assigned successfully", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        // arrange
        s := newSuite(ctrl)
        in := userdomain.AssignRoleInput{UserID: "u1", RoleID: "r1"}
        s.mockUsers.EXPECT().FindByID(ctx, in.UserID).Return(&userdomain.User{ID: "u1"}, nil)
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
- `t.Parallel()` at the top of every `TestXxx`; `context.WithTimeout` for the test context.
- New `ctrl` + `newSuite(ctrl)` at the top of every `t.Run`.
- `// arrange`, `// act`, `// assert` sections in each sub-test.
- Only the mock fields the usecase depends on go in `testSuite`.
- For query unit tests mocking the `Querier`, pass `gomock.Any()` for the `db` arg (pool is nil):
  `s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(row, nil)`

## Integration tests — seed data

Integration tests run after `just migrate` + `just seed`. Seed rows are inserted **outside** the per-test transaction, so they are visible inside every test and survive the rollback.

**Use seed data instead of inserting your own.** Reference seed IDs and emails directly — do not create rows inline unless the test is specifically exercising the creation path.

Canonical seed identifiers (from `apps/iam-service/sql/seed/001_init.sql`):

| Kind | Examples |
|---|---|
| Users | `alice@vtuan.js`, `bob@vtuan.js`, `internal.admin@vtuan.js` |
| Roles | `role-org-admin`, `role-developer`, `role-org-viewer` |
| Orgs | `org-alpha`, `org-beta`, `org-gamma` |

```go
// good — reference seed data
func (s *UserSuite) TestGetByID_Found() {
    out, err := s.qry.GetByID(s.Ctx, "alice@vtuan.js") // seed user
    s.NoError(err)
    s.Equal("Alice Johnson", out.Name)
}

// bad — inserts its own data for a read test
func (s *UserSuite) TestGetByID_Found() {
    _, _ = s.cmd.RegisterUser(s.Ctx, domain.CreateInput{Email: "alice@example.com", ...})
    out, err := s.qry.GetByID(s.Ctx, ...)
    ...
}
```

Only insert data inline when the test exercises a **write path** (e.g. `TestRegisterUser_Success`, `TestRegisterUser_DuplicateEmail`) — those tests must own their input.

## Coverage checklist (per function)

1. Error from every external call (repo/downstream)  2. Nil/not-found returns  3. Guard/early-return conditions  4. Happy create  5. Happy update  6. Transaction commit/rollback failures (where applicable)

## Assertions & naming

- `assert.Equal` for values; `assert.ErrorIs(t, err, target)` for sentinels; `assert.Nil`/`NotNil` for presence; `assert.NotEmpty` for generated IDs.
- Sub-test names: `"return <result> when <condition>"` — e.g. `"return error when user is inactive"`, `"return token pair when login succeeds"`.
