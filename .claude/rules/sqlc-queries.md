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

- `:one` → `*T, error`. A plain `SELECT :one` returns `nil, nil` on no rows (never check `pgx.ErrNoRows`). **Exception:** an `INSERT/UPDATE … RETURNING :one` returns **raw `pgx.ErrNoRows`** on zero rows (the custom plugin only rewrites no-rows→nil for `SELECT`s) — so a version-guarded `UPDATE … RETURNING` whose `WHERE` matched nothing must be detected with `errors.Is(err, database.ErrNoRows)`. See **Command-path queries**.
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

A flag-only param (`@has_orders` with no `col = @has_orders`) is a `bool`; `false` skips its block. `ORDER BY` terms can be guarded too (e.g. `id ASC, -- :if @id_asc`).

Canonical: `user/repository/queries/user.sql` (`ListUsers`/`CountUsers` — real `-- :if` filters; both apply the same filters so the count matches the list).

## Soft delete

Never physical `DELETE`. Soft delete sets `deleted_at = now()`. Every read query includes `AND deleted_at IS NULL` — including `Get<Entity>ByID`, which the write path reuses to load before a mutation. The one exception is the `Save<Entity>` upsert: its `DO UPDATE` carries **no `WHERE`** clause, so soft-delete travels in the entity's `deleted_at` field rather than a SQL guard (a write-path mutation sets `deleted_at` on the loaded aggregate and re-saves). See **Command-path queries** below.

## INSERT / UPDATE / RETURNING

- **INSERT**: generate `id` (UUID v7) in the app layer and pass it as a param — no `DEFAULT`/SQL-side id.
- **UPDATE** must: set `updated_at = now()` + `updated_by_id = $n`; `version = version + 1` (optimistic lock); `AND deleted_at IS NULL`; `RETURNING` the same column list as the SELECT.
- **RETURNING**: explicit column list, never `RETURNING *` — must match the SELECT so one mapper handles both.

## Command-path queries (`Get<Entity>ByID` + `Save<Entity>` + `Update<Entity>`)

The write path uses **three** queries, composed by the Go repo (`go-code-style.md` → Write path):
1. `Get<Entity>ByID` (`:one`) — read with `AND deleted_at IS NULL`, reused as the load-before-mutate step (soft-deleted rows aren't loadable for mutation).
2. `Save<Entity>` (`:one`) — `INSERT … ON CONFLICT (id) DO UPDATE`, `version` left to the column `DEFAULT 0`. Used only by `Insert<Entity>` (create).
3. `Update<Entity>` (`:one`) — version-guarded CAS: `WHERE id = $1 AND version = $expected`, `version = version + 1`, covers update **and** soft-delete (`deleted_at` via param). Zero rows → raw `pgx.ErrNoRows` → repo maps to `errs.NewConflictError`.

There is **no** `Get<Entity>ByIDForCmd` query. No `deleted_at IS NULL` guard on `Update<Entity>` — the `version` predicate is the concurrency guard. `RETURNING` columns must match the SELECT across all three so one mapper handles them.

Canonical: `role/repository/queries/role.sql` (`GetRoleByID`/`SaveRole`/`UpdateRole`).

## Pagination

Pair every list with a count: `List<Entities>` (`:many`) + `Count<Entities>` (`:one`). Apply the **same WHERE filters** to both so the count matches the list.
