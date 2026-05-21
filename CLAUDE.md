# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

> **IMPORTANT: Every change must be tested before shipping. Do not consider a task complete until the relevant tests pass. If no test exists for the changed behavior, write one.**

## Commands

### Setup and health
```bash
./scripts/onboard.sh   # first-time setup (installs all toolchains via mise)
just doctor            # verify everything is working
```

### Build and test
Always use Bazel to build — never `pnpm build` or `go build` directly, even for the web app.

```bash
bazel build //...                       # build everything
bazel run //apps/web:load               # build web OCI image (required after any apps/web change)
bazel run //apps/<service>:load         # build a Go service OCI image
just check                              # gazelle + build all + test all (pre-push)
bazel test //...                        # run all tests
bazel test //apps/payments/...          # test a single service
bazel test //apps/payments/internal/persistence:persistence_test --test_env=DB_URL=postgresql://postgres:dev@localhost:5432/app  # integration test with real DB
pnpm --filter=@vtuanjsorg/web typecheck # TypeScript type-check only (not a substitute for bazel build)
```

### Run services
```bash
just build <app>    # build OCI image (web | payments | identity | api-gateway)
just dev <app>      # run with hot reload (reflex for Go, pnpm dev for web)
just debug <app>    # attach dlv debugger (Go services only)
```

### Local dev (three-layer model)
```bash
just deps                              # start infra (Postgres :5432, Redis :6379, NATS :4222)
just run                               # build all images, decrypt env, migrate, start full stack in Docker
just payments-dev                      # infra + payments only
just identity-dev                      # infra + identity only
just platform-dev                      # infra + api-gateway only
just down                              # stop all Compose services
just ps / just logs <service>
```

### Secrets (SOPS-encrypted .env files)
```bash
just decrypt-env <service>             # decrypt apps/<service>/.env.enc → apps/<service>/.env
just edit-env apps/<service>/.env.enc  # edit encrypted env file (re-encrypts on save)
```
`apps/<service>/.env.local` (gitignored) overrides any value for personal dev config.

### Kind (local Kubernetes)
```bash
just kind-up                           # create kind cluster + terragrunt apply
just kind-down                         # delete kind cluster
kubectl get pods -n develop
kubectl logs -f -n develop deployment/<service>
```

### Helm deployment
`just helm-*` commands target the **local kind cluster** only (`deploy/helm/values/local/develop/<service>/values.yaml`):
```bash
just helm-secret <service>        # push decrypted .env.enc as a K8s Secret
just helm-deploy <service>        # build image, load into kind, first deploy or config change
just helm-rollout <service> <tag> # roll out a new image tag
just helm-rollback <service>      # roll back to previous release
just helm-deploy-all              # deploy all services
just helm-status                  # list releases
just helm-render <service>        # render templates locally (debugging)
```

For **cloud** deployments (requires `CLOUD_KUBE_CONTEXT` + `SOPS_AGE_KEY`), use the script directly:
```bash
./scripts/deploy/service.sh <service> <tag> cloud <namespace>
# namespace: develop | preprod | prod
# values from: deploy/helm/values/cloud/<namespace>/<service>/values.yaml
```

### Terraform/Terragrunt (infra)
```bash
just tg-validate <cluster>                              # validate configs (local: no credentials needed)
just tg-plan <cluster>                                  # preview changes
just tg-apply <cluster>                                 # apply all in dependency order
just tg-destroy <cluster>                               # destroy all in dependency order
just tg <cluster> <module> <cmd>                        # run one module: just tg local networking/namespace plan
just tg-fmt                                             # format all HCL
```
Clusters: `local` (kind cluster, no cloud creds) | `cloud` (AWS, requires `AWS_PROFILE`).

### Code generation
```bash
bazel run //:gazelle                                              # regenerate Go BUILD files (run after adding imports)
bazel build //proto/...                                          # generate Go proto stubs (not committed)
cd proto && buf generate --template buf.gen.ts.yaml              # generate TS proto stubs (commit to libs/ts/api-client/src/gen/)
```

### Images
```bash
bazel run //apps/<service>:load        # build OCI image into local Docker as vtuanjsorg/<service>:local
just build-all                         # build all service images
```

### Debugging a Go service
```bash
just debug <app>                                                 # attach dlv debugger interactively
bazel build //apps/payments/cmd/api
dlv exec ./bazel-bin/apps/payments/cmd/api_/payments
```

### Database migrations
```bash
just deps && just migrate-local <service>   # run migrations locally with goose (apps/<service>/migrations/)
just deps && just iam-migrate               # iam uses sql/migration/ not migrations/
just deps && just iam-seed                  # iam seeds tracked in goose_seed_revisions table
```
SQL files live at `apps/<service>/migrations/` for most services. **Exception: apps/iam** uses `apps/iam/sql/migration/` for schema migrations and `apps/iam/sql/seed/` for seed data. Files are passed to the Helm pre-upgrade Job via `--set-file` at deploy time. They are **not** embedded in the Go binary.

## Architecture

This is a **polyglot monorepo** — Go backend services, TypeScript frontends, Protocol Buffers contracts, Terraform infra — built with Bazel (bzlmod).

### Repository layout
```
apps/          # Deployable services: api-gateway, payments, identity (Go); web (TS)
libs/go/       # Shared Go libs: auth, buf (generated proto stubs), database, telemetry
libs/ts/       # Shared TS libs: ui (React components), api-client (committed TS proto stubs)
proto/         # Protocol Buffer contracts, versioned by domain (payments/v1; identity/v1 not yet added)
deploy/        # Infrastructure — NOT under Bazel (.bazelignore)
  terraform/   # Terragrunt-managed Terraform (live/local, live/develop; modules/)
  helm/        # Helm chart (charts/service) + per-env values (values/<env>/<service>/)
local/         # Docker Compose config
scripts/       # onboard.sh, doctor.sh; deploy/ (service.sh, secret.sh, resolve-env.sh); ci/ (affected-services.sh)
tools/bazel/   # Custom Bazel rules/helpers
docs/          # Architecture spec, runbooks, ADRs
```

### Naming conventions
| Element | Convention | Example |
|---|---|---|
| Go module path | `github.com/vtuanjsorg/<path>` | `github.com/vtuanjsorg/apps/payments` |
| TS package | `@vtuanjsorg/<name>` | `@vtuanjsorg/web` |
| Proto package | `vtuanjsorg.<domain>.v<n>` | `vtuanjsorg.payments.v1` |
| Bazel target | absolute label | `//apps/payments:image` |
| Local image tag | `vtuanjsorg/<service>:local` | `vtuanjsorg/payments:local` |

### Architectural rules
1. Apps never import other apps — cross-app calls go through proto-defined gRPC APIs.
2. TS ↔ Go cross-language imports are forbidden; use `proto/` for contracts.
3. Service implementation details live in `internal/` (Go's `internal` semantics enforce isolation).
4. Go proto stubs are **not** committed (generated by Bazel on demand).
5. TS proto stubs **are** committed to `libs/ts/api-client/src/gen/`.
6. `deploy/terraform/` is invisible to Bazel.

### Local dev model (three layers)
| Layer | What | How |
|---|---|---|
| Infrastructure | Postgres, Redis, NATS | Docker Compose, always on |
| Dependency services | Other teams' services | Docker Compose with `vtuanjsorg/<service>:local` images |
| Work-in-progress | 1–2 services you're editing | `bazel run` or `ibazel run` natively |

Container → your laptop: use `host.docker.internal:<port>`. Your laptop → container: `localhost:<exposed-port>`.

### Teams and ownership
| Team | Owns |
|---|---|
| Platform (`@vtuanjsorg/platform`) | api-gateway, build system, CI, shared platform libs, CODEOWNERS default |
| Payments (`@vtuanjsorg/payments`) | apps/payments, proto/payments/, libs/go/buf |
| Identity (`@vtuanjsorg/identity`) | apps/identity, libs/go/auth |
| IAM (`@vtuanjsorg/iam`) | apps/iam, proto/iam/, libs/go/buf/iam/ — ConnectRPC service (pgx/v5, viper, golang-jwt) |
| Frontend (`@vtuanjsorg/frontend`) | apps/web, libs/ts/ui |

CODEOWNERS auto-assigns reviewers on every PR. Platform team doesn't gate product work; they own tooling/infra.

### Bazel key points
- `bazel run //:gazelle` must be run after adding any Go imports to keep BUILD files in sync.
- CI runs with `--config=ci` which enables remote cache writes (`build:ci --remote_upload_local_results=true`).
- Local builds use read-only remote cache (`--remote_upload_local_results=false`) + disk cache at `~/.cache/bazel-disk`.
- Affected-only deploys: CI uses `bazel query "kind('oci_push', rdeps(//..., set($CHANGED_TARGETS)))"`.
- Each service BUILD.bazel has both `:load` (native arch) and `:load_linux` (cross-compiled for kind) targets; `oci_image`/`oci_load`/`oci_push` are added manually, Go targets by gazelle.

### Go service structure
```
apps/<service>/
├── cmd/api/main.go           # entrypoint: config.Load → telemetry.Init → handlers.NewServer → srv.Run(ctx)
├── migrations/               # goose SQL migrations — passed to Helm Job via --set-file at deploy time
├── internal/
│   ├── handlers/             # HTTP/gRPC handlers (stdlib ServeMux + otelhttp middleware)
│   ├── domain/               # business logic (absent in api-gateway — it is a pure gateway)
│   ├── persistence/          # DB layer (database/sql + lib/pq via libs/go/database; absent in api-gateway)
│   └── config/               # env-var config loaded via config.Load()
└── BUILD.bazel               # oci_image + oci_load + oci_push manually added; Go targets by gazelle
```

### Shared Go libraries (`libs/go/`)
| Library | Key exports |
|---|---|
| `telemetry` | `Init(ctx, Config) (shutdown, error)` — OTLP gRPC traces + Prometheus metrics on MetricsPort |
| `database` | `Connect(*Config) (*sql.DB, error)` — wraps lib/pq; `Migrate(db, fs, dir)` goose migrations; `Seed(db, fs, dir)` goose seeds (table: `goose_seed_revisions`) |
| `auth` | `Validator` interface, `NoOpValidator` (dev), `Claims` |
| `buf` | Generated Go ConnectRPC stubs (payments/v1, iam/v1); not committed, built by Bazel from `proto/` |
| `errs` | Typed error codes + `NewXxxError()` constructors, `Check()`, `IsCode()`, `IsKey()` |
| `api` | `NewRPCError(err) *connect.Error` maps errs.Code → connect.Code; `ResOK[T](msg) response` |
| `val` | `Or[T]()`, `Ptr[T]()`, `Deref[T]()` generic helpers |
| `retry` | `Do(maxAttempts, baseDelay, fn)` exponential backoff |
| `chunk` | `Of[T](slice, n)` slice chunker |
| `must` | `Must[T](v, err)` and `OK(err)` panic helpers for init code |

### Go dependency constraints
Current toolchain: Go **1.24.3** / rules_go **0.50.1** (does not support Go 1.25+). Before upgrading any package: check its `go.mod` directive is ≤ 1.24.3 and run `bazel build //libs/go/...` after `go get`. Known-safe ceiling versions are documented in `.claude/rules/go-deps.md`.

### Helm chart (`deploy/helm/charts/service`)
One shared chart for all services. Pre-upgrade hooks: `migrate-configmap.yaml` (loads SQL files from `migration.files`) then `migrate-job.yaml` (runs goose against `DATABASE_URL`). Both hooks are skipped when `migrationEnabled: false` (default). Per-env values: `deploy/helm/values/local/develop/<service>/values.yaml` and `deploy/helm/values/cloud/{develop,preprod,prod}/<service>/values.yaml`.

### Adding new things (checklist)
**New Go service**: create `apps/<name>/`, write main.go per service template, run gazelle, manually add `oci_image`/`oci_load`/`oci_push` to BUILD.bazel, add Terraform module in `deploy/terraform/modules/<name>/` and wire it into `deploy/terraform/live/`, update CODEOWNERS and docker-compose.yml.

**New proto contract**: create `proto/<domain>/v1/<domain>.proto` with package `vtuanjsorg.<domain>.v1` and `go_package` option, write BUILD.bazel with `proto_library`/`go_proto_library`/`buf_lint_test`/`buf_breaking_test`, run buf to generate TS stubs, commit TS stubs only, update CODEOWNERS with dual ownership (producer team + `@vtuanjsorg/frontend`).

**Proto versioning**: never edit a released version's contracts. New directory (`v2/`) for breaking changes. `buf_breaking_test` gates every PR and cannot be bypassed.

**Database migrations**: add goose SQL files to `apps/<service>/migrations/`. Follow expand-contract: add nullable columns before code references them; only drop columns after code no longer references them and is deployed.

### PR workflow
Branch naming: `feat/<desc>`, `fix/<desc>`, `chore/<desc>`, `docs/<desc>`, `refactor/<desc>`.

Commit format (Conventional Commits): `<type>(<scope>): <description>` — e.g. `feat(payments): add refund endpoint`. Types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `ci`. Squash-and-merge after approval.

For changes that touch multiple teams (proto changes, shared library updates): open an ADR in `docs/adr/` first and get CODEOWNERS approval from all affected teams.

Run `just check` before pushing.

### Toolchain (managed by mise)
go 1.25.8, Node 22.14.0, pnpm 9.15.4, Bazelisk 1.25.0, Terraform 1.12.1, Buf 1.50.0, golangci-lint 1.64.8, just 1.40.0. Changes to `mise.toml` require platform team approval.
