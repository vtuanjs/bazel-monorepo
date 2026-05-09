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
│   ├── admin/                         # TS: Internal admin UI
│   ├── api-gateway/                   # Go: HTTP gateway
│   ├── payments/                      # Go: Payments service
│   ├── billing/                       # Go: Billing service
│   ├── identity/                      # Go: Identity service
│   ├── auth-service/                  # Go: Auth/token service
│   ├── notifications/                 # Go: Notification dispatcher
│   └── search/                        # Go: Search service
│
├── libs/                              # Shared libraries (no entry points)
│   ├── ts/
│   │   ├── ui/                        # React component library
│   │   ├── api-client/                # Generated TS client (committed)
│   │   └── util/                      # Shared TS utilities
│   └── go/
│       ├── pkg-auth/                  # Auth primitives (consumed by services)
│       ├── pkg-payments-client/       # Payments client wrapper
│       ├── pkg-telemetry/             # Logging, tracing, metrics
│       ├── pkg-database/              # DB connection helpers
│       └── pkg-testutil/              # Test utilities
│
├── proto/                             # Protocol Buffers contracts
│   ├── payments/v1/
│   │   ├── payments.proto
│   │   └── BUILD.bazel
│   ├── identity/v1/
│   ├── notifications/v1/
│   ├── search/v1/
│   ├── BUILD.bazel
│   ├── buf.yaml
│   └── buf.gen.ts.yaml
│
├── deploy/terraform/                             # Terraform (NOT under Bazel)
│   ├── modules/
│   │   ├── eks-cluster/
│   │   ├── rds-postgres/
│   │   ├── service-deployment/
│   │   └── vpc/
│   ├── envs/
│   │   ├── prod/
│   │   ├── staging/
│   │   └── dev/
│   ├── services/                      # Per-service deployment configs
│   │   ├── payments/
│   │   ├── identity/
│   │   └── notifications/
│   ├── .terraform-version
│   └── .tflint.hcl
│
├── tools/                             # Build helpers, scripts, custom rules
│   └── bazel/
│
├── docs/
│   ├── architecture.md                # This file
│   ├── ONBOARDING.md
│   ├── LOCAL_DEVELOPMENT.md
│   ├── TEAM_OPERATIONS.md
│   ├── teams/                         # Per-team runbooks
│   │   ├── payments.md
│   │   ├── identity.md
│   │   ├── messaging.md
│   │   └── search.md
│   └── adr/                           # Architecture Decision Records
│
├── scripts/
│   ├── onboard.sh
│   └── deploy.sh
│
├── .github/
│   ├── workflows/
│   │   ├── apps.yml                   # Bazel build/test/deploy
│   │   └── infra.yml                  # Terraform plan/apply
│   └── CODEOWNERS
│
├── MODULE.bazel                       # Bzlmod dependencies
├── BUILD.bazel                        # Root, with gazelle config
├── .bazelrc
├── .bazelversion
├── .bazelignore
├── go.mod
├── go.sum
├── package.json                       # pnpm workspace root
├── pnpm-workspace.yaml
├── tsconfig.base.json
├── docker-compose.yml                 # Local dev orchestration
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
| Production image | `registry.vtuanjsorg.com/<service>:<sha>` | `registry.vtuanjsorg.com/payments:abc123` |
| Terraform module | kebab-case | `deploy/terraform/modules/rds-postgres` |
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

## 7. Infrastructure (Terraform)

Terraform lives in `deploy/terraform/`. Bazel does not see it.

### 7.1 Structure

```
deploy/terraform/
├── modules/                          # Reusable, parameterized modules
│   ├── service-deployment/           # K8s deployment shape for any service
│   ├── eks-cluster/
│   ├── rds-postgres/
│   └── vpc/
├── envs/
│   ├── prod/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   ├── outputs.tf
│   │   ├── backend.tf
│   │   └── terraform.tfvars
│   ├── staging/
│   └── dev/
├── services/                         # Per-service overlays
│   ├── payments/
│   ├── identity/
│   └── notifications/
└── .terraform-version
```

### 7.2 State backend (per environment)

```hcl
# deploy/terraform/envs/<env>/backend.tf
terraform {
  required_version = ">= 1.9.0"
  backend "s3" {
    bucket         = "vtuanjsorg-tf-state-<env>"
    key            = "<env>/terraform.tfstate"
    region         = "us-east-1"
    dynamodb_table = "vtuanjsorg-tf-locks"
    encrypt        = true
  }
  required_providers {
    aws        = { source = "hashicorp/aws",        version = "~> 5.0" }
    kubernetes = { source = "hashicorp/kubernetes", version = "~> 2.0" }
    helm       = { source = "hashicorp/helm",       version = "~> 2.0" }
  }
}
```

### 7.3 Service deployment module

Defines K8s shape; image tag is updated by deploy pipeline, never Terraform.

```hcl
# deploy/terraform/modules/service-deployment/main.tf
resource "kubernetes_deployment" "this" {
  metadata {
    name      = var.service_name
    namespace = var.namespace
  }
  spec {
    replicas = var.replicas
    selector { match_labels = { app = var.service_name } }
    template {
      metadata { labels = { app = var.service_name } }
      spec {
        container {
          name  = var.service_name
          image = "${var.image_repo}:placeholder"
          # ... ports, resources, env, probes ...
          lifecycle {
            ignore_changes = [image]   # CRITICAL: deploy pipeline owns this
          }
        }
      }
    }
  }
}
```

### 7.4 Terraform → deploy pipeline handoff

Terraform writes operational outputs to SSM Parameter Store. Deploy pipeline reads from SSM. No direct coupling between Bazel and Terraform.

```hcl
resource "aws_ssm_parameter" "registry_url" {
  name  = "/vtuanjsorg/<env>/registry_url"
  type  = "String"
  value = aws_ecr_repository.main.repository_url
}

resource "aws_ssm_parameter" "cluster_name" {
  name  = "/vtuanjsorg/<env>/cluster_name"
  type  = "String"
  value = module.eks.cluster_name
}
```

---

## 8. CI/CD

Two parallel pipelines, triggered by path filters.

### 8.1 apps.yml — Bazel pipeline

```yaml
name: Apps (Bazel)

on:
  pull_request:
    paths-ignore: ['deploy/terraform/**']
  push:
    branches: [main]
    paths-ignore: ['deploy/terraform/**']

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - uses: jdx/mise-action@v2
      - uses: bazelbuild/setup-bazelisk@v3
      - run: bazel test --config=ci //...

  deploy:
    needs: test
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    permissions: { contents: read, id-token: write }
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - uses: jdx/mise-action@v2
      - uses: bazelbuild/setup-bazelisk@v3
      - uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: ${{ vars.DEPLOY_ROLE }}
          aws-region: us-east-1

      - id: affected
        run: |
          LAST_SHA=$(gh api /repos/${{ github.repository }}/deployments \
            --jq '.[0].sha' || echo "${{ github.event.before }}")
          CHANGED=$(git diff --name-only $LAST_SHA HEAD)
          CHANGED_TARGETS=$(echo "$CHANGED" \
            | xargs -I{} bazel query "{}" 2>/dev/null \
            | sort -u | tr '\n' ' ')
          AFFECTED=$(bazel query \
            "kind('oci_push', rdeps(//..., set($CHANGED_TARGETS)))" \
            --output=label 2>/dev/null | tr '\n' ' ')
          echo "targets=$AFFECTED" >> $GITHUB_OUTPUT

      - name: Push images
        if: steps.affected.outputs.targets != ''
        run: |
          for target in ${{ steps.affected.outputs.targets }}; do
            bazel run --config=ci "$target" -- --tag=${{ github.sha }}
          done

      - name: Deploy services
        if: steps.affected.outputs.targets != ''
        run: |
          for target in ${{ steps.affected.outputs.targets }}; do
            SERVICE=$(echo "$target" | sed 's|//apps/\([^:]*\):.*|\1|')
            kubectl set image deployment/$SERVICE \
              $SERVICE=registry.vtuanjsorg.com/$SERVICE:${{ github.sha }} \
              -n production
            kubectl rollout status deployment/$SERVICE -n production --timeout=5m
          done
```

### 8.2 infra.yml — Terraform pipeline

```yaml
name: Infrastructure

on:
  pull_request:
    paths: ['deploy/terraform/**']
  push:
    branches: [main]
    paths: ['deploy/terraform/**']

jobs:
  detect:
    runs-on: ubuntu-latest
    outputs:
      envs: ${{ steps.changed.outputs.envs }}
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - id: changed
        run: |
          CHANGED=$(git diff --name-only origin/main HEAD)
          ENVS=()
          for env in deploy/terraform/envs/*/; do
            NAME=$(basename "$env")
            if echo "$CHANGED" | grep -qE "^deploy/terraform/envs/$NAME/|^deploy/terraform/modules/|^deploy/terraform/services/"; then
              ENVS+=("$NAME")
            fi
          done
          echo "envs=$(printf '%s\n' "${ENVS[@]}" | jq -R . | jq -sc .)" >> $GITHUB_OUTPUT

  validate:
    needs: detect
    runs-on: ubuntu-latest
    strategy:
      matrix: { env: ${{ fromJson(needs.detect.outputs.envs) }} }
    steps:
      - uses: actions/checkout@v4
      - uses: jdx/mise-action@v2
      - run: terraform fmt -check -recursive deploy/terraform/
      - run: terraform -chdir=deploy/terraform/envs/${{ matrix.env }} init -backend=false
      - run: terraform -chdir=deploy/terraform/envs/${{ matrix.env }} validate
      - run: tflint --recursive --config=$(pwd)/deploy/terraform/.tflint.hcl
      - uses: aquasecurity/tfsec-action@v1
        with: { working_directory: deploy/terraform/envs/${{ matrix.env }} }

  plan:
    needs: [detect, validate]
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    permissions: { contents: read, pull-requests: write, id-token: write }
    strategy:
      matrix: { env: ${{ fromJson(needs.detect.outputs.envs) }} }
    steps:
      - uses: actions/checkout@v4
      - uses: jdx/mise-action@v2
      - uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: ${{ vars.TF_PLAN_ROLE }}
          aws-region: us-east-1
      - run: terraform -chdir=deploy/terraform/envs/${{ matrix.env }} init
      - id: plan
        run: |
          terraform -chdir=deploy/terraform/envs/${{ matrix.env }} plan -no-color -out=tfplan | tee plan.txt
          { echo "plan<<EOF"; cat plan.txt; echo "EOF"; } >> $GITHUB_OUTPUT
      - uses: actions/github-script@v7
        with:
          script: |
            const plan = `${{ steps.plan.outputs.plan }}`;
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: `### Terraform Plan: \`${{ matrix.env }}\`\n\n\`\`\`\n${plan}\n\`\`\``
            });

  apply:
    needs: detect
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    environment: ${{ matrix.env }}
    permissions: { contents: read, id-token: write }
    strategy:
      max-parallel: 1
      matrix: { env: ${{ fromJson(needs.detect.outputs.envs) }} }
    steps:
      - uses: actions/checkout@v4
      - uses: jdx/mise-action@v2
      - uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: ${{ vars.TF_APPLY_ROLE }}
          aws-region: us-east-1
      - run: terraform -chdir=deploy/terraform/envs/${{ matrix.env }} init
      - run: terraform -chdir=deploy/terraform/envs/${{ matrix.env }} apply -auto-approve
```

---

## 9. Multi-Team Ownership

### 9.1 CODEOWNERS

`.github/CODEOWNERS` is the single source of truth for ownership. Every PR auto-routes for review.

```
# Default: platform team owns anything not explicitly claimed
*                                       @vtuanjsorg/platform

# Apps
/apps/web/                              @vtuanjsorg/frontend
/apps/admin/                            @vtuanjsorg/frontend
/apps/api-gateway/                      @vtuanjsorg/platform
/apps/payments/                         @vtuanjsorg/payments
/apps/billing/                          @vtuanjsorg/payments
/apps/identity/                         @vtuanjsorg/identity
/apps/auth-service/                     @vtuanjsorg/identity
/apps/notifications/                    @vtuanjsorg/messaging
/apps/search/                           @vtuanjsorg/search

# Shared libraries
/libs/ts/ui/                            @vtuanjsorg/frontend
/libs/ts/api-client/                    @vtuanjsorg/platform
/libs/ts/util/                          @vtuanjsorg/platform
/libs/go/pkg-auth/                      @vtuanjsorg/identity
/libs/go/pkg-payments-client/           @vtuanjsorg/payments
/libs/go/pkg-telemetry/                 @vtuanjsorg/platform
/libs/go/pkg-database/                  @vtuanjsorg/platform
/libs/go/pkg-testutil/                  @vtuanjsorg/platform

# Proto: dual ownership (producer + frontend consumer)
/proto/payments/                        @vtuanjsorg/payments @vtuanjsorg/frontend
/proto/identity/                        @vtuanjsorg/identity @vtuanjsorg/frontend
/proto/notifications/                   @vtuanjsorg/messaging @vtuanjsorg/frontend
/proto/search/                          @vtuanjsorg/search @vtuanjsorg/frontend

# Infrastructure
/deploy/terraform/modules/                         @vtuanjsorg/platform
/deploy/terraform/envs/                            @vtuanjsorg/platform
/deploy/terraform/services/payments/               @vtuanjsorg/payments @vtuanjsorg/platform
/deploy/terraform/services/identity/               @vtuanjsorg/identity @vtuanjsorg/platform
/deploy/terraform/services/notifications/          @vtuanjsorg/messaging @vtuanjsorg/platform
/deploy/terraform/services/search/                 @vtuanjsorg/search @vtuanjsorg/platform

# Build system & CI
/MODULE.bazel                           @vtuanjsorg/platform
/.bazelrc                               @vtuanjsorg/platform
/.bazelversion                          @vtuanjsorg/platform
/.github/workflows/                     @vtuanjsorg/platform
/tools/                                 @vtuanjsorg/platform
/mise.toml                              @vtuanjsorg/platform
/Justfile                               @vtuanjsorg/platform
/docker-compose.yml                     @vtuanjsorg/platform

# Team docs (each team owns their own)
/docs/teams/payments.md                 @vtuanjsorg/payments
/docs/teams/identity.md                 @vtuanjsorg/identity
/docs/teams/messaging.md                @vtuanjsorg/messaging
/docs/teams/search.md                   @vtuanjsorg/search

# Architecture (platform-gated)
/docs/architecture.md                   @vtuanjsorg/platform
/docs/adr/                              @vtuanjsorg/platform
```

Branch protection requires:
- Code owner approval on every PR.
- Status checks pass.
- No force-push to main.

### 9.2 Cross-team contracts

- All cross-team in-process dependencies are **shared libraries** with documented stability commitments (`libs/go/pkg-auth`, `libs/go/pkg-payments-client`).
- All cross-team **runtime** communication is via gRPC defined in `proto/`.
- Breaking changes in shared libs or proto require coordinated migration.
- ADRs in `docs/adr/` document cross-cutting decisions.

### 9.3 Platform team responsibilities

- Build system (Bazel), CI workflows, deploy infrastructure.
- Shared platform libraries (`pkg-telemetry`, `pkg-database`, `pkg-testutil`).
- API gateway and cross-cutting concerns.
- Architectural conventions and ADR review.
- Removing themselves from the critical path via tooling and self-service.

The platform team is **not** a gatekeeper for product work. Product teams own their domain and ship independently.

---

## 10. Local Development Model

Three layers, run differently:

| Layer | What | How | Frequency of change |
|---|---|---|---|
| Infrastructure | Postgres, Redis, NATS | Docker Compose, always on | Rare |
| Dependency services | Other teams' services you don't edit today | Docker Compose with locally-built images | Daily/weekly rebuilds |
| Work-in-progress | The 1–2 services you're editing | Bazel native | Every code change |

Detailed setup in `LOCAL_DEVELOPMENT.md`.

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
6. Add Terraform service config in `deploy/terraform/services/<name>/`.
7. Update CODEOWNERS with the owning team.
8. Add to `docker-compose.yml` with appropriate profile.
9. Add to `Justfile` team build recipe.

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
- CI runs `kubectl set image` to roll out.
- Terraform owns deployment shape; never updates image tag.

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
