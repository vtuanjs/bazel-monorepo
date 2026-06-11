---
name: sqlc-setup
description: Add module entry to apps/{app}/sqlc.yaml for this monorepo's Go services. TRIGGERS: add module to sqlc, setup sqlc for module, register module in sqlc, add sqlc entry, enable sqlc codegen for module.
---

# sqlc Setup

Adds an entry to `apps/{app}/sqlc.yaml` for a new module.

## Context needed

- **App**: which app under `apps/` (e.g. `iam`). Infer from context or ask.
- **Module**: dir under `internal/modules/` (e.g. `user`, `role`). Infer or ask.

## File paths

| | Path |
|---|---|
| Config | `apps/{app}/sqlc.yaml` |
| Queries | `apps/{app}/internal/modules/{module}/repository/queries/` |
| Out | `apps/{app}/internal/modules/{module}/repository/db` |
| Mock out | `apps/{app}/internal/modules/{module}/repository/mock/` |
| Schema | `sql/migration` (relative inside config) |

## Entry to append under `sql:`

```yaml
  - schema: sql/migration
    queries: internal/modules/{module}/repository/queries
    engine: postgresql
    codegen:
      - out: internal/modules/{module}/repository/db
        plugin: golang
        options:
          package: db
          sql_package: "pgx/v5"
          emit_pointers_for_null_types: true
          emit_empty_slices: false
          emit_interface: true
          emit_result_struct_pointers: true
          emit_enum_valid_method: false
          emit_all_enum_values: true
          omit_unused_structs: true
          query_parameter_limit: 0
          emit_err_nil_if_no_rows: true
          emit_tracing:
            import: "github.com/vtuanjsorg/monorepo/libs/go/tracing"
            package: "tracing"
            code:
              - "ctx, span := tracing.StartTracing(ctx, \"{{.StructName}}.{{.MethodName}}\")"
              - "defer span.End()"
          go_generate_mock: "mockgen -source=$GOFILE -destination=../mock/$GOFILE -package=mock"
          omit_sqlc_version: true
          emit_dynamic_filter: true
          disable_result_slice_pointers: true
```

## Steps

1. Read `apps/{app}/sqlc.yaml`; confirm module not already registered.
2. Append entry under `sql:`.
3. `mkdir -p apps/{app}/internal/modules/{module}/repository/queries/` — warn: codegen fails on empty dir; add ≥1 `.sql` file first (see `sqlc-writer` skill).
4. After adding SQL queries, regenerate: `just sqlc {app}` (runs `sqlc generate && go generate ./...` inside the app dir).
5. Regenerate Bazel targets: `bazel run //:gazelle -- update apps/{app}`.
