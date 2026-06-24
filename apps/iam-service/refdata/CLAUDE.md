# CLAUDE.md — refdata

Guidance for Claude Code working in `apps/iam-service/refdata`. Read this before
editing anything here.

## What this is

`refdata` seeds **global reference catalogs** — config keys (+ per-org values),
feature flags (+ org enablement), roles, and rule labels/fields/rules — from
YAML embedded in the binary. It is a **deploy-time command**, run after
migrations like goose; it is **not** part of the running service.

Three distinct mechanisms — don't conflate them:

| | owns | runs |
|---|---|---|
| goose (`sql/migration`) | schema/DDL | `just migrate` |
| `sql/seed` | local-only throwaway fixtures | `just seed` (local) |
| **refdata** | real reference data, every env | `just refdata iam-service` (post-deploy) |

## Run

```bash
just refdata iam-service                 # decrypts env, runs the binary
bazel run //apps/iam-service/cmd/refdata # raw binary (needs DATABASE_URL)
```

Entry point: `cmd/refdata/main.go` → `refdata.Run(ctx, pool)`.

## Data files (`data/*.yaml`, `go:embed`-ed)

One file per area; **environment differences come from the deployed git branch**,
not per-env files. Filename ≠ top-level key in one case (kept for clarity):

| file | top-level key | tables written |
|---|---|---|
| `configs.yaml` | `configs` | `config_keys` (+ `org_configs` via `values`) |
| `feature_flags.yaml` | `feature_flags` | `feature_flags` (+ `feature_flag_orgs` via `org_codes`) |
| `roles.yaml` | `roles` | `roles` |
| `rules.yaml` | `labels` | `rule_labels` (+ nested `fields` → `rule_label_fields`, nested `rules` → `rules`) |

Conflict keys are **stable** — never rename or reuse. They differ by table:
- `config_keys` (`key_id`), `feature_flags`/`roles` (`id`) use a slug `id`
  the YAML controls.
- `rule_labels`, `rule_label_fields` and `rules` are keyed by their **business
  identifier**, not id: the API/UI creates them with app-generated UUID ids the
  YAML can't control, but the business key is stable and uniquely constrained —
  `rule_labels.key`, `rule_label_fields (label_id, key)`, and `rules (label_id,
  name)`. So labels/fields/rules carry **no id** in YAML — the loader mints a
  UUID for new rows (preserved on conflict), and children reference their parent
  label by `key`, resolved to the real `label_id` via a `JOIN rule_labels` at
  insert time. A rule's `name` must be set and unique within its label.

## Conflict rules (idempotency contract)

- **Upsert, name/description only.** `config_keys`, `feature_flags`, `roles`,
  `rule_labels` and `rules` sync only `name`/`description` on re-run; every other
  ("behavioral") column is seeded once on insert and then owned by the API/UI.
  Each `DO UPDATE` is guarded with `... IS DISTINCT FROM EXCLUDED.*` so an
  unchanged row is a true no-op — **no `updated_at`/`version` churn**.
- **Insert-only** (`DO NOTHING`): `org_configs`, `feature_flag_orgs`,
  `rule_label_fields` (no safe display field to sync).
- Nothing is ever **deleted** — removing an entry from YAML does not remove the row.

## Orgs are referenced by code, not id

Org ids are environment-specific runtime data, so YAML uses `org_code`
(`feature_flags.org_codes`, `configs.values[].org_code`, `rules[].org_code`).
All codes are resolved in one query (`GetOrgIDsByCodes`, `code = ANY(...)`). A
code absent in the target environment is **skipped + logged, never an error**.
A rule with no `org_code` is a global rule (`NULL org_id`).

## Batch only — never row-per-row

Every catalog inserts in **one statement** via `jsonb_to_recordset(@rows::jsonb)`:
the loader marshals the whole slice to a JSON array; Postgres expands it
server-side. JSON `null` → SQL `NULL`, nested JSON stays JSONB, so nullable/JSONB
columns need no array typing. Builders live in `refdata.go` (`*Rows()`), sent via
`runBatch` (skips empty slices). When you add a catalog, follow this pattern — do
not loop `Exec` per row.

## Validation (`catalogs.validate`, runs before any write)

Fail fast on hand-editing mistakes:
- unique non-empty ids per catalog; field keys unique per label; rule names
  unique (non-empty) within their label;
- no empty/duplicate `org_code`;
- **field `field_type`/`options`** via `ruledomain.IsValidFieldType` /
  `ruledomain.ValidateFieldOptions` (NUMBER/STRING/BOOL/SELECT; SELECT needs
  `[{value: …}]`);
- **rule condition** — a rule sets exactly one of `condition` (structured
  clauses) or `condition_expr` (raw CEL); setting both is rejected. A structured
  `condition` is validated against the label's fields and compiled to CEL via
  `ruledomain.RuleCondition.ValidateAndCompile` (the same builder the API/UI
  uses), persisting the compiled `condition_expr` plus the structured form as
  `clauses_json`. The resulting condition + `output_expr` are then parse-checked
  by `ruledomain.ValidateExpressions`. All of this is the **single source of
  truth** shared with the rule engine (`rule/usecase` `engine.validate`
  delegates to it) — never re-implement CEL/clause/field validation here; reuse
  `rule/domain`.

## Adding / extending a catalog

1. Add a `jsonb_to_recordset` query to `repository/queries/refdata.sql` with the
   right `ON CONFLICT` (upsert-name/description **or** `DO NOTHING`). Run
   `just sqlc iam-service`.
2. Add the YAML struct (yaml tags) + a `*Row` payload struct (json tags matching
   the recordset columns), a `*Rows()` builder, and a `runBatch` entry in
   `insert()` — respect FK order (parents before children).
3. Add the file to `load()`, extend `validate()`, then `bazel run //:gazelle`.
4. Test (see below).

## Tests — every change

- **Unit** (`refdata_test.go`, no DB, in `bazel test`): `TestEmbeddedCatalogsAreValid`
  loads + validates the real embedded data, so a bad YAML edit fails CI. Add
  validation cases here.
- **Integration** (`refdata_integration_test.go`, `//go:build integration`):
  `go test -tags=integration -run Suite ./apps/iam-service/refdata/...`. Uses the
  per-test tx (`s.Ctx` carries it), so `Run` rolls back — assert via `s.Tx`.

## Don'ts

- Never hand-edit `repository/db/**` or `BUILD.bazel` (generated). After Go
  imports change, `bazel run //:gazelle`; after SQL, `just sqlc iam-service`.
- Don't put runtime/per-instance data here — only global reference data.
- Don't add a `:copyfrom` (no `ON CONFLICT`) or pgx `:batchexec` (needs
  `SendBatch`, absent from `database.DBTX`) — `jsonb_to_recordset` is the pattern.
