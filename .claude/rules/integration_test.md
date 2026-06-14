---
paths: ["**/integration_test.go"]
---

# Integration Test Style

## Seed data over inline creation

Integration tests run after `just migrate` + `just seed`. Seed rows are committed before the per-test transaction begins, so they are visible inside every test and survive the rollback.

**Use seed data instead of inserting your own.** Reference seed IDs and emails directly (see `apps/iam-service/sql/seed/001_init.sql`). Only insert data inline when the test exercises a **write path** (e.g. `TestRegisterUser_Success`) — those tests must own their input.

## Adding new seed data

**Never edit an existing seed file** — seed files are append-only. If a test needs a fixture that doesn't exist yet, create a new numbered file (`002_<description>.sql`) with the same `-- +goose Up` / `-- +goose Down` structure as `001_init.sql`.

## Getting a seed user's ID

When setup requires a user ID, query the pool directly — do not create a new user:

```go
var userID string
s.Require().NoError(s.Pool.QueryRow(s.Ctx, `SELECT id FROM users WHERE email = $1`, "alice@vtuan.js").Scan(&userID))
```

## Validate against the database, not just the return value

For any test that exercises a **write path** (create/update/delete), asserting on the method's return value is not enough — it only proves the in-memory result, not that the row was actually persisted. **Query the table directly to confirm the database state.**

Read through the per-test transaction (`s.Tx`), **not** `s.Pool`. The write happens inside the per-test transaction and is never committed (it's rolled back in teardown); `s.Pool` is a separate connection and would not see the uncommitted row. `s.Tx` observes the write. (This is the inverse of reading *seed* data, which is committed before the transaction begins and so is visible from either.)

```go
// After calling the usecase under test:
res, err := s.UseCase.UpdateFeatureFlag(s.Ctx, input)
s.Require().NoError(err)
s.Equal("new-name", res.Name)

// Then verify the row was actually written — read it back through s.Tx:
var name string
var updatedAt time.Time
s.Require().NoError(s.Tx.QueryRow(s.Ctx,
    `SELECT name, updated_at FROM feature_flags WHERE id = $1`, res.ID,
).Scan(&name, &updatedAt))
s.Equal("new-name", name)
```

Guidelines:
- **Create** — query the new row by its returned ID; assert the persisted columns match the input.
- **Update** — query the row after the call; assert the changed columns hold the new values (and unchanged columns are untouched).
- **Delete** — query for the row and assert it is gone (`pgx.ErrNoRows`) or its soft-delete column is set.
- Read the columns straight from the table rather than going back through the repository, so the assertion is independent of the code under test.
