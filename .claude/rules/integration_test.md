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
