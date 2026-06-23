# refdata

Seeds **global reference data** for iam-service — config keys (and per-org
values), feature flags (and which orgs they're enabled for), roles, and rule
labels/fields/rules — from declarative YAML that ships inside the binary.

```bash
just refdata iam-service   # run after a deploy, like a migration
```

## Scope: initialize data; operational data lives in the UI

refdata is for **initializing** reference data and for keeping its **non-operational**
fields in sync — `name`, `description`, and the existence of an entry. It is the
source of truth for *what exists* (which flags, config keys, roles, labels,
rules), not for *operational state*.

**Operational data is owned by the UI/API and refdata never overwrites it.** That
includes a feature flag's `enabled`/`inverse`, an org's config `value`, a rule's
`condition`/`output`/`priority`/`enabled`/`clauses`, a label's `result_strategy`/
`default_output`. refdata seeds these once on creation; after that, change them in
the UI. Editing them in YAML and re-running has no effect on existing rows.

So: **add/rename/redescribe via refdata; toggle/tune via the UI.**

## Why this exists

Creating this data by hand through the API across `dev / uat / preprod / prod`
is slow and error-prone, and it drifts between environments. `refdata` makes it
**declarative and versioned**: the desired catalogs live in `data/*.yaml`, are
reviewed in git, and are applied on every deploy.

Design choices, and the reasoning:

- **Per-deploy command, not on service start.** It runs once after migrations
  (like goose), so startup stays fast and seeding is an explicit, observable
  step — not something every replica races to do on boot.
- **Separate from `sql/seed` and goose.** goose owns schema (DDL); `sql/seed` is
  local-only throwaway fixtures; `refdata` is real reference data applied in
  every environment. Keeping them apart keeps each one's intent clear.
- **Branch is the environment.** There are no per-env files — the YAML on the
  branch you deploy *is* that environment's desired state. This keeps the diff
  between environments visible in normal code review.
- **Idempotent, and it won't clobber live state.** On re-run only `name` /
  `description` are synced; behavioral fields (a flag's `enabled`, a config's
  `value`, a rule's logic, …) are seeded once and then **owned by the API/UI**.
  An unchanged row is a true no-op (no version/`updated_at` churn). So you can
  re-run on every deploy safely, and an operator's runtime toggle in the UI is
  never overwritten.
- **Orgs by code, not id.** Org ids differ per environment, so YAML references
  orgs by their stable `code`; ids are resolved at run time. A code that doesn't
  exist in the target environment is skipped (logged), not a hard failure — the
  same file works across environments.
- **Validated before it writes.** Field types/options and rule CEL expressions
  are checked using the rule module's own validation, so a bad edit fails the
  command instead of seeding data the engine can't evaluate.

See [`CLAUDE.md`](./CLAUDE.md) for the working details (file layout, conflict
rules, batch inserts, how to add a catalog, tests).

## TBD — authoring from iam-web

Hand-writing YAML (especially rule CEL and clauses) is the rough edge. Planned
flow:

1. A user builds the data in **iam-web** on **local or staging** — creating
   flags / configs / roles / rules through the real UI, and testing they behave.
2. iam-web **exports** the resulting catalogs as `refdata` YAML.
3. The user **overwrites** the corresponding `data/*.yaml` with that export and
   commits it on the target branch.

So the UI becomes the authoring/testing surface and `data/*.yaml` becomes the
reviewed, promoted artifact — you try it in a low environment first, then carry
the exact file forward. The export endpoint/button is not built yet.
