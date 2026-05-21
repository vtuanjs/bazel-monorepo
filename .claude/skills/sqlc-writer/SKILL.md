---
name: sqlc-writer
description: Write sqlc SQL queries for Eureka v2 module repositories. Paths: internal/eureka/v2/modules/{module}/repository/postgres/queries/ (standard) or dwhqueries/ (DWH). Handles dynamic filter pattern, codegen, Querier injection. TRIGGERS: add sqlc query, write sql query, dynamic filter, optional filter in query, add query to repository, add dwh query, write dwh sql, sqlc queries eureka v2.
---

# sqlc Query Writer

Two variants: **standard** (`queries/`) reads service DB; **DWH** (`dwhqueries/`) reads Data Warehouse.

**Before writing any SQL, read `.claude/rules/sqlc-queries.md`** — it contains the full conventions for query annotations, dynamic filters, codegen, and key behaviors.

## Adding a new query

1. **Check schema** — `internal/eureka/eureka.sql` (standard) or `internal/eureka/dwh.sql` (DWH). Nullable columns → pointer types in models.

2. **Write SQL** — `queries/{table}.sql` or `dwhqueries/{table}.sql`. One file per table.
   ```sql
   -- name: GetSubmissionsBySessionID :many
   SELECT *
   FROM learning_submission
   WHERE session_id = @session_id
     AND student_id = @student_id -- :if @student_id
     AND deleted_at IS NULL
   ORDER BY created_at DESC;
   ```

3. **Run codegen**: `make eureka-gen-sqlc-v2`

## Repository injection

Inject `db.Querier` (interface), not `*db.Queries` (concrete), so mocks work. Pass `ext database.Ext` directly — it satisfies `DBTX`.

```go
type SubmissionPostgres struct{ q db.Querier }

func NewSubmissionPostgres() *SubmissionPostgres { return &SubmissionPostgres{q: db.New()} }

func (r *SubmissionPostgres) ListBySessionID(ctx context.Context, ext database.Ext, sessionID string, studentID *string) ([]*domain.Submission, error) {
    rows, err := r.q.GetSubmissionsBySessionID(ctx, ext, db.GetSubmissionsBySessionIDParams{
        SessionID: sessionID, StudentID: studentID,
    })
    // ...
}
```

## Key behaviors

- **No-rows** — `:one` returns `(nil, nil)`, not `pgx.ErrNoRows` (`emit_err_nil_if_no_rows: true`).
- **SELECT \*** — sqlc expands to explicit columns at codegen; OK to use.
- **Auto-tracing** — OpenTelemetry span per method (`AssessmentQueries.{Method}` / `AssessmentDWHQueries.{Method}`).
- **Mocks** — `make eureka-gen-sqlc-v2` regenerates both `db/` and `dwhdb/` mocks automatically.
