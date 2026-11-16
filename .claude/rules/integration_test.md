---
paths: ["**/integration_test.go"]
---

# Integration Test Style

## Always create data inline — never rely on seed

All test fixtures must be inserted inside `SetupTest` or the test method itself, within the per-test transaction. Do **not** reference seed row IDs or names — seed data is a deployment detail, not a test contract.

- **Shared fixtures** (needed by most tests in the suite) → insert in `SetupTest`.
- **Test-specific data** (needed by one test) → insert at the top of that test method.

```go
func (s *FooSuite) SetupTest() {
    s.DBSuite.SetupTest() // always first

    // actor-id is set by DBSuite via SetAuthClaims; insert the FK row here.
    _, err := s.Tx.Exec(s.Ctx,
        `INSERT INTO users (id, email, password, name, activated)
         VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
         ON CONFLICT (id) DO NOTHING`,
    )
    s.Require().NoError(err)

    // Insert all fixtures the suite's tests share.
    s.orgID = "org-integ-1"
    _, err = s.Tx.Exec(s.Ctx,
        `INSERT INTO organizations (id, code, name, owner_id, created_by_id) VALUES ($1, 'INTEGTEST', 'Integ Test Org', 'actor-id', 'actor-id')`,
        s.orgID,
    )
    s.Require().NoError(err)

    repo := foorepo.NewPostgres(s.Pool)
    s.cmd = NewCommand(s.Pool, repo)
    s.qry = NewQuery(s.Pool, <module>db.New())
}
```

Every inserted row is rolled back at the end of the test — the suite is clean for the next case.

## Validate against the database, not just the return value

For any **write path** (create/update/delete), asserting on the method's return value is not enough — it only proves the in-memory result. **Query the table directly via `s.Tx` to confirm the row was persisted.**

```go
res, err := s.cmd.UpdateFoo(s.Ctx, input)
s.Require().NoError(err)
s.Equal("new-name", res.Name)

// Verify the row was actually written — read it back through s.Tx:
var name string
s.Require().NoError(s.Tx.QueryRow(s.Ctx,
    `SELECT name FROM foos WHERE id = $1`, res.ID,
).Scan(&name))
s.Equal("new-name", name)
```

Always read through `s.Tx` (not `s.Pool`) — the write is uncommitted and invisible to other connections.

Guidelines:
- **Create** — query the new row by its returned ID; assert the persisted columns match the input.
- **Update** — query the row after the call; assert changed columns hold new values.
- **Delete** — query for the row and assert the soft-delete column is set (`deleted_at IS NOT NULL`).
