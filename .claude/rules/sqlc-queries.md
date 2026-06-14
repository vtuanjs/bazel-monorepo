---
paths: ["**/repository/queries/*.sql"]
---

# sqlc Query Conventions

## Paths

| What | Path |
|---|---|
| DB schema | `apps/{app}/sql/schema.sql` |
| Query files | `apps/{app}/internal/modules/{module}/repository/queries/*.sql` |
| Generated Go | `apps/{app}/internal/modules/{module}/repository/db/` |
| Generated mocks | `apps/{app}/internal/modules/{module}/repository/mock/querier.go` |
| sqlc config | `apps/{app}/sqlc.yaml` |

**Always read `apps/{app}/sql/schema.sql` first** to verify exact column names, nullability, and types (esp. enums/JSONB) before writing params. One file per table (`queries/user.sql`).

## Codegen

After editing any `.sql`: `just sqlc <app>` (e.g. `just sqlc iam-service`). Runs `sqlc generate` + `go generate ./...` (regenerates mocks).

## Method signature & annotations

Every generated method takes `db DBTX` as the **2nd param** (after `ctx`); callers resolve it via `getDB(ctx)`, never pass the pool directly (see `go-code-style.md` → DB plumbing).

```go
func (q *Queries) GetOrganizationByID(ctx context.Context, db DBTX, arg GetOrganizationByIDParams) (*Organization, error)
```

- `:one` → `*T, error`; returns `nil, nil` on no rows (never check `pgx.ErrNoRows`).
- `:many` → `[]*T, error`  ·  `:exec` → `error`  ·  `:execresult` → `pgconn.CommandTag, error`

## Dynamic filter (optional clauses)

`-- :if @param` conditionally includes SQL based on a param. Each `@param` becomes a pointer (or `bool`) in the `Params` struct; nil/`false` skips its clause. Always start `WHERE` with `1 = 1` so it stays valid when every optional clause is skipped. The query is compiled once and re-built per call (`dynCompile`/`Build`).

### Five styles

| Style | Syntax | Behaviour |
|---|---|---|
| Inline | `AND col = @p -- :if @p` | Skip **this line** if `@p` is nil/false |
| Inline (multi-param) | `AND col = @p -- :if @a @b` | Skip this line if **any** listed param is nil/false |
| Top-level | `-- :if @p` on its own line | Skip the **next line** if `@p` is nil/false |
| Top-level block | `-- :if @flag` then `AND EXISTS (` on the next line | If the guarded line opens a `(`, skip the **whole block** through the matching `)` |
| Inline block | `AND EXISTS ( -- :if @flag` | Skip the **entire parenthesized block** through the matching `)` if `@flag` is nil/false |

A flag-only param (`@has_orders` with no `col = @has_orders`) is a `bool`; `false` skips its block.

```sql
-- name: SearchUsers :many
SELECT * FROM users
WHERE
  1 = 1
  AND email = @email                       -- :if @email       (inline)
  -- :if @phone                                                 (top-level: guards next line)
  AND phone = @phone
  AND EXISTS (                              -- :if @has_orders  (inline block: skips to matching ')')
    SELECT 1 FROM orders
    WHERE orders.user_id = users.id
      AND orders.created_at >= @orders_since -- :if @orders_since
  )
ORDER BY id ASC;
```

Generates:

```go
type SearchUsersParams struct {
    Email       *string    // nil → clause skipped
    Phone       *string    // nil → clause skipped
    OrdersSince *time.Time // nil → clause skipped
    HasOrders   bool       // false → EXISTS block skipped
}
```

`ORDER BY` terms can be guarded too (e.g. `id ASC, -- :if @id_asc`).

## Soft delete

Never physical `DELETE`. Soft delete sets `deleted_at = now()`. Every read query includes `AND deleted_at IS NULL` — including `Get<Entity>ByID`, which the write path reuses to load before a mutation. The one exception is the `Save<Entity>` upsert: its `DO UPDATE` carries **no `WHERE`** clause, so soft-delete travels in the entity's `deleted_at` field rather than a SQL guard (a write-path mutation sets `deleted_at` on the loaded aggregate and re-saves). See **Command-path queries** below.

## INSERT / UPDATE / RETURNING

- **INSERT**: generate `id` (UUID v7) in the app layer and pass it as a param — no `DEFAULT`/SQL-side id.
- **UPDATE** must: set `updated_at = now()` + `updated_by_id = $n`; `version = version + 1` (optimistic lock); `AND deleted_at IS NULL`; `RETURNING` the same column list as the SELECT.
- **RETURNING**: explicit column list, never `RETURNING *` — must match the SELECT so one mapper handles both.

```sql
-- name: UpdateOrganization :one
UPDATE organizations
SET name = $2, logo_url = $3, updated_at = now(), updated_by_id = $4, version = version + 1
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id, name, logo_url;
```

## Command-path queries (`Get<Entity>ByID` + `Save<Entity>`)

The write path needs just **two** SQL queries: the standard `Get<Entity>ByID` read (reused as the load-before-mutate step) plus one `Save<Entity>` upsert. The Go repo composes them — `Insert<Entity>` and `RetryUpdate<Entity>` both call `Save<Entity>`; `RetryUpdate` loads via `Get<Entity>ByID` first and enforces an optimistic-lock version check. Go-side naming and usage are in `go-code-style.md`. There is **no** `Get<Entity>ByIDForCmd` query in this pattern.

**`Get<Entity>ByID` (`:one`)** — the same read query used by the read path; includes `AND deleted_at IS NULL`. Because of the soft-delete guard, soft-deleted rows cannot be loaded for mutation (no restore-via-update; add a dedicated query if a module needs restore):
```sql
-- name: GetRoleByID :one
SELECT id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;
```

**`Save<Entity>` (`:one`)** — `INSERT … ON CONFLICT (id) DO UPDATE` with **no `WHERE`** on the `DO UPDATE`, and `version = <table>.version + 1`. Writes the full entity (including `deleted_at`), so one query covers create, update, and soft-delete (set `deleted_at`):
```sql
-- name: SaveRole :one
INSERT INTO roles (id, name, "group", description, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    "group"       = EXCLUDED."group",
    description   = EXCLUDED.description,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = roles.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;
```

- No `WHERE` on the `DO UPDATE`, and no `version`-match guard there — the upsert is unconditional so it can serve both `Insert` and `RetryUpdate`. The optimistic-lock check is done in Go *after* the save: the repo compares the returned `version` against the loaded `version + 1` and returns `errs.NewConflictError` on mismatch (which `transaction.WithTx` retries). Unlike the plain **UPDATE** above (which carries `WHERE … AND deleted_at IS NULL`), the upsert has no such guard.
- The upsert always INSERTs or UPDATEs, so `RETURNING` always yields a row.

## Pagination

Pair every list with a count: `List<Entities>` (`:many`) + `Count<Entities>` (`:one`). Apply the **same WHERE filters** to both so the count matches the list.
