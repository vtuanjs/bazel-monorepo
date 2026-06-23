# Documentation

Pick the section that matches where you are.

---

## New member setup

Just joined the team? Start here.

**[ONBOARDING.md](workflow/ONBOARDING.md)** — environment bootstrap, first-day workflow, daily commands (~2 hours)

---

## One-time setup

Done once when setting up a new environment or onboarding an additional developer.

**[SETUP.md](workflow/SETUP.md)** — SOPS age keypairs, AWS OIDC roles, GitHub Actions secrets

---

## Daily usage

Quick reference:

| Task | Command |
|---|---|
| Start infra | `just deps` |
| Start full stack | `just all-dev` |
| Run a service (hot reload) | `just dev <service>` |
| Run tests | `bazel test //apps/<service>/...` |
| Pre-push check | `just check` |
| Decrypt env | `just decrypt-env <service>` |
| Regenerate BUILD files | `bazel run //:gazelle` |

---

## Reference

**[TRUNK_BASED_DEVELOPMENT.md](workflow/TRUNK_BASED_DEVELOPMENT.md)** — branching model, PR workflow, feature flags, CI pipeline, branch protection

**[TEAM_OPERATIONS.md](workflow/TEAM_OPERATIONS.md)** — multi-team coordination, ownership, ADRs, production reference

**[observable/README.md](observable/README.md)** — local observability stack: metrics (Prometheus), traces (Jaeger), logs (Loki + Alloy), unified in Grafana

**[glossary/iam.md](glossary/iam.md)** — IAM domain vocabulary: identity, auth & tokens, organizations, feature flags, org configs, and the rules engine

---

## SDKs

**[sdk/iam.md](sdk/iam.md)** — read IAM feature flags & org configs from another backend (Go) or the web app (TS) via a shared secret key
