# Team Operations Guide

**Audience:** Tech leads, engineering managers, and engineers working across team boundaries.
**Purpose:** How multiple teams coexist in one monorepo with clear ownership and minimal friction.

---

## 1. Operating principles

1. **Open code, clear ownership.** Anyone can read or edit any code. Owning teams approve merges.
2. **Contracts over coordination.** Cross-team communication via stable APIs (proto) or stable libraries.
3. **Platform team enables, doesn't gate.** Their job is removing themselves from the critical path.
4. **Decisions documented.** ADRs for cross-cutting choices; runbooks for operational knowledge.
5. **Self-service everything.** New service, new env var, new dependency — engineers should be able to do it without approval theater.

---

## 2. Team structure

Each team has:

- **A handle** — `@vtuanjsorg/payments`, `@vtuanjsorg/identity`, etc. — that maps to a GitHub team.
- **Owned directories** — declared in `.github/CODEOWNERS`.
- **A runbook** — `docs/teams/<team>.md`.
- **A communication channel** — Slack or equivalent.
- **A tech lead** — accountable for cross-team coordination.

### Current teams

| Team | Handle | Domain |
|---|---|---|
| Payments | `@vtuanjsorg/payments` | Payments processing |
| Identity | `@vtuanjsorg/identity` | Authentication, authorization, users |
| Frontend | `@vtuanjsorg/frontend` | Web apps, UI components, frontend infrastructure |
| Platform | `@vtuanjsorg/platform` | Build system, CI, shared libraries, infrastructure, deployment |

---

## 3. Ownership via CODEOWNERS

`.github/CODEOWNERS` is the single source of truth. PRs auto-route based on changed paths. See [architecture.md §9.1](architecture.md) for the full CODEOWNERS file.

Rules:

- Every path has at least one owning team (default: `@vtuanjsorg/platform`).
- Shared paths (proto, infra services) have multiple owners; either can approve.
- Changes to platform-controlled paths (CI, MODULE.bazel, etc.) require platform team approval.
- Updates to CODEOWNERS itself require platform team approval.

Branch protection enforces:

- Code owner approval required.
- All status checks pass.
- No force-pushes to main.
- Linear history (squash merges).

---

## 4. Cross-team contracts

The unit of cross-team communication is a **contract**. Two kinds:

### 4.1 Proto contracts (runtime APIs)

Used when one team's service calls another team's service.

- Defined in `proto/<domain>/v1/`.
- Versioned via directory (`v1`, `v2`).
- `buf_breaking_test` runs in CI; cannot be bypassed.
- Owning team handles: producer team + frontend team (since FE consumes APIs).
- Breaking changes require new version directory + migration plan.

### 4.2 Library contracts (in-process APIs)

Used when one team produces a library other teams consume directly.

| Library | Owner | Consumers |
|---|---|---|
| `libs/go/auth` | `@vtuanjsorg/identity` | All Go services needing token validation |
| `libs/go/telemetry` | `@vtuanjsorg/platform` | All Go services |
| `libs/go/database` | `@vtuanjsorg/platform` | All Go services |
| `libs/ts/ui` | `@vtuanjsorg/frontend` | All TS apps |

Each library's `README.md` declares its stability commitment:

```markdown
## Stability

This library follows semver-like discipline:
- Patch (bug fixes): no migration needed.
- Minor (additive): no migration needed.
- Major (breaking): requires coordination with consumers; provides migration guide.
```

Owning team is responsible for:

- Maintaining the API.
- Reviewing PRs to the library.
- Writing migration guides for breaking changes.
- Communicating changes to consumers.

---

## 5. PR workflow

### 5.1 Standard PRs (single-team scope)

1. Engineer opens PR against their team's directory.
2. CODEOWNERS routes to the team.
3. Team member reviews and approves.
4. CI passes.
5. Squash-merge to main.

### 5.2 Cross-team PRs

When changes span team boundaries:

1. Engineer opens PR; CODEOWNERS routes to all relevant teams.
2. Each team reviews their portion.
3. PR description should explain the cross-team intent.
4. All required teams approve.
5. Tech leads or platform team mediates if conflicts arise.

### 5.3 Proto contract changes

Proto changes deserve special care because they're contracts.

- **Additive changes** (new fields, new methods): low risk, single PR.
- **Breaking changes**: require new version directory + migration plan.
- **Deprecations**: mark as deprecated in proto; don't delete until consumers have migrated.

```proto
// Deprecated: use ListPaymentsV2 instead. Will be removed after 2026-08-01.
rpc ListPayments(ListPaymentsRequest) returns (ListPaymentsResponse) {
  option deprecated = true;
}
```

Tag affected consumer teams in the PR description.

### 5.4 Shared library changes

- Patch/minor changes: standard PR review.
- Breaking changes: requires ADR + migration guide + coordinated rollout.

---

## 6. Architecture Decision Records (ADRs)

ADRs document significant decisions for future context.

### When to write one

- Choosing or replacing a major dependency (build system, IaC tool, framework).
- Cross-cutting architectural patterns (event sourcing, async messaging).
- Breaking API contracts that affect multiple teams.
- Operational changes affecting how teams work (deploy strategy, branching model).

### When NOT to write one

- Single-team implementation choices.
- Refactors within a service.
- Library upgrades without API impact.

### Format

`docs/adr/NNNN-slug.md`:

```markdown
# ADR-0042: Adopt Bazel as Build System

## Status
Accepted (2026-05-01)

## Context
We have a polyglot monorepo with Go and TS. We need a build system that...

## Decision
We will use Bazel with bzlmod, plus rules_go, rules_oci, and aspect_rules_js.

## Consequences
- Engineers learn Bazel; ramp-up is 1–2 weeks.
- BUILD files maintained by gazelle for Go.
- File-level affected detection enables fast CI and deploys.

## Alternatives considered
- Turborepo: rejected due to weak polyglot dependency tracking.
- Nx: rejected due to feature overlap with Turbo at our scale.

## Related ADRs
- ADR-0040: Polyglot monorepo strategy
```

### Process

1. Engineer drafts ADR in a PR.
2. Tags relevant tech leads and platform team.
3. Discussion in PR comments.
4. Status updated to `Accepted` or `Rejected` after decision.
5. Merged to `docs/adr/`.

---

## 7. Tech lead sync

Weekly or biweekly meeting between team tech leads. Standing agenda:

- **Cross-team blockers** — what's stuck waiting on another team?
- **Upcoming changes** — proto versions, library upgrades, infra changes.
- **ADRs in flight** — discuss before merging.
- **Pain points** — what's slowing teams down?

Goal: surface coordination needs early. Not for status updates (those go in async written form).

---

## 8. Platform team responsibilities

The platform team owns the build system, CI/CD, infrastructure, shared libraries (`telemetry`, `database`), API gateway, and tooling. See [architecture.md §9.3](architecture.md) for the summary.

The platform team does NOT own:

- Product features.
- Per-service deployment configuration (templates yes, instances no).
- Individual team conventions.
- Day-to-day code review for product code.

### Anti-pattern: platform team as bottleneck

If product teams can't ship without platform team approval, the platform team has failed. Symptoms:

- Long PR queues waiting for platform review.
- Product teams building shadow tooling because platform tools are too slow.
- Platform team always firefighting, never building.

Fixes:

- More self-service. Tools, generators, templates.
- Clearer conventions. Reduce decisions that need approval.
- More owners on platform-controlled paths.
- Pair platform engineers with product teams for high-leverage work.

---

## 9. Adding a new team

When a new team forms (e.g., for a new domain):

1. Create the GitHub team handle: `@vtuanjsorg/<team>`.
2. Update CODEOWNERS with their owned paths.
3. Create their runbook: `docs/teams/<team>.md`.
4. Add their services to `docker-compose.yml` with team profiles.
5. Add Justfile recipes for their dev workflow.
6. Add Slack/comms channel.
7. Onboard team members per `ONBOARDING.md`.

Document all of the above in an ADR.

---

## 10. Adding a new service to a team

Owning team can self-serve:

1. Create `apps/<service>/` following the template in `architecture.md` §5.
2. Run `bazel run //:gazelle`.
3. Add `oci_image`, `oci_load`, `oci_push` targets.
4. Add to `local/docker-compose.yml` (team profile).
5. Add Helm values in `deployments/helm/values/kind/<service>/` and `deployments/helm/values/develop/<service>/`.
6. Update CODEOWNERS to claim the new directory.
7. Open PR; team reviews; merge.

No platform team approval required (CODEOWNERS doesn't gate this since it's within the team's already-owned area).

---

## 11. Removing a service

Deprecation is more delicate than addition.

1. Announce intent in tech-leads channel and via ADR.
2. Identify consumers (proto, library imports).
3. Migrate consumers off.
4. Mark service as deprecated; deploy with read-only mode if applicable.
5. After agreed sunset date, remove the code, infra, and CI references.
6. Document the removal in `docs/adr/`.

---

## 12. Incident response

When something breaks in production:

- Owning team is on call for their services.
- Platform team is on call for build system, CI, deploy infrastructure, shared libraries.
- Cross-team incidents (e.g., proto contract violation) coordinate via the incident channel.

Post-incident:

- Owning team writes a postmortem in `docs/incidents/`.
- Action items tracked.
- ADR if architectural changes result.

---

## 13. Onboarding new engineers

Each team is responsible for onboarding their new hires:

1. New engineer follows `ONBOARDING.md` for environment setup.
2. Team tech lead does a 1:1 walkthrough of `docs/teams/<team>.md`.
3. New engineer pairs with a teammate on a real task in week 1.
4. New engineer ships a small change end-to-end by end of week 1.
5. Tech lead checks in at end of week 2 to address gaps.

Platform team is responsible for keeping `ONBOARDING.md` accurate.

---

## 14. Healthy team boundary signals

Signs the multi-team setup is working:

- Teams ship independently most days.
- Cross-team PRs are infrequent and focused.
- Proto changes follow versioning discipline.
- Platform team has bandwidth for proactive work.
- Engineers know which team owns what.
- Onboarding takes hours, not days.

Signs it's not working:

- Single PRs spanning many team directories.
- Frequent platform team reviews on routine work.
- Proto breaks shipping silently.
- Engineers afraid to touch other teams' code.
- Different teams' services have wildly inconsistent patterns.
- "It works on my machine" stories.

Address the negative signals fast. They compound.

---

## 15. Escalation

| Issue | Who to involve |
|---|---|
| Stuck on cross-team review | Tech lead of the other team |
| Disagreement on a contract design | Tech lead sync; ADR |
| Platform tooling broken | Platform team via `#platform-help` |
| Architecture question with no clear precedent | Tech lead sync; ADR |
| Performance / scale issue affecting multiple teams | Platform + relevant team tech leads |
| Repeated friction points | Engineering manager + platform lead |

---

## 16. Production Reference

### Services

| Service | HTTP port | Metrics port |
|---|---|---|
| `api-gateway` | 8080 | 9090 |
| `identity` | 8081 | 9091 |
| `payments` | 8082 | 9092 |

All services expose `GET /healthz` (K8s liveness/readiness probes) and `GET /metrics` (Prometheus).

### Manual deploy and rollback

```bash
# Build and push image
bazel run //apps/payments:push -- --tag=<sha>

# Deploy (runs migrations + rollout, --atomic auto-rollbacks on failure)
ENV=prod ./scripts/deploy-service.sh payments <sha> prod

# Roll back to previous Helm revision
just helm-rollback develop payments
```

### Database migrations (expand-contract)

Migrations must be backwards-compatible with the currently running service:
- **Expand**: add nullable columns, new tables, new indexes — always safe.
- **Contract**: remove or rename columns only *after* all code references are removed and deployed.

Never rename or drop a column in the same PR as the code change that stops using it.

For destructive operations (DROP TABLE, DROP COLUMN): require `@vtuanjsorg/platform` review, staging deploy first, and a manual approval gate in CI before production.

### Secrets injection (K8s)

At deploy time, `.env.enc` is decrypted and stored as a K8s Secret. Pods read all vars via `envFrom: secretRef`. The age private key is never stored in the cluster.

```bash
just helm-secret kind payments     # apply manually to kind cluster
```

---

*This is a living document. Teams should propose changes via PR. Major changes require tech lead sync agreement.*
