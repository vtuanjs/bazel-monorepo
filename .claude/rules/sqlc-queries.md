---
paths: ["**/repository/queries/*.sql"]
---

# sqlc Query Conventions

## Path layout

| What | Path |
|---|---|
| DB schema | `apps/{app}/sql/schema.sql` |
| SQL query files | `apps/{app}/internal/modules/{module}/repository/queries/*.sql` |
| Generated Go code | `apps/{app}/internal/modules/{module}/repository/db/` |
| Generated mocks | `apps/{app}/internal/modules/{module}/repository/mock/querier.go` |
| sqlc config | `apps/{app}/sqlc.yaml` |

Always read the relevant schema files under `sql/schema.sql` first to verify exact table/column names and nullable columns.

## Generated method signature

Every generated querier method takes `db DBTX` as its **second parameter** (after `ctx`):

```go
// generated — do not edit
func (q *Queries) GetOrganizationByID(ctx context.Context, db DBTX, arg GetOrganizationByIDParams) (*Organization, error)
func (q *Queries) ListOrganizations(ctx context.Context, db DBTX, arg ListOrganizationsParams) ([]*Organization, error)
func (q *Queries) InsertOrganization(ctx context.Context, db DBTX, arg InsertOrganizationParams) (*Organization, error)
```

`DBTX` is implemented by both `*pgxpool.Pool` and `pgx.Tx`. Callers always resolve it via `getDB(ctx)` — never pass the pool directly. See `go-code-style.md` → [DB and transaction plumbing] for the full pattern.

## Query annotations

```sql
-- name: MethodName :command
```

- `:one` — returns `*T, error`; returns `nil, nil` on no rows (not an error — never check `pgx.ErrNoRows`)
- `:many` — returns `[]*T, error`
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

## Soft delete

Every query that reads or mutates rows must include `AND deleted_at IS NULL` in the WHERE clause. Soft delete is implemented by setting `deleted_at = now()` — never issue a physical `DELETE`:

```sql
-- name: GetOrganizationByID :one
SELECT ...
FROM organizations
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: SoftDeleteOrganization :one
UPDATE organizations
SET
    deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $2
WHERE id = $1
  AND deleted_at IS NULL
RETURNING ...;
```

## UPDATE conventions

Every `UPDATE` must:
1. Set `updated_at = now()` and `updated_by_id = $n`
2. Increment `version = version + 1` for optimistic locking
3. Include `AND deleted_at IS NULL` in WHERE
4. `RETURNING` all columns (same column list as the corresponding SELECT)

```sql
-- name: UpdateOrganization :one
UPDATE organizations
SET
    name          = $2,
    logo_url      = $3,
    updated_at    = now(),
    updated_by_id = $4,
    version       = version + 1
WHERE id = $1
  AND deleted_at IS NULL
RETURNING
    id, created_at, updated_at, deleted_at, version,
    created_by_id, updated_by_id, name, logo_url, ...;
```

## RETURNING clause

Use an explicit column list in `RETURNING` — never `RETURNING *`. The list must match exactly what the corresponding `SELECT` returns so the same Go mapper can handle both.

## Pagination queries

A list query must always be paired with a count query. Name them `List<Entities>` / `Count<Entities>`:

```sql
-- name: ListOrganizations :many
SELECT ...
FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations WHERE deleted_at IS NULL;
```

Apply the same WHERE filters to both queries so the count matches the list.

## INSERT pattern

Generate `id` (UUID v7) in the application layer, not in SQL. Do not use `DEFAULT` for `id`. Pass it as a parameter so the caller controls the ID:

```sql
-- name: InsertOrganization :one
INSERT INTO organizations (id, created_by_id, name, ...)
VALUES ($1, $2, $3, ...)
RETURNING ...;
```

## Schema-first discipline

Always read `apps/{app}/sql/schema.sql` before writing a query. Verify exact column names, nullable vs non-nullable, and the column type (especially for enums and JSONB) before writing params.

