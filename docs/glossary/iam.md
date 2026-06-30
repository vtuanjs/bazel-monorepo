# IAM Glossary

Domain vocabulary for the `iam-service` (and the `iam-web` admin portal). IAM owns
**authentication, identity, authorization, and a set of decision/config services**
(feature flags, org configs, and the rules engine). Terms are grouped by area; the
owning module is noted so you can jump to the code.

> Convention: string enums are `UPPERCASE`. Soft-deletable aggregates carry
> `created_at/updated_at/deleted_at/version` and follow the optimistic-lock
> write path (`Get` → `Insert` / `RetryUpdate`).

---

## Identity & access

| Term | Meaning | Module |
|---|---|---|
| **User** | A person account: credentials (bcrypt), profile, a single `role`, and boolean state flags (`Activated`, `Locked`, `ChangePassRequired`). Registers, verifies email, logs in. | `user` |
| **Active user** | A derived state, not a stored enum: `IsActive() = Activated && !Locked && not deleted`. The web app renders "Active"/"Pending"/etc. from these flags. | `user` |
| **Role (internal)** | A platform-wide access level, encoded in the JWT as a single `role` string. One of `INTERNAL_ADMIN`, `INTERNAL_VIEWER`, `INTERNAL_OPERATOR`, `USER`. | `role` / `constants` |
| **Role record** | The role aggregate: `name`, `app_id`, `description`. `app_id` buckets the role under an **App** (FK to `apps`, nullable). Read with `RoleFromCtx`; RBAC is enforced via the procedure-rules map and `NewRequireRole`. Roles are reference data — created via seed/refdata, not the admin UI. | `role` |
| **App** | A grouping that roles belong to: `id` + `description` (catalog in the `apps` table). Both internal roles and org roles carry an `app_id` referencing it. Listed via `ListApps`; surfaced in the web app's Apps page. | `organization` |
| **Actor** | The authenticated user performing a write. Read from context (`cserver.UserIDFromCtx`) inside the usecase and stamped onto `created_by_id` / `updated_by_id` — never passed from transport. | cross-cutting |

## Organizations

| Term | Meaning | Module |
|---|---|---|
| **Organization (Org)** | A tenant/customer container. Users join orgs as members. | `organization` |
| **Org Member** | The membership link between a user and an org (a user can belong to many orgs); may be disabled, may be the main contact. | `organization` |
| **Org Role** | A role scoped to one organization (distinct from the platform-wide internal Role). Carried in the JWT as `org_roles[]`; also buckets under an **App** via `app_id`. | `organization` |
| **`org_roles[]` / Org context** | The caller's per-org roles + org id/code, set on context via `cserver.SetOrgContext` and read with `cserver.OrgRolesFromCtx`. RBAC gates (`NewRequireRole`) match against it. | `auth` |

## Authentication & tokens

| Term | Meaning | Module |
|---|---|---|
| **Access token** | Short-lived (15m) HMAC-signed JWT with `sub` (userID), `jti`, `role`, `org_roles[]`, `kind:"ACCESS"`. Sent as `Authorization: Bearer`. Held in memory on the web app. | `auth` |
| **Refresh token** | Long-lived (7d) token set as an **HttpOnly cookie** (`iam_refresh_token`). JS never reads it; only its expiry is mirrored to drive the route guard. Used to mint new access tokens. | `auth` |
| **`jti`** | Unique JWT id. Lets a specific token be stored and revoked (logout). | `auth` / `token` |
| **Token store** | Persistence + revocation of issued JWTs; accessed only by the `auth` usecase. Token-pair issuance always goes through the private `issueTokenPair` helper. | `token` |
| **Secret key (`SecretWeb` / `SecretService`)** | Non-user principals: shared secrets that let the web app or another backend call read-style RPCs (feature flags, org configs, rule evaluation) without a user JWT. | `constants` |
| **Procedure rules** | The `proceduleRules` map in `cmd/api/auth.go` declaring each RPC's access level: `nil` = public, `{}` = any valid JWT, `[]Role{...}` = role-gated. Undeclared procedures return `CodeUnimplemented`. | `cmd/api` |

## Feature flags & configs

| Term | Meaning | Module |
|---|---|---|
| **Feature flag** | A named on/off switch with `enabled` and `inverse`. Targeted to specific orgs via flag↔org links; `IsFeatureEnabled` resolves a flag for a given org. | `feature_flag` |
| **Org config** | A per-organization key→value setting. `config_keys` is the catalog of known keys; `org_configs` holds one org's value for a key. | `org_config` |

## Rules engine

A small decision engine: each **rule label** is a named decision point; its
**rules** are ordered condition→output pairs evaluated against a **facts** map.
Conditions are authored with a typed **builder** (validated server-side and
**compiled to CEL**) or as raw CEL, and run by the CEL engine.

| Term | Meaning | Module |
|---|---|---|
| **Rule Label** | A named decision point (e.g. `shipping_fee`), identified by a stable `key`. Groups an ordered set of rules; holds the `result_strategy` and a `default_output`. The thing you evaluate. | `rule` |
| **Result strategy** | How a label resolves when multiple rules match. Currently `FIRST_MATCH` — return the first matching rule's output by priority order. | `rule` |
| **Default output** | The JSON-able value a label returns when **no** rule matches. | `rule` |
| **Rule Label Field** | A **typed fact** a label exposes to its builder (e.g. `price`, `country`). Has a `key` (the CEL variable name), a `field_type`, optional SELECT `options`, `required`, and `sort_order`. Scoped per-label. | `rule` |
| **Field type** | Constrains valid operators and value shapes: `ORG`, `NUMBER`, `STRING`, `BOOL`, `SELECT`. Source of truth: `domain.OperatorsByType`. | `rule` |
| **Operator** | A comparison token offered for a clause, valid only for certain field types (see table below). Surfaced to the UI by `ListFieldOperators`; enforced server-side on save. | `rule` |
| **Rule** | One entry under a label: a `condition_expr` (CEL bool), an `output_expr` (CEL), a `priority` (lower evaluates first), `enabled`, and an optional `tenant_id`. | `rule` |
| **Clause** | One structured condition from the builder: `{field, op, value}`. A flat list of clauses combined by a single logic operator. | `rule` |
| **Condition (builder vs advanced)** | The rule's condition, authored two ways: **builder** (typed clauses → validated against the label's fields → compiled to CEL) or **advanced** (raw CEL typed directly). Builder clauses are persisted in `clauses_json` so a saved rule re-opens in the builder. | `rule` |
| **Clause logic** | How a condition's clauses combine: `AND` (match all) or `OR` (match any). | `rule` |
| **CEL** | [Common Expression Language](https://github.com/google/cel-spec) — the expression syntax the engine compiles and evaluates. Builder clauses compile to CEL (e.g. `(country == "vn") && (price >= 100)`). | `rule` |
| **Facts** | The JSON object a label is evaluated against. Each top-level key becomes a dynamic CEL variable, so a field's `key` must match a fact key. | `rule` |
| **Tenant scoping** | A rule with empty `tenant_id` is **global** (applies to every tenant); a set `tenant_id` makes it tenant-only. Evaluation loads global rules + the calling tenant's rules. | `rule` |
| **EvaluateLabel** | Runs a label's enabled rules (by priority) against facts and returns the first match's output, else the `default_output`. Callable by internal admins and the web/service secret keys. | `rule` |

### Operators by field type

| Field type | Valid operators | Value input |
|---|---|---|
| `NUMBER` | `=` `!=` `>` `<` `>=` `<=` | number |
| `STRING` | `=` `!=` `contains` `starts_with` `ends_with` `in` | text (list for `in`) |
| `BOOL` | `=` `!=` | true / false |
| `SELECT` | `=` `!=` `in` `not_in` | one of the field's options |
| `ORG` | `=` `!=` `in` `not_in` | org id |

> **Enforced on save:** every submitted clause is validated against its field's
> type, the operator's validity for that type, and (for SELECT) its allowed
> options *before* compiling to CEL — so the typed builder is a guarantee, not
> just UI sugar.

---

## Cross-cutting

| Term | Meaning | Module |
|---|---|---|
| **Transactional outbox** | Pattern for atomic event emission: an `outbox_events` row is inserted **inside** the same DB transaction as the write, then Debezium ships it to Kafka — no dual-write, no lost event. | `event_store` |
| **Processed event** | Idempotency + error tracking for consumed events (upsert keyed by event id). | `event_store` |
| **Audit log** | A record of each request (trace id, url, status, actor, timing) captured by middleware. | `log` |
