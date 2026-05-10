# Polyglot Monorepo Architecture

**Version:** 1.0
**Stack:** Bazel + Terraform + Go + TypeScript + Protocol Buffers
**Audience:** Tech leads, platform engineers, AI code generation tools
**Purpose:** Authoritative specification for setting up and maintaining the monorepo

> **Reading order**: This is the architecture spec. For setup, read `ONBOARDING.md`. For local development, read `LOCAL_DEVELOPMENT.md`. For team operations, read `TEAM_OPERATIONS.md`.

---

## 1. Executive Summary

A single repository housing TypeScript frontends, Go backend services, shared libraries, Protocol Buffers contracts, and Terraform infrastructure. Multiple teams own different domains, with clear boundaries enforced by CODEOWNERS and contracts.

**Core decisions:**

| Concern | Decision |
|---|---|
| Build system | Bazel (bzlmod) |
| Frontend language | TypeScript |
| Backend language | Go |
| Cross-language contract | Protocol Buffers (Buf toolchain) |
| Container builds | `rules_oci` |
| Infrastructure | Terraform |
| Toolchain management | `mise` |
| Package manager (TS) | `pnpm` workspaces |
| Local dev orchestration | Docker Compose with profiles |
| CI | GitHub Actions |
| Deploy strategy | Affected-only via `bazel query` |

**Design principles:**

1. **Deploy only what changed** — Bazel's dependency graph drives deploys.
2. **Cross-team communication via contracts** — proto is the API between teams.
3. **One-time setup, continuous shipping** — engineers focus on product code.
4. **Reproducible everything** — toolchain pinned, builds hermetic, infra declarative.
5. **Open code with clear ownership** — anyone can read or edit; CODEOWNERS gates merges.

---

## 2. Repository Layout

```
vtuanjsorg/
├── apps/                              # All deployable applications
│   ├── web/                           # TS: Next.js customer frontend
│   ├── api-gateway/                   # Go: HTTP gateway
│   ├── payments/                      # Go: Payments service
│   └── identity/                      # Go: Identity service
│
├── libs/                              # Shared libraries (no entry points)
│   ├── ts/
│   │   ├── ui/                        # React component library
│   │   ├── api-client/                # Generated TS client (committed)
│   │   └── util/                      # Shared TS utilities
│   └── go/
│       ├── auth/                      # Auth primitives (consumed by services)
│       ├── buf/                       # Buf/proto helpers
│       ├── database/                  # DB connection helpers
│       └── telemetry/                 # Logging, tracing, metrics
│
├── proto/                             # Protocol Buffers contracts
│   ├── payments/v1/
│   │   ├── payments.proto
│   │   └── BUILD.bazel
│   ├── BUILD.bazel
│   ├── buf.yaml
│   ├── buf.gen.go.yaml
│   └── buf.gen.ts.yaml
│
├── deploy/                            # Infrastructure (NOT under Bazel)
│   ├── kind.yaml                      # Kind cluster config
│   ├── helm/
│   │   ├── charts/service/            # Shared Helm chart for all services
│   │   └── values/                    # Per-env values
│   │       ├── kind/<service>/        # Local (kind) values + .env.enc
│   │       └── develop/<service>/     # Cloud values + .env.enc
│   ├── platform/                      # Platform resources
│   └── terraform/                     # Terragrunt-managed Terraform
│       ├── live/
│       │   ├── root.hcl              # Shared Terragrunt config
│       │   ├── kind/                  # Local environment (no cloud creds)
│       │   └── develop/              # AWS environment
│       └── modules/
│           ├── networking/
│           └── stateful/
│
├── local/
│   └── docker-compose.yml             # Local dev orchestration
│
├── tools/                             # Build helpers, scripts, custom rules
│   └── bazel/
│
├── docs/
│   ├── README.md                      # Documentation index
│   ├── architecture.md                # This file
│   ├── ONBOARDING.md
│   ├── LOCAL_DEVELOPMENT.md
│   ├── TEAM_OPERATIONS.md
│   ├── config-and-secrets.md
│   ├── database-migrations.md
│   ├── go-production.md
│   ├── setup-ci-secrets.md
│   ├── setup-gcp-kms-sops.md
│   ├── teams/                         # Per-team runbooks
│   │   ├── payments.md
│   │   ├── identity.md
│   │   └── frontend.md
│   └── adr/                           # Architecture Decision Records
│
├── scripts/
│   ├── onboard.sh
│   ├── deploy-service.sh
│   ├── decrypt-env.sh
│   ├── affected-services.sh
│   └── helm-secret.sh
│
├── MODULE.bazel                       # Bzlmod dependencies
├── BUILD.bazel                        # Root, with gazelle config
├── go.mod
├── go.sum
├── package.json                       # pnpm workspace root
├── pnpm-workspace.yaml
├── tsconfig.base.json
├── mise.toml                          # Toolchain versions
├── Justfile                           # Daily commands
├── README.md
└── .gitignore
```

### Naming conventions

| Element | Convention | Example |
|---|---|---|
| App directory | kebab-case domain noun | `apps/payments` |
| Go module path | `github.com/vtuanjsorg/<full-path>` | `github.com/vtuanjsorg/apps/payments` |
| TS package name | `@vtuanjsorg/<name>` | `@vtuanjsorg/web` |
| Bazel target | matches directory or purpose | `//apps/payments:image` |
| Proto package | `vtuanjsorg.<domain>.v<n>` | `vtuanjsorg.payments.v1` |
| Local image tag | `vtuanjsorg/<service>:local` | `vtuanjsorg/payments:local` |
| Terraform module | kebab-case | `deploy/terraform/modules/networking` |
| Team handle | `@vtuanjsorg/<team>` | `@vtuanjsorg/payments` |

### Architectural rules

1. Apps never import other apps. Cross-app communication uses proto-defined APIs.
2. TS apps cannot import from `libs/go/`; Go apps cannot import from `libs/ts/`.
3. All cross-team data exchange flows through `proto/`.
4. Libraries may import other libraries within the same language. No cycles.
5. Infrastructure code (`deploy/terraform/`) is invisible to Bazel (must be in `.bazelignore`).
6. Service implementation details live in `apps/<name>/internal/` (Go's `internal` semantics enforce isolation).
7. Generated code: TS proto stubs are committed (in `libs/ts/api-client/`); Go proto stubs are not (Bazel produces on demand).

---

## 3. Toolchain (mise)

All tools required to develop, build, test, and deploy the monorepo are pinned in `mise.toml`. Engineers never install these globally; `mise` manages per-project versions.

```toml
# mise.toml
[tools]
go              = "1.24.3"
node            = "22.14.0"
pnpm            = "9.15.4"
bazelisk        = "1.25.0"      # Wraps Bazel; reads .bazelversion
terraform       = "1.12.1"
buf             = "1.50.0"
"golangci-lint" = "1.64.8"
just            = "1.40.0"
```

`.bazelversion` separately pins the Bazel version Bazelisk downloads.

Updates to `mise.toml` require platform team approval (see CODEOWNERS).

---

## 4. Bazel Configuration

### 4.1 MODULE.bazel

```python
module(name = "vtuanjsorg", version = "0.0.0")

# Core
bazel_dep(name = "rules_go", version = "0.50.1")
bazel_dep(name = "gazelle", version = "0.39.1")
bazel_dep(name = "rules_oci", version = "2.0.0")
bazel_dep(name = "rules_pkg", version = "1.0.1")
bazel_dep(name = "rules_proto", version = "7.0.2")
bazel_dep(name = "protobuf", version = "27.3")
bazel_dep(name = "rules_buf", version = "0.3.0")

# JS/TS (Aspect)
bazel_dep(name = "aspect_rules_js", version = "2.1.0")
bazel_dep(name = "aspect_rules_ts", version = "3.2.0")
bazel_dep(name = "aspect_rules_swc", version = "2.0.1")

# Go toolchain
go_sdk = use_extension("@rules_go//go:extensions.bzl", "go_sdk")
go_sdk.download(version = "1.24.3")

# Go deps from go.mod
go_deps = use_extension("@gazelle//:extensions.bzl", "go_deps")
go_deps.from_file(go_mod = "//:go.mod")
use_repo(go_deps)

# OCI base images
oci = use_extension("@rules_oci//oci:extensions.bzl", "oci")
oci.pull(
    name = "distroless_base",
    image = "gcr.io/distroless/base-debian12",
    platforms = ["linux/amd64", "linux/arm64"],
)
use_repo(oci, "distroless_base", "distroless_base_linux_amd64", "distroless_base_linux_arm64")

# npm
npm = use_extension("@aspect_rules_js//npm:extensions.bzl", "npm")
npm.npm_translate_lock(
    name = "npm",
    pnpm_lock = "//:pnpm-lock.yaml",
    verify_node_modules_ignored = "//:.bazelignore",
)
use_repo(npm, "npm")
```

### 4.2 .bazelrc

```
common --enable_bzlmod

build --jobs=auto
build --disk_cache=~/.cache/bazel-disk
build --repository_cache=~/.cache/bazel-repo

build --remote_cache=grpcs://cache.vtuanjsorg.internal
build --remote_upload_local_results=false

build --nolegacy_external_runfiles
build --incompatible_strict_action_env

test --test_output=errors
test --test_summary=detailed

build:ci --remote_upload_local_results=true
build:ci --build_metadata=ROLE=CI

test:debug --test_output=streamed --nocache_test_results
```

### 4.3 Root BUILD.bazel

```python
load("@gazelle//:def.bzl", "gazelle")

# gazelle:prefix github.com/vtuanjsorg
# gazelle:proto disable_global

gazelle(name = "gazelle")

gazelle(
    name = "gazelle-update-repos",
    args = [
        "-from_file=go.mod",
        "-to_macro=deps.bzl%go_dependencies",
        "-prune",
    ],
    command = "update-repos",
)
```

### 4.4 .bazelignore

```
deploy/terraform/
.terraform/
node_modules/
*.tfstate*
.next/
dist/
```

---

## 5. Application Templates

### 5.1 Go service template

**Directory structure:**

```
apps/<service>/
├── cmd/<service>/
│   └── main.go
├── internal/
│   ├── handlers/
│   ├── domain/
│   ├── persistence/
│   └── config/
├── BUILD.bazel              # gazelle-generated for Go targets
└── README.md
```

**main.go contract:**

```go
package main

import (
    "context"
    "log/slog"
    "os/signal"
    "syscall"

    "github.com/vtuanjsorg/apps/<service>/internal/config"
    "github.com/vtuanjsorg/apps/<service>/internal/handlers"
    telemetry "github.com/vtuanjsorg/libs/go/pkg-telemetry"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
    defer stop()

    cfg := config.Load()
    telemetry.Init(cfg.ServiceName)
    defer telemetry.Shutdown(ctx)

    srv := handlers.NewServer(cfg)
    if err := srv.Run(ctx); err != nil {
        slog.Error("server failed", "err", err)
        // exit 1
    }
}
```

**BUILD.bazel additions** (manually added; gazelle handles `go_library`/`go_binary`):

```python
load("@rules_oci//oci:defs.bzl", "oci_image", "oci_load", "oci_push")
load("@rules_pkg//:pkg.bzl", "pkg_tar")

pkg_tar(
    name = "binary_layer",
    srcs = ["//apps/<service>/cmd/<service>"],
    package_dir = "/app",
)

oci_image(
    name = "image",
    base = "@distroless_base",
    entrypoint = ["/app/<service>"],
    tars = [":binary_layer"],
)

oci_load(
    name = "load",
    image = ":image",
    repo_tags = ["vtuanjsorg/<service>:local"],
)

oci_push(
    name = "push",
    image = ":image",
    repository = "registry.vtuanjsorg.com/<service>",
    remote_tags = ["{STABLE_GIT_COMMIT}"],
)
```

### 5.2 TypeScript app template

**Directory structure:**

```
apps/<app>/
├── src/
│   ├── app/
│   ├── components/
│   └── lib/
├── public/
├── package.json
├── tsconfig.json
├── next.config.js          # or vite.config.ts
└── BUILD.bazel
```

**package.json:**

```json
{
  "name": "@vtuanjsorg/<app>",
  "version": "0.0.0",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "lint": "next lint",
    "typecheck": "tsc --noEmit"
  },
  "dependencies": {
    "@vtuanjsorg/ui": "workspace:*",
    "@vtuanjsorg/api-client": "workspace:*",
    "next": "^14.0.0",
    "react": "^18.0.0",
    "react-dom": "^18.0.0"
  }
}
```

### 5.3 Library templates

**Go library** (`libs/go/<name>/`):
- Public API in `<name>.go`.
- Implementation details in `internal/`.
- Module path: `github.com/vtuanjsorg/libs/go/<name>`.
- BUILD.bazel generated by gazelle.

**TS library** (`libs/ts/<name>/`):
- Public API in `src/index.ts`.
- Package name: `@vtuanjsorg/<name>`, private, in pnpm workspace.
- BUILD.bazel manually written.

---

## 6. Protocol Buffers

### 6.1 Structure

Each domain has its own versioned directory:

```
proto/<domain>/v<n>/
├── <domain>.proto
└── BUILD.bazel
```

### 6.2 Proto file template

```proto
syntax = "proto3";

package vtuanjsorg.<domain>.v1;

option go_package = "github.com/vtuanjsorg/proto/<domain>/v1;<domain>v1";

import "google/protobuf/timestamp.proto";

service <Domain>Service {
  rpc Create(CreateRequest) returns (CreateResponse);
  rpc Get(GetRequest) returns (GetResponse);
}

message CreateRequest {
  string id = 1;
  // ...
}
```

### 6.3 BUILD.bazel for proto

```python
load("@rules_proto//proto:defs.bzl", "proto_library")
load("@rules_go//proto:def.bzl", "go_proto_library")
load("@rules_buf//buf:defs.bzl", "buf_lint_test", "buf_breaking_test")

proto_library(
    name = "<domain>_proto",
    srcs = ["<domain>.proto"],
    visibility = ["//visibility:public"],
    deps = ["@protobuf//:timestamp_proto"],
)

go_proto_library(
    name = "<domain>_go_proto",
    importpath = "github.com/vtuanjsorg/proto/<domain>/v1",
    proto = ":<domain>_proto",
    visibility = ["//visibility:public"],
)

buf_lint_test(
    name = "<domain>_lint",
    config = "//proto:buf.yaml",
    targets = [":<domain>_proto"],
)

buf_breaking_test(
    name = "<domain>_breaking",
    against = "//proto:image_against_main",
    config = "//proto:buf.yaml",
    targets = [":<domain>_proto"],
)
```

### 6.4 buf.yaml

```yaml
version: v2
modules:
  - path: .
lint:
  use: [STANDARD]
breaking:
  use: [FILE]
```

### 6.5 buf.gen.ts.yaml (TS codegen)

```yaml
version: v2
plugins:
  - remote: buf.build/connectrpc/es
    out: ../libs/ts/api-client/src/gen
```

Run from `proto/` whenever protos change. Commit generated files to `libs/ts/api-client/src/gen/`.

### 6.6 Versioning

- Versioned directories (`v1/`, `v2/`); never edit a released version's contracts.
- `buf_breaking_test` runs in CI and cannot be bypassed.
- Deprecate before delete; new version directory for breaking changes.

---

## 7. Infrastructure (Terragrunt + Terraform)

Terraform lives in `deploy/terraform/`. Bazel does not see it. Terragrunt manages environment-specific configuration and module orchestration.

### 7.1 Structure

```
deploy/terraform/
├── live/                             # Terragrunt environments
│   ├── root.hcl                      # Shared config (provider, backend)
│   ├── kind/                         # Local environment (no cloud creds)
│   └── develop/                      # AWS environment (requires AWS_PROFILE)
└── modules/                          # Reusable Terraform modules
    ├── networking/
    └── stateful/
```

### 7.2 Environments

| Environment | Purpose | Credentials |
|---|---|---|
| `kind` | Local K8s cluster | None required |
| `develop` | Cloud development | `AWS_PROFILE` required |

### 7.3 Commands

```bash
just tg-validate kind               # validate without credentials
just tg-plan develop                # preview changes
just tg-apply develop               # apply all modules in dependency order
just tg kind networking/namespace plan  # single module
just tg-fmt                         # format all HCL
```

---

## 8. CI/CD

Two concerns, handled separately:

### 8.1 App pipeline (Bazel)

On every push to main:
1. `bazel test --config=ci //...` — build and test everything.
2. Affected detection: `bazel query "kind('oci_push', rdeps(//..., set($CHANGED_TARGETS)))"`.
3. Push affected images to registry.
4. Deploy via Helm: `helm upgrade --atomic` (runs migrations as pre-upgrade hooks).

### 8.2 Infrastructure pipeline (Terraform)

On changes to `deploy/terraform/**`:
1. `terragrunt run-all validate` + `tflint` + `tfsec`.
2. On PR: `terragrunt run-all plan` posted as PR comment.
3. On merge to main: `terragrunt run-all apply` per environment.

### 8.3 Deploy strategy

Deployments use Helm with `--atomic` (auto-rollback on failure). One shared chart (`deploy/helm/charts/service`) for all services. Migrations run as Helm pre-upgrade hooks.

See [go-production.md](go-production.md) for full production deployment details.

---

## 9. Multi-Team Ownership

### 9.1 CODEOWNERS

`.github/CODEOWNERS` is the single source of truth for ownership. Every PR auto-routes for review.

```
# Default: platform team owns anything not explicitly claimed
*                                       @vtuanjsorg/platform

# Apps
/apps/web/                              @vtuanjsorg/frontend
/apps/api-gateway/                      @vtuanjsorg/platform
/apps/payments/                         @vtuanjsorg/payments
/apps/identity/                         @vtuanjsorg/identity

# Shared libraries
/libs/ts/ui/                            @vtuanjsorg/frontend
/libs/ts/api-client/                    @vtuanjsorg/platform
/libs/go/auth/                          @vtuanjsorg/identity
/libs/go/database/                      @vtuanjsorg/platform
/libs/go/telemetry/                     @vtuanjsorg/platform

# Proto: dual ownership (producer + frontend consumer)
/proto/payments/                        @vtuanjsorg/payments @vtuanjsorg/frontend

# Infrastructure
/deploy/terraform/                      @vtuanjsorg/platform
/deploy/helm/                           @vtuanjsorg/platform

# Build system & CI
/MODULE.bazel                           @vtuanjsorg/platform
/.github/workflows/                     @vtuanjsorg/platform
/tools/                                 @vtuanjsorg/platform
/mise.toml                              @vtuanjsorg/platform
/Justfile                               @vtuanjsorg/platform

# Team docs (each team owns their own)
/docs/teams/payments.md                 @vtuanjsorg/payments
/docs/teams/identity.md                 @vtuanjsorg/identity
/docs/teams/frontend.md                 @vtuanjsorg/frontend

# Architecture (platform-gated)
/docs/architecture.md                   @vtuanjsorg/platform
/docs/adr/                              @vtuanjsorg/platform
```

Branch protection requires:
- Code owner approval on every PR.
- Status checks pass.
- No force-push to main.

### 9.2 Cross-team contracts

- All cross-team in-process dependencies are **shared libraries** with documented stability commitments (`libs/go/auth/`, `libs/go/database/`).
- All cross-team **runtime** communication is via gRPC defined in `proto/`.
- Breaking changes in shared libs or proto require coordinated migration.
- ADRs in `docs/adr/` document cross-cutting decisions.

See [TEAM_OPERATIONS.md](TEAM_OPERATIONS.md) for the full cross-team workflow.

### 9.3 Platform team responsibilities

- Build system (Bazel), CI workflows, deploy infrastructure (Helm + Terraform).
- Shared platform libraries (`telemetry`, `database`).
- API gateway and cross-cutting concerns.
- Architectural conventions and ADR review.

The platform team is **not** a gatekeeper for product work. Product teams own their domain and ship independently. See [TEAM_OPERATIONS.md](TEAM_OPERATIONS.md) for detailed team operations.

---

## 10. Local Development Model

See [LOCAL_DEVELOPMENT.md](LOCAL_DEVELOPMENT.md) for full details. Summary:

| Layer | What | How |
|---|---|---|
| Infrastructure | Postgres, Redis, NATS | Docker Compose (`local/docker-compose.yml`), always on |
| Dependency services | Other teams' services | Docker Compose with locally-built OCI images |
| Work-in-progress | The 1–2 services you're editing | Bazel native (`just run`/`just dev`) |

---

## 11. Risks and Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| BUILD file drift (forget gazelle) | Medium | Pre-commit hook runs gazelle; CI verifies no diff |
| Bazel upgrade breaks builds | High | Pin via `.bazelversion`; test in dedicated PR |
| Terraform state corruption | High | S3 versioning; DynamoDB locking; restricted IAM |
| Proto breaking change shipped | High | `buf_breaking_test` gates every PR |
| Image deployed without matching Terraform | Medium | `lifecycle.ignore_changes = [image]` on K8s deployments |
| Remote cache poisoning | Medium | Hermetic actions; CI-only writes; cache keyed by full hash |
| Generated TS proto drift | Low | Committed; CI verifies regeneration is no-op |
| Team boundary erosion (direct imports) | Medium | Code review + `internal/` package convention |
| Dependency service drift (stale images) | Low | Daily rebuild discipline; documented in onboarding |
| Toolchain drift across engineers | Medium | `mise.toml` pins versions; `mise install` enforces |

---

## 12. Code Generation Guide for AI Agents

When AI tools generate code following this architecture, apply these rules.

### 12.1 New Go service

1. Create `apps/<name>/` with `cmd/<name>/main.go`, `internal/{handlers,domain,persistence,config}/`.
2. Write `main.go` matching the contract in §5.1.
3. Use Go module path `github.com/vtuanjsorg/apps/<name>/...`.
4. Run `bazel run //:gazelle` to generate Go BUILD targets.
5. Manually add `oci_image`, `oci_load`, `oci_push` to `apps/<name>/BUILD.bazel` per §5.1.
6. Add Helm values in `deploy/helm/values/kind/<name>/` and `deploy/helm/values/develop/<name>/`.
7. Update CODEOWNERS with the owning team.
8. Add to `local/docker-compose.yml` with appropriate profile.
9. Add to `Justfile` build and deploy recipes.

### 12.2 New TS app

1. Create `apps/<name>/` with `src/`, `public/`, `package.json`, `tsconfig.json`.
2. Package name: `@vtuanjsorg/<name>`, private, in pnpm workspace.
3. Manually write `BUILD.bazel`.
4. Update CODEOWNERS.

### 12.3 New shared library

- Go: `libs/go/<name>/`, module path `github.com/vtuanjsorg/libs/go/<name>`. Run gazelle.
- TS: `libs/ts/<name>/`, package `@vtuanjsorg/<name>`. Manual BUILD file.
- Document stability commitment in `README.md`.
- Update CODEOWNERS to assign owning team.

### 12.4 New proto contract

1. Create `proto/<domain>/v1/<domain>.proto`.
2. Package: `vtuanjsorg.<domain>.v1`.
3. `option go_package = "github.com/vtuanjsorg/proto/<domain>/v1;<domain>v1";`.
4. Create `BUILD.bazel` per §6.3.
5. Run `cd proto && buf generate --template buf.gen.ts.yaml` for TS stubs.
6. Commit generated TS files; do not commit Go stubs.
7. Update CODEOWNERS with dual ownership (producer team + `@vtuanjsorg/frontend`).

### 12.5 Deploy logic

Never write deploy logic in BUILD files or Terraform.
- CI runs `bazel run //apps/<name>:push` to push images.
- CI deploys via Helm: `helm upgrade --atomic` with values from `deploy/helm/values/<env>/<service>/`.
- Terraform owns cluster infrastructure; Helm owns service deployment.

### 12.6 Universal conventions

- Go imports use `github.com/vtuanjsorg/...`.
- TS package names start with `@vtuanjsorg/`.
- Proto packages are `vtuanjsorg.<domain>.v<n>`.
- Bazel labels are absolute (`//apps/payments:image`).
- Tests alongside source: `<name>_test.go` (Go), `<name>.test.ts` (TS).
- Library public API: `<name>.go` (Go), `src/index.ts` (TS).
- Implementation details: `internal/` (Go), `src/internal/` (TS).
- Container image tags in production: full git SHA, never `latest`.
- Terraform K8s resources include `lifecycle.ignore_changes` for fields updated outside Terraform.
- Generated proto Go code: never committed.
- Generated proto TS code: always committed.

See also: [Database Migrations](database-migrations.md) for the expand-contract pattern, local dev workflow, and production migration gates.

---

## 13. Glossary

- **Action** — single hermetic command Bazel runs.
- **Affected** — targets impacted by a change, computed via `rdeps` on Bazel's graph.
- **bzlmod** — Bazel's modern dependency system (`MODULE.bazel`).
- **gazelle** — auto-generates and maintains BUILD files for Go.
- **Hermetic** — action whose outputs depend only on declared inputs.
- **Label** — Bazel's identifier for a target (`//apps/payments:image`).
- **mise** — polyglot version manager pinning toolchain versions.
- **Profile** (Compose) — named subset of services to bring up selectively.
- **Target** — buildable or testable unit declared in a BUILD file.

---

*Living document. Changes via PR. Material changes require platform team approval.*
