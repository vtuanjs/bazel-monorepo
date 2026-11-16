---
name: sqlc-writer
description: Write sqlc SQL queries for iam-service module repositories. Path: apps/{app}/internal/modules/{module}/repository/queries/{table}.sql. Handles schema lookup, dynamic filter (-- :if @param), codegen via just sqlc, and Querier injection. TRIGGERS: add sqlc query, write sql query, dynamic filter, optional filter in query, add query to repository, sqlc queries iam.
---

# sqlc Query Writer

Writes queries for a module's service DB under `apps/{app}/internal/modules/{module}/repository/queries/`.

**Before writing any SQL, read `.claude/rules/sqlc-queries.md`** — it is the authoritative reference for annotations, the dynamic-filter (`-- :if`) styles, soft-delete, INSERT/UPDATE/RETURNING rules, command-path queries (`Get<Entity>ByID` read reused for writes, the `Save<Entity>` insert, and the version-guarded `Update<Entity>` CAS), and pagination. This skill is only the workflow; do not duplicate those conventions.

If the module is not yet registered in `apps/{app}/sqlc.yaml`, run the **sqlc-setup** skill first.

## Adding a new query

1. **Read the schema** — `apps/{app}/sql/schema.sql`. Verify exact column names, nullability, types (enums/JSONB) before writing params. Nullable columns → pointer types in generated models.

2. **Write SQL** — `apps/{app}/internal/modules/{module}/repository/queries/{table}.sql`. One file per table. Use `@named` params; start filtered `WHERE` with `1 = 1` when using `-- :if` clauses.
   ```sql
   -- name: ListUsers :many
   SELECT id, email, name, created_at, deleted_at, version
   FROM users
   WHERE 1 = 1
     AND email = @email   -- :if @email
     AND deleted_at IS NULL
   ORDER BY created_at DESC;
   ```

3. **Run codegen**: `just sqlc {app}` (e.g. `just sqlc iam-service`) — runs `sqlc generate` + `go generate ./...`, regenerating both `db/` and `mock/`.

4. **Regenerate Bazel targets**: `bazel run //:gazelle` (only if new Go files/imports appeared).

## Repository injection

Generated querier methods take the DB as the **2nd param** (after `ctx`). Use the shared `database` package types — **never** the per-module generated `<module>db.DBTX` alias (they are structurally identical; `database.DB` is the canonical name):

- `database.DB` — minimal `Exec`/`Query`/`QueryRow` interface, satisfied by both `database.Pool` and a transaction. Use it for the `getDB` return and the querier method's 2nd arg. (A write-path repo's field / `NewPostgres` param is `database.Pool` — it needs `Begin`; see go-code-style.md.)
- `database.Pool` — the pool **interface** (`DB` + `Begin` + `Close`); `*pgxpool.Pool` satisfies it. Being an interface lets unit tests inject `testutil.NewMockDB()`.
- `database.DBTX` — the full `pgx.Tx` (only real transactions satisfy it). Use it only where a true transaction value is needed (context-stored tx, test-suite `Tx` field).

```go
type userRepo struct {
    db database.DB
    q  userdb.Querier
}

func NewPostgres(db database.DB) domain.UserRepository {
    return &userRepo{db: db, q: userdb.New()}
}

func (r *userRepo) getDB(ctx context.Context) database.DB {
    if tx := transaction.TxFromCtx(ctx); tx != nil {
        return tx
    }
    return r.db
}

func (r *userRepo) ListByEmail(ctx context.Context, email *string) ([]*domain.User, error) {
    rows, err := r.q.ListUsers(ctx, r.getDB(ctx), userdb.ListUsersParams{Email: email})
    // ... map rows → domain via the named mapper
}
```

## Key behaviors

- **No-rows** — `:one` returns `(nil, nil)`, never `pgx.ErrNoRows` (`emit_err_nil_if_no_rows: true`). Translate missing write-path loads to `errs.NewNotFoundError`. Exception: a non-SELECT `UPDATE … RETURNING` `:one` returns raw `ErrNoRows` when the version guard matches nothing → `errs.NewConcurrentUpdateError` (see go-code-style.md).
- **Auto-tracing** — an OpenTelemetry span is emitted per generated method (`{StructName}.{MethodName}`).
- **Mocks** — `just sqlc {app}` regenerates `repository/mock/querier.go` automatically; inject `Querier` (interface), not `*Queries`.
