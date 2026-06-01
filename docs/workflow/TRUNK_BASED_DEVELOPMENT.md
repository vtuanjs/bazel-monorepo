# Trunk-Based Development

**Audience:** All engineers.  
**Purpose:** How we work with a single long-lived branch and ship continuously.

---

## 1. Core model

`develop` is the trunk. It is always deployable. Every engineer integrates to it
at least once per day via short-lived branches (lifetime ≤ 1–2 days). There are
no long-lived feature branches.

```
develop  ──●──────●──────●──────●──  (always green, always deployable)
              ↑        ↑        ↑
           feat/a   fix/b   feat/c   (each lives < 2 days)
```

Benefits:
- Merge conflicts are rare because branches are small and short-lived.
- CI always reflects the real state of the product.
- Rollbacks are trivial: the previous SHA is always known-good.

---

## 2. Day-to-day workflow

### Opening a PR

```bash
git checkout -b feat/short-description    # branch off develop
# ... make focused changes ...
git push origin feat/short-description
# open PR → develop
```

Rules:
- One logical unit of work per PR. Not a feature — a *step* toward one.
- Target < 400 lines of change. CI warns if exceeded (soft gate, not a blocker).
- PR title must follow [conventional commits](#5-pr-title-format).
- Rebase on `develop` if the branch is stale; don't merge `develop` in.

### Merging

PRs merge through the **merge queue** (Settings → Branches). The queue:

1. Rebases your branch onto trunk + any PRs ahead of yours.
2. Runs the full CI suite against the combined result.
3. Merges in order, only if green.

This eliminates the "stale green" problem where two PRs both pass CI against the
same base but conflict when merged.

Your branch is deleted automatically after merge.

### Keeping a branch short-lived

If a branch is open more than two days:

- Split it. Ship the parts that are safe to land behind a feature flag.
- If it genuinely can't be split, coordinate with your tech lead.

---

## 3. Incomplete features: feature flags

Code that isn't ready for users must be hidden behind a flag, not held in a
branch. This keeps `develop` deployable even when a feature is partially built.

Pattern:

```go
// Check a flag before executing unfinished behavior.
if cfg.FeatureFlags.NewCheckout {
    return s.newCheckoutFlow(ctx, req)
}
return s.legacyCheckoutFlow(ctx, req)
```

Lifecycle:
1. Land the flag + the incomplete feature (flag defaults to `false`).
2. Enable the flag in staging; iterate.
3. Enable in production when ready; monitor.
4. Remove the flag and the old code path once stable.

Flags are not permanent. Every flag should have a planned removal date.

---

## 4. Breaking changes: expand-contract

Never ship a breaking change in a single PR. Use two steps:

| Step | What ships | Safe? |
|---|---|---|
| Expand | Add the new thing (column, field, endpoint). Old code still works. | Yes |
| Contract | Remove the old thing after all consumers are migrated. | Yes |

### Database

```sql
-- Expand: add nullable column first (old code ignores it)
ALTER TABLE payments ADD COLUMN idempotency_key TEXT;

-- Later, Contract: make it NOT NULL after code always writes it
ALTER TABLE payments ALTER COLUMN idempotency_key SET NOT NULL;
```

Never rename or drop a column in the same PR as the code change that stops using it.

### Proto contracts

```proto
// Expand: add new RPC alongside old
rpc ListPaymentsV2(ListPaymentsV2Request) returns (ListPaymentsV2Response);

// Mark old as deprecated (don't delete yet)
// Deprecated: use ListPaymentsV2. Will be removed after 2026-08-01.
rpc ListPayments(ListPaymentsRequest) returns (ListPaymentsResponse) {
  option deprecated = true;
}
```

`buf breaking` runs in CI and blocks proto regressions. Never edit a released
version — use a new `v2/` directory for breaking changes.

---

## 5. PR title format

PR titles must follow the conventional commit format. `title-lint` enforces this in CI.

```
<type>(<optional scope>): <short description>

feat(payments): add idempotency key to charge endpoint
fix(identity): handle expired token refresh race condition
chore: upgrade bazelisk to 1.26.0
ci: parallelize test jobs
docs: add TBD guide
refactor(api-gateway): extract middleware into shared package
test(payments): add integration test for charge flow
build: update MODULE.bazel for rules_go 0.48
perf(identity): cache token validation result
```

Allowed types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `ci`, `build`, `perf`.

The PR title becomes the squash-merge commit message on `develop`. Write it as
if it will appear in a changelog.

---

## 6. CI pipeline

Every PR and every merge queue entry runs the same pipeline:

```
setup
  ├── test-proto   (only if proto/ changed)
  ├── test-ts      (only if apps/web or libs/ts changed)
  └── test-go      (only if apps/<svc> or libs/go changed)
          ↓
       ci-gate      ← required status check
          ↓
      release       (develop push only — creates Git tag)
          ↓
       deploy       (develop push only — deploys to staging using the tag)
```

### How `ci-gate` works

`ci-gate` always runs. It fails if any upstream job failed or was cancelled.
Skipped jobs (nothing changed in their area) count as OK.

`ci-gate` is the **only required status check** configured in branch protection.
All of the above is enforced automatically.

### Release tags

Every push to `develop` or `hotfixes/**` that passes CI automatically creates a Git tag:

```
YYMMDDHHMMSS.<sha8>    e.g.  260528151200.abc12345
```

Tags are sortable, include the UTC timestamp, and embed the commit SHA.
Container images are tagged with this value (not the raw commit SHA), so you
can trace any image back to an exact release tag.

### Deploying to preprod / prod

Preprod and prod are **never deployed automatically**. To release a tag:

1. Go to **Actions → Deploy from Tag → Run workflow**.
2. Enter the tag (e.g. `v2026.05.26.42`) and choose the environment (`preprod` or `prod`).
3. For `prod`, GitHub Environment protection rules require reviewer approval before the job starts.

To find the right tag, browse the repository's **Tags** page or run:

```bash
git tag --sort=-version:refname | head -10
```

### Affected targets

`setup` uses `scripts/ci/affected-targets.sh` to compute what changed between
`BASE_SHA` and `HEAD`. Each job only runs if something in its area changed.
Global toolchain changes (`MODULE.bazel`, `go.mod`, `mise.toml`, etc.) trigger
a full `//...` run.

For Bazel targets, changed shared libraries (`libs/go/*`) also trigger tests for
every app that imports them, via `bazel query "tests(rdeps(//..., ...))"`  — so
a library change never silently breaks a caller.

---

## 7. Branch protection summary

Configured in **Settings → Branches → develop**:

| Rule | Value |
|---|---|
| Require PR before merging | ✓ |
| Required approving reviews | 1 |
| Dismiss stale reviews on new push | ✓ |
| Required status check | `ci-gate` |
| Merge queue enabled | ✓ |
| Squash merging only | ✓ |
| Auto-delete head branches | ✓ |

Direct pushes to `develop` are rejected. All changes go through a PR.

---

## 8. Hotfixes

Use this flow when a bug is already in preprod or prod and you cannot wait for
the next regular release from `develop`.

### Step 1 — Find the tag currently in prod

Run **Actions → Get Current Release → Run workflow** with `environment = prod`.

The summary shows the tag currently deployed (e.g. `260528151200.abc12345`).
Use that tag in the next step.

### Step 2 — Create the hotfix branch

Run **Actions → Create Hotfix Branch → Run workflow**, entering that tag and selecting `environment = prod`.

This creates `hotfixes/prod/260528151200.abc12345` at that exact commit.

### Step 3 — Cherry-pick the fix

```bash
git fetch origin
git checkout hotfixes/prod/260528151200.abc12345
git checkout -b hotfixes/prod/MY-TICKET
git cherry-pick <fix-commit-sha>    # cherry-pick from develop, not a rewrite
git push origin hotfixes/prod/MY-TICKET
# open PR targeting: hotfixes/prod/260528151200.abc12345
```

Get a review and merge the PR into the hotfix branch.

### Step 4 — CI tags and builds automatically

On merge, `ci.apps` runs. When it passes:
1. `tbd.create_release_tag` creates a new tag (e.g. `260528160000.deadbeef`) pinned to the hotfix commit.
2. `tbd.auto-deploy-hotfix` triggers automatically — for `hotfixes/prod/...` it builds and pushes the images to ECR but does **not** deploy. For `hotfixes/preprod/...` it builds and auto-deploys to preprod.

**To find the new tag**: open **Actions → tbd.create_release_tag** and look at the run triggered by the hotfix branch CI — the summary shows the tag immediately after merge.

### Step 5 — Deploy to prod

Once the build completes, run **Actions → Deploy → Run workflow**:
- `tag = 260528160000.deadbeef`
- `environment = prod`

Environment protection rules require reviewer approval before the deployment proceeds.

### After the incident

Cherry-pick the same fix onto `develop` (or open a normal PR) so it is
included in the next regular release.

---

## 9. What NOT to do

| Anti-pattern | Why it breaks TBD |
|---|---|
| Long-lived `feature/` branch | Accumulates divergence; merge is painful |
| Merging `develop` into a feature branch | Use `git rebase develop` instead |
| Committing unfinished code without a flag | Breaks deployability of trunk |
| Dropping a column in the same PR that stops using it | Breaks the running service |
| PR > 400 lines without justification | Hard to review; likely holds multiple concerns |
| Multiple reviewers required to unblock | Engineering manager should fix ownership |

---

*See also: [TEAM_OPERATIONS.md §5](TEAM_OPERATIONS.md) (PR workflow across teams), [TEAM_OPERATIONS.md §16](TEAM_OPERATIONS.md) (production reference).*
