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
| `<module>/domain/repository.go` | `<module>/domain/mock` | `mock_<module>_domain` |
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

Usecase files are grouped by business flow, not one per operation: reads in `query.go`; writes in one file per flow (`user/usecase`: `registration.go`, `password.go`, `account_status.go`). A small CRUD module may keep all its writes in `command.go`; split a file once it passes ~300 lines or mixes unrelated flows. One test file per usecase file (`password.go` → `password_test.go`); helpers shared across test files go in `helpers_test.go`.

## Structure

Sub-test-per-case with a `newSuite` factory defined **inline inside the test function**, taking `*gomock.Controller`. `sut` holds the concrete struct (`*Command` / `*Query`) — instantiate it directly (same package), setting only the fields this test needs.

**Transport tests** run the handler on the **real usecases** (`NewHandler(usecase.NewCommand(nil, mockRepo, …), usecase.NewQuery(nil, mockQuerier))`), mocking only the repository / sqlc querier / outbox; pass `testutil.StubTxCtx(ctx)` so `WithTx` runs inline. Since every test builds the same suite, `newSuite` lives once at package level in `api_test.go`. Assert the proto mapping and the Connect code (`connect.CodeOf(err)`). Canonical: `user/transport/api_test.go`.

- `t.Parallel()` at the top of every `TestXxx`; `context.WithTimeout` for the test context.
- New `ctrl` + `newSuite(ctrl)` at the top of every `t.Run`; `// arrange`, `// act`, `// assert` sections in each.
- Only the mock fields the usecase depends on go in `testSuite`.
- Query unit tests mocking the `Querier`: pass `gomock.Any()` for the `db` arg (pool is nil).
- **Command that opens its own tx** (holds `db database.Pool`, calls `WithTx`): inject gomock fakes from `libs/go/database/mock` (`mockdatabase.NewMockPool(ctrl)` + `NewMockDBTX(ctrl)`; `EXPECT().Begin(...).Return(mockTx, nil)`, then `Commit`/`Rollback` expectations) — else `WithTx`'s `Begin` on a nil `db` panics. Return errors from `Begin`/`Commit` to drive the failure branches. Unit tests that don't care about the tx can instead pass a ctx that already carries one (`transaction.SetTx` / `testutil.StubTxCtx`) so `WithTx` runs inline. Commands that only call the repo (`RetryUpdate` opens no tx) don't hold `db` — omit it.

Canonical: `role/usecase/*_test.go` (mocked-repo unit tests), `libs/go/transaction/transaction_test.go` + `libs/go/database/mock/types.go` (the `MockPool`/`MockDBTX` tx pattern).

## Integration tests

See `integration_test.md` (fires on `**/integration_test.go`) for seed-data conventions.

## Coverage checklist (per function)

1. Error from every external call (repo/downstream)  2. Nil/not-found returns  3. Guard/early-return conditions  4. Happy create  5. Happy update  6. Transaction commit/rollback failures (where applicable)

## Assertions & naming

- `assert.Equal` for values; `assert.ErrorIs(t, err, target)` for sentinels; `assert.Nil`/`NotNil` for presence; `assert.NotEmpty` for generated IDs.
- Sub-test names: `"return <result> when <condition>"` — e.g. `"return error when user is inactive"`, `"return token pair when login succeeds"`.
