# Coding Agent Bundle

This bundle contains everything needed to bootstrap the polyglot monorepo using a coding agent (Claude Code, Cursor, Devin, etc.).

## Contents

| File | Purpose | Where it goes |
|---|---|---|
| `IMPLEMENTATION_PLAN.md` | Phase-by-phase plan for the agent | You paste sections to the agent |
| `architecture.md` | Authoritative architecture spec | Becomes `docs/architecture.md` in the repo |
| `ONBOARDING.md` | New engineer setup guide | Becomes `docs/ONBOARDING.md` |
| `LOCAL_DEVELOPMENT.md` | Daily development patterns | Becomes `docs/LOCAL_DEVELOPMENT.md` |
| `TEAM_OPERATIONS.md` | Multi-team coordination | Becomes `docs/TEAM_OPERATIONS.md` |

## How to use

1. **Open the implementation plan** (`IMPLEMENTATION_PLAN.md`). Read it once before starting.

2. **Fill in the pre-flight decisions** at the top (`{org}`, `{registry}`, team names, versions, etc.). These are the variables the agent uses throughout.

3. **Start a session with your coding agent.** Attach all five documents in this bundle.

4. **Paste the master prompt** from `IMPLEMENTATION_PLAN.md` ("Master prompt — paste this first" section). The agent will confirm understanding.

5. **Paste Phase 1.** Wait for the agent to complete and report.

6. **Run the verification commands yourself.** Don't trust the agent's claim that something works without seeing the output.

7. **Approve and proceed to Phase 2.** Repeat through Phase 9.

## Why phase-by-phase

Coding agents are excellent at executing well-scoped tasks but degrade when juggling multi-step plans without checkpoints. Phase gates:

- Catch errors before they cascade.
- Let you verify Bazel rule versions and patterns are correct early.
- Let you pause for cloud-specific setup (AWS IAM, CI secrets) without blocking the agent.

## Critical gotchas to watch for

The agent will likely make these mistakes; review carefully:

1. **WORKSPACE vs MODULE.bazel.** Bzlmod is required. If the agent generates `WORKSPACE`, reject and re-prompt.

2. **rules_docker vs rules_oci.** Use `rules_oci`. The older `rules_docker` is deprecated.

3. **Old TS rules.** Use `aspect_rules_js` and `aspect_rules_ts`. Reject `rules_nodejs`.

4. **Committing generated Go proto.** Should never be committed. Generated TS proto IS committed.

5. **Forgetting `bazel run //:gazelle`** after Go imports change. Symptom: BUILD files don't reflect new dependencies.

6. **Hard-coding deploy logic in BUILD files or Terraform.** Deploy logic lives in CI scripts only.

7. **Auto-migrate in production.** Architecture says K8s Job before rollout, not auto-migrate on app startup. Auto-migrate is local-only.

## When to pause and not let the agent proceed

- **Phase 6** requires AWS S3 bucket and DynamoDB table for Terraform state. Create these manually before the agent attempts `terraform init`.

- **Phase 7** requires CI secrets (DEPLOY_ROLE, REGISTRY_TOKEN, KUBECONFIG, etc.). Configure in GitHub repo settings before merging the workflow.

- **Anything cloud-specific** (IAM roles, VPC, K8s cluster setup). The agent can produce templates; you fill in real values.

- **If verification fails.** Don't move to the next phase. Diagnose and fix first.

## Estimated timeline

| Phase | Agent time | Your review | Cloud setup |
|---|---|---|---|
| 1: Foundation | 1–2 hours | 30 min | None |
| 2: Go service | 2–3 hours | 30 min | None |
| 3: TS app | 2–3 hours | 30 min | None |
| 4: Proto | 3–4 hours | 1 hour | None |
| 5: Migrations | 2–3 hours | 30 min | None |
| 6: Terraform | 2–3 hours | 1 hour | 2–4 hours (AWS IAM, S3, etc.) |
| 7: CI/CD | 3–4 hours | 1 hour | 1–2 hours (secrets, OIDC) |
| 8: Multi-team | 4–6 hours | 1 hour | None |
| 9: Documentation | 2–3 hours | 1 hour | None |

Total: ~3–5 working days of agent work, ~1 working day of review, plus 4–6 hours of cloud setup.

## After bootstrap

The platform is the start, not the goal. The first real product feature flowing through the platform reveals what's awkward. Fix the platform; don't tolerate friction. After 2–3 real features, the platform stabilizes.

---

*Questions or stuck? The architecture document references known design tradeoffs. The TEAM_OPERATIONS document covers cross-team friction patterns. Most issues fall into those categories.*
