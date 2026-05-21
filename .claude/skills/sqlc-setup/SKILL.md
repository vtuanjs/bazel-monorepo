---
name: sqlc-setup
description: Add module entry to sqlc.yaml or sqlc.dwh.yaml (Eureka v2 codegen). TRIGGERS: add module to sqlc, setup sqlc for module, register module in sqlc, add sqlc entry, setup sqlc.dwh for module, enable sqlc codegen eureka v2 module.
---

<!-- Compressed by semantic-compressor on 2026-05-19 -->
# sqlc Setup

Adds entry to `internal/eureka/v2/sqlc.yaml` (standard) or `sqlc.dwh.yaml` (DWH).

## Context needed

- **Module**: dir under `v2/modules/` (e.g. `assessment`, `learning_time`). Infer or ask.
- **Target**: standard (service DB) or DWH (user says "DWH"/"dwh"). Ask if unclear.

## File paths

| | Standard | DWH |
|---|---|---|
| Config | `internal/eureka/v2/sqlc.yaml` | `internal/eureka/v2/sqlc.dwh.yaml` |
| Queries | `internal/eureka/v2/modules/{module}/repository/postgres/queries/` | `…/dwhqueries/` |
| Out | `modules/{module}/repository/postgres/db` | `…/dwhdb` |
| Mock out | `mock/eureka/v2/modules/{module}/repository/postgres/db` | `…/dwhdb` |
| Mock pkg | `mock_db` | `mock_dwhdb` |
| Schema | `../eureka.sql` | `../dwh.sql` |

## Span name

`{module}` PascalCase + `Queries` (standard) or `DWHQueries` (DWH): `assessment` → `AssessmentQueries`, `learning_time` → `LearningTimeQueries`.

## Entry to append under `sql:`

```yaml
  - engine: "postgresql"
    queries: "modules/{module}/repository/postgres/queries/"
    schema: "../eureka.sql"
    codegen:
      - out: modules/{module}/repository/postgres/db
        plugin: golang
        options:
          emit_tracing:
            import: "github.com/manabie-com/backend/internal/golibs/interceptors"
            code:
              - "ctx, span := interceptors.StartSpan(ctx, \"{SpanPrefix}.{{.MethodName}}\")"
              - "defer span.End()"
          go_generate_mock: "go run github.com/vektra/mockery/v2 --name=Querier --srcpkg=. --output=$PROJECT_ROOT/mock/eureka/v2/modules/{module}/repository/postgres/db --outpkg=mock_db --filename=querier.go"
          package: "db"
          sql_package: "pgx/v4"
          emit_pointers_for_null_types: true
          emit_empty_slices: true
          emit_interface: true
          emit_result_struct_pointers: true
          emit_enum_valid_method: false
          emit_all_enum_values: true
          omit_unused_structs: true
          emit_methods_with_db_argument: true
          query_parameter_limit: 0
          emit_err_nil_if_no_rows: true
          omit_sqlc_version: true
          emit_dynamic_filter: true
```

DWH changes: `queries` → `dwhqueries/`, `schema` → `../dwh.sql`, `out` → `dwhdb`, span → `{SpanPrefix}DWHQueries.{{.MethodName}}`, mock `--output` → `…/dwhdb`, `--outpkg` → `mock_dwhdb`.

## Steps

1. Read config; confirm module not already registered.
2. Append entry under `sql:`.
3. `mkdir -p internal/eureka/v2/modules/{module}/repository/postgres/queries/` (or `dwhqueries/`).
4. Warn: `make eureka-gen-sqlc-v2` fails on empty dir — add ≥1 `.sql` file first (see `sqlc-writer` skill).
