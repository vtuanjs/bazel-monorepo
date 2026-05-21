---
paths: ["**/repository/queries/*.sql"]
---

# sqlc Query Conventions

## Path layout

| What | Path |
|---|---|
| DB schema | `apps/{app}/sql/migration/*.sql` |
| SQL query files | `apps/{app}/internal/modules/{module}/repository/queries/*.sql` |
| Generated Go code | `apps/{app}/internal/modules/{module}/repository/db/` |
| Generated mocks | `apps/{app}/internal/modules/{module}/repository/mock/querier.go` |
| sqlc config | `apps/{app}/sqlc.yaml` |

Always read the relevant migration files under `sql/migration/` first to verify exact table/column names and nullable columns.

## Query annotations

```sql
-- name: MethodName :command
```

- `:one` — returns `*T, error`; returns `nil, nil` on no rows (not an error — never check `pgx.ErrNoRows`)
- `:many` — returns `[]T, error`
- `:exec` — returns `error`
- `:execresult` — returns `pgconn.CommandTag, error`

## Dynamic filter (optional WHERE clauses)

Use `-- :if @param` to skip a clause when the param is nil/false.

```sql
-- name: ListUsers :many
SELECT id, email, first_name, last_name, status, created_at, updated_at
FROM users
WHERE
    1 = 1
    -- :if @status
    AND status = @status
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;
```

- Always start with `WHERE 1 = 1` so the clause stays valid when all optional filters are skipped.
- `@param_name` maps to a pointer type in the generated `Params` struct.
- Multiple guards on one line: `-- :if @from @to` (skips if **any** param is nil).
- Top-level guard (guards the next line): place `-- :if @param` on its own line before it.

## Codegen

After editing any `.sql` file:

```bash
just sqlc <app>
# e.g. just sqlc iam
```

This runs `sqlc generate` and `go generate ./...` (which regenerates mocks via mockgen).

## Key behaviors

- One file per table is the convention (`queries/user.sql`, not one giant file).

