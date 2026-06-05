# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## PR requirements

- **Title must follow Conventional Commits**: `feat|fix|chore|docs|refactor|test|ci|build|perf: <description>` — enforced by `tiered.pre_merge`.
- **Fork PRs** require an `Ok to test` label to trigger CI.

## CI pipeline (`tiered.pre_merge`)

Runs on every PR targeting `develop` / `hotfixes/**`.

The `affected-targets` action diffs changed files and builds a minimal Bazel test target set — unchanged packages are cache-hits. Changes to `MODULE.bazel`, `go.mod`, `go.sum`, `pnpm-lock.yaml`, or `.bazelversion` trigger a full `//...` run.

- **proto/**: lint + breaking-change check against `develop`, verifies committed TS stubs are up-to-date.
- **apps/web, libs/ts/**: TypeScript typecheck via pnpm.
- **apps/, libs/go/**: Bazel test for affected subtrees; a `libs/go/` change also retests all app reverse-dependencies.
- **`ci-gate`** is the required status check — passes even when individual jobs are skipped.

## Release & deployment flow

```
push to develop / hotfixes/**
  └─ tbd.release-pipeline: creates tag  YYMMDDHHMMSS.SHA8
       └─ tbd.build: CI gate → bazel run //apps/<app>:push -- --tag=<tag>
            └─ tbd.deploy (if auto_deploy)
```

| Branch | Auto-deploy target | Manual deploy needed |
|---|---|---|
| `develop` | staging (changed apps only) | no |
| `hotfixes/preprod/<TAG>` | preprod (all apps) | no |
| `hotfixes/prod/<TAG>` | — | yes — dispatch `tbd.deploy` |

**Staging catch-up**: `tbd.auto-deploy-staging` runs every 2 h on weekdays (07:00–20:00 GMT+7) and deploys all apps if the latest tag has not yet been deployed.

**Downgrade prevention**: `tbd.deploy` rejects a tag older than the environment's last successful deployment.

**GitHub release** is created only on full deploys (all apps). The release title encodes the source branch: `TAG | Branch: develop` for staging, `TAG | Branch: hotfixes/<env>/TAG` for preprod/prod.

After a successful preprod/prod deploy, a hotfix branch (`hotfixes/<env>/<TAG>`) is created automatically and stored in the `HOTFIX_BRANCH_PREPROD` / `HOTFIX_BRANCH_PROD` repo variables.

## Manual operations

```bash
# Build specific apps at a tag (no deploy)
gh workflow run tbd.build.yml --ref develop \
  -f tag=<TAG> -f apps=api-gateway,payments -f auto_deploy=false

# Deploy a tag to an environment
gh workflow run tbd.deploy.yml --ref develop \
  -f tag=<TAG> -f environment=staging -f apps=api-gateway
```

## Infra (`deployment.infra`)

- PRs touching `deployments/terraform/**` or `deployments/helm/**` run Terraform validate + Helm template render.
- Pushes to `develop` that change `deployments/terraform/live/workspace/**` auto-apply access-control Terraform.

## Adding or removing an app

Update the canonical list in `actions/app-list/action.yml`. That single file drives all workflow matrix jobs and default app lists.
