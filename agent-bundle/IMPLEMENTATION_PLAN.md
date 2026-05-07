# Implementation Plan for Coding Agent

**Purpose:** Step-by-step plan for a coding agent (Claude Code, Cursor, Devin, etc.) to bootstrap the polyglot monorepo.

**Required reading before starting:** All four documents in this bundle:
- `architecture.md` — authoritative architecture specification
- `ONBOARDING.md` — new engineer setup procedure
- `LOCAL_DEVELOPMENT.md` — daily development patterns
- `TEAM_OPERATIONS.md` — multi-team coordination

**How to use this plan:** Give the agent ALL four documents above, plus this plan. Then paste sections of this plan into the agent one phase at a time. Verify each phase before moving on.

---

## Pre-flight: Decisions you must make first

Fill in these values before starting. The agent uses them throughout.

```yaml
# ──────────── REPLACE BEFORE STARTING ────────────

organization:
  name: acme                              # → your org slug (lowercase, no spaces)
  github_org: acme                        # → your GitHub org name
  registry: registry.acme.com             # → your container registry
  cloud: aws                              # → aws | gcp | azure

teams:
  - handle: platform                      # Always required
  - handle: payments
  - handle: identity
  - handle: frontend
  # Add more as needed

initial_services:
  go:
    - name: api-gateway
      team: platform
    - name: payments
      team: payments
    - name: identity
      team: identity
  ts:
    - name: web
      team: frontend
      framework: nextjs                   # nextjs | vite

initial_proto:
  - domain: payments
    version: v1
  - domain: identity
    version: v1

infrastructure:
  region: us-east-1                       # → your cloud region
  state_bucket: acme-tf-state             # → S3 bucket for Terraform state
  state_lock_table: acme-tf-locks         # → DynamoDB table for state locking
  environments:
    - dev
    - staging
    - prod

toolchain_versions:
  go: "1.22.5"
  node: "20.11.1"
  pnpm: "9.1.0"
  bazelisk: "1.20.0"
  bazel: "7.4.0"
  terraform: "1.9.0"
  buf: "1.34.1"
  golangci_lint: "1.59.1"
  just: "1.34.0"
```

---

## Master prompt (paste this first, with all docs attached)

```
You are bootstrapping a polyglot monorepo. I am providing you with five
documents:

1. architecture.md — the authoritative specification
2. ONBOARDING.md — to be placed at docs/ONBOARDING.md
3. LOCAL_DEVELOPMENT.md — to be placed at docs/LOCAL_DEVELOPMENT.md
4. TEAM_OPERATIONS.md — to be placed at docs/TEAM_OPERATIONS.md
5. IMPLEMENTATION_PLAN.md — this plan

Read all five before acting. After reading, confirm understanding by
summarizing in 5 bullet points:
- Directory layout
- Build system and tooling
- Local development model
- Ownership model
- Deploy strategy

Then wait for me to give you Phase 1.

Constraints throughout all phases:
- Use bzlmod (MODULE.bazel), never WORKSPACE.
- Use rules_oci, never rules_docker.
- Use aspect_rules_js for TypeScript, never the deprecated rules_nodejs.
- All Go imports use github.com/{org}/...; all TS packages start with @{org}/.
- After adding any Go imports, run `bazel run //:gazelle`.
- Never write deploy logic in BUILD files or Terraform; only in CI workflows
  and deploy scripts.
- Never commit generated proto Go code; always commit generated proto TS code.
- Each service has its own database/schema and own migrations.
- Container image tags in production: full git SHA. Local images: :local.

When the plan says "use the content from architecture.md §X", read that
section directly from the architecture.md document I provided. The plan
references it by section number; do not invent content.

Run only one phase at a time. After each phase:
1. Summarize what you did.
2. List the verification commands I should run.
3. Wait for my approval before continuing.

Do not skip phases. Do not run multiple phases at once. Do not write code
before I approve the phase.
```

---

## Phase 1: Foundation

**Goal:** Empty but properly configured monorepo. No application code yet.

### Tasks

```
Phase 1: Foundation

Create the following files at the repo root.

1. .gitignore
   Standard ignores for Go, Node, Terraform, IDE, OS files.
   Bazel: bazel-*, .bazel-cache/
   Specific: docker-compose.override.yml, *.tfstate*, .terraform/

2. .bazelversion
   Contains: {bazel_version} (from toolchain_versions)

3. .bazelignore
   infra/
   .terraform/
   node_modules/
   .next/
   dist/

4. .bazelrc
   Use the exact content from architecture.md §4.2.
   Replace cache.acme.internal with: cache.{org}.internal

5. MODULE.bazel
   Use the template from architecture.md §4.1.
   Module name: {org}
   Tool versions per the toolchain_versions section in pre-flight decisions.

6. BUILD.bazel (root)
   Use the template from architecture.md §4.3.
   gazelle:prefix github.com/{org}

7. mise.toml
   Include all tools listed in architecture.md §3, with versions from
   toolchain_versions:
   - go, node, pnpm, bazelisk, terraform, buf, golangci-lint, just

8. go.mod
   module github.com/{org}
   go {go_version}

9. package.json (root)
   {
     "name": "{org}-monorepo",
     "private": true,
     "workspaces": ["apps/*", "libs/ts/*"],
     "packageManager": "pnpm@{pnpm_version}"
   }

10. pnpm-workspace.yaml
    packages:
      - "apps/*"
      - "libs/ts/*"

11. tsconfig.base.json
    Strict TypeScript settings appropriate for Next.js + library setup.
    paths mapping: "@{org}/*": ["libs/ts/*/src", "libs/ts/*/src/index.ts"]

12. README.md
    Brief overview, quickstart commands, links to docs/.
    Use the structure from the existing README pattern in the docs.

13. docker-compose.yml (skeleton)
    Infrastructure services only at this phase:
    - postgres:16 with POSTGRES_DB=acme, persistent volume
    - redis:7
    - nats:latest
    No application services yet — those come in Phase 2+.

14. Justfile
    Universal recipes only at this stage:
    - deps: docker compose up -d
    - down: docker compose --profile full down
    - ps: docker compose ps
    - logs SERVICE: docker compose logs -f {{SERVICE}}
    - doctor: ./scripts/doctor.sh
    - check: bazel run //:gazelle && bazel build //... && bazel test //...
    Build/team recipes added in later phases.

15. scripts/onboard.sh (executable)
    Bootstrap script that:
    - Verifies mise is installed; prints install instructions if not
    - Runs `mise install`
    - Runs `pnpm install`
    - Runs `bazel info` to initialize Bazel
    - Runs `bazel run //:gazelle`
    - Verifies Docker daemon is running
    - Prompts for registry login (`docker login {registry}`)
    - Runs `docker compose pull` for infrastructure images
    - Prints clear next-steps

16. scripts/doctor.sh (executable)
    Health check that verifies and prints PASS/FAIL for:
    - mise activated; all tools at correct versions
    - go, node, pnpm, bazel, terraform, buf in PATH
    - Docker daemon running
    - Registry login active
    - `bazel query //...` succeeds
    Exit non-zero if any FAIL.

17. .github/CODEOWNERS
    Use the structure from architecture.md §9.1, but ONLY include paths
    that exist at the end of Phase 1:
    - * @{org}/platform
    - /MODULE.bazel @{org}/platform
    - /.bazelrc @{org}/platform
    - /.bazelversion @{org}/platform
    - /.github/workflows/ @{org}/platform
    - /tools/ @{org}/platform
    - /mise.toml @{org}/platform
    - /Justfile @{org}/platform
    - /docker-compose.yml @{org}/platform
    - /docs/architecture.md @{org}/platform
    Add more entries in later phases as files are created.

18. docs/architecture.md
    COPY THE FULL CONTENT of architecture.md (the document I provided).
    Replace 'acme' with {org} throughout.

19. docs/ONBOARDING.md
    COPY THE FULL CONTENT of ONBOARDING.md (the document I provided).
    Replace 'acme' with {org} throughout.

20. docs/LOCAL_DEVELOPMENT.md
    COPY THE FULL CONTENT of LOCAL_DEVELOPMENT.md (the document I provided).
    Replace 'acme' with {org} throughout.

21. docs/TEAM_OPERATIONS.md
    COPY THE FULL CONTENT of TEAM_OPERATIONS.md (the document I provided).
    Replace 'acme' with {org} throughout.

22. docs/teams/.gitkeep
    Empty placeholder. Per-team runbooks added in Phase 8.

23. docs/adr/0001-initial-architecture.md
    Document the initial architecture decisions.
    Status: Accepted
    Reference: Bazel as build system, Terraform for IaC, Go + TS as languages,
    proto contracts, mise for toolchain, multi-team CODEOWNERS model.
    Date: {current_date}

Do NOT create at this phase:
- Any apps/* directories
- Any libs/* directories
- Any proto/ directories
- Any infra/ directories
- Any team-specific files

After completion:
1. Summarize files created.
2. List the verification commands below for me to run.
```

### Verification

```bash
mise install
mise list                                # All tools at pinned versions
./scripts/doctor.sh                      # All green
bazel info                               # Outputs workspace info
bazel query //...                        # Empty result OK (no targets yet)
docker compose up -d                     # Postgres, Redis, NATS start
docker compose ps                        # All three running
docker compose down
just doctor                              # All green
```

---

## Phase 2: First Go service (api-gateway)

**Goal:** One Go service builds, runs, and produces a local container image.

### Tasks

```
Phase 2: First Go service

Create apps/api-gateway/ following the Go service template in
architecture.md §5.1 exactly.

1. apps/api-gateway/cmd/api-gateway/main.go
   Per the contract in architecture.md §5.1.
   - Service name: "api-gateway"
   - Listens on port 8080
   - Endpoints: GET /health, GET /ready (both return 200)
   - Graceful shutdown on SIGTERM/SIGINT
   - Uses signal.NotifyContext per the template

2. apps/api-gateway/internal/config/config.go
   Loads env vars: PORT (default 8080), LOG_LEVEL, ENV, AUTO_MIGRATE.
   Returns a Config struct.

3. apps/api-gateway/internal/handlers/server.go
   - func NewServer(cfg *config.Config) *Server
   - func (s *Server) Run(ctx context.Context) error
   - Routes /health and /ready

4. apps/api-gateway/internal/handlers/server_test.go
   One test per handler using net/http/httptest.

5. apps/api-gateway/README.md
   Service purpose, owner (@{org}/platform), local dev commands.

6. Run: bazel run //:gazelle
   This generates BUILD.bazel files for the Go targets.

7. Manually edit apps/api-gateway/BUILD.bazel to add the container targets
   per architecture.md §5.1 "BUILD.bazel additions":
   - load statements for rules_oci, rules_pkg
   - pkg_tar named "binary_layer"
   - oci_image named "image"
   - oci_load named "load" with repo_tags = ["{org}/api-gateway:local"]
   - oci_push named "push" with repository = "{registry}/api-gateway"

8. Update docker-compose.yml to add api-gateway service:
   - image: {org}/api-gateway:local
   - profiles: ["gateway", "platform", "full"]
   - ports: ["8080:8080"]
   - depends_on: [postgres, redis]

9. Update Justfile to add:
   - build-platform: bazel run //apps/api-gateway:load
   - platform-dev: deps build-platform; docker compose --profile platform up -d
     followed by an echo telling the user how to run the service natively

10. Update .github/CODEOWNERS:
    Add: /apps/api-gateway/    @{org}/platform

11. Create .github/workflows/apps.yml (basic version, deploy comes in Phase 7):
    - Triggers: pull_request, push to main
    - Path filter: ignore infra/**
    - Job test: setup mise, setup bazel, run `bazel test //...`
    No deploy job yet.

After completion:
1. Summarize files created/modified.
2. List the verification commands.
```

### Verification

```bash
bazel build //apps/api-gateway/...
bazel test //apps/api-gateway/...

# Run natively
bazel run //apps/api-gateway/cmd/api-gateway &
sleep 1
curl http://localhost:8080/health        # Should return 200
curl http://localhost:8080/ready         # Should return 200
kill %1

# Build local image
bazel run //apps/api-gateway:load
docker images | grep api-gateway         # Shows {org}/api-gateway:local

# Run via compose
just platform-dev
sleep 3
curl http://localhost:8080/health        # Should return 200
just down
```

---

## Phase 3: First TypeScript app (web)

**Goal:** One Next.js app runs locally with a shared UI library.

### Tasks

```
Phase 3: First TypeScript app

1. Create libs/ts/ui/ as a basic React component library:
   - libs/ts/ui/package.json:
     name: @{org}/ui, private: true, version: 0.0.0
     main: src/index.ts, types: src/index.ts
     peerDependencies: react ^18, react-dom ^18
   - libs/ts/ui/tsconfig.json (extends ../../../tsconfig.base.json)
   - libs/ts/ui/src/index.ts (export Button)
   - libs/ts/ui/src/Button.tsx (basic React component with props)
   - libs/ts/ui/BUILD.bazel using aspect_rules_ts ts_project per the
     library template in architecture.md §5.3

2. Create apps/web/ as a minimal Next.js 14 app:
   - apps/web/package.json:
     - name: @{org}/web, private: true
     - scripts: dev (next dev), build (next build), start (next start),
       lint (next lint), typecheck (tsc --noEmit)
     - dependencies: next ^14, react ^18, react-dom ^18,
       @{org}/ui: workspace:*
     - devDependencies: typescript, @types/react, @types/react-dom
   - apps/web/tsconfig.json (extends ../../tsconfig.base.json)
   - apps/web/next.config.js (default config)
   - apps/web/src/app/layout.tsx (basic Next.js 14 app router layout)
   - apps/web/src/app/page.tsx (homepage importing Button from @{org}/ui)
   - apps/web/BUILD.bazel per architecture.md §5.2 (aspect_rules_ts based)
   - apps/web/README.md

3. Run pnpm install to update lockfile.

4. Update Justfile to add:
   - frontend-dev: deps; @echo "Now run: cd apps/web && pnpm dev"

5. Update .github/CODEOWNERS:
   - /apps/web/         @{org}/frontend
   - /libs/ts/ui/       @{org}/frontend

6. Update .github/workflows/apps.yml:
   - Add a step before the bazel test: pnpm install, then
     `pnpm --filter=@{org}/web typecheck`

NOTE on Bazel + TypeScript: aspect_rules_js + aspect_rules_ts is
the modern path but is more complex than native pnpm. If Bazel TS targets
fail to build, document it and proceed using native pnpm for TS development
and CI. The architecture allows this hybrid path explicitly.

After completion:
1. Summarize files created/modified.
2. List verification commands.
3. Note any Bazel TS issues encountered.
```

### Verification

```bash
pnpm install
pnpm --filter=@{org}/web typecheck
pnpm --filter=@{org}/web build

# Run dev server
cd apps/web
pnpm dev &
sleep 3
curl -I http://localhost:3000            # Should return 200
kill %1
cd ../..

# Optional: try Bazel TS build
bazel build //apps/web/... || echo "Bazel TS deferred; pnpm is primary path"
```

---

## Phase 4: Proto contracts

**Goal:** Define one proto contract; both Go and TS clients work end-to-end.

### Tasks

```
Phase 4: Proto layer

Follow the proto setup in architecture.md §6 exactly.

1. Create proto/ root structure:
   - proto/buf.yaml (use the exact content from architecture.md §6.4)
   - proto/buf.gen.ts.yaml (use the exact content from architecture.md §6.5)
   - proto/BUILD.bazel (root, with rules_buf integration for breaking checks)

2. Create the first proto contract: proto/payments/v1/payments.proto
   Per the template in architecture.md §6.2:
   - syntax = "proto3"
   - package {org}.payments.v1
   - option go_package = "github.com/{org}/proto/payments/v1;paymentsv1"
   - service PaymentsService with methods:
     - rpc GetPayment(GetPaymentRequest) returns (GetPaymentResponse)
     - rpc ListPayments(ListPaymentsRequest) returns (ListPaymentsResponse)
   - message Payment with: id, amount_cents, currency, status, created_at
   - Request/Response messages for each RPC

3. Create proto/payments/v1/BUILD.bazel
   Use the exact template from architecture.md §6.3:
   - proto_library
   - go_proto_library
   - buf_lint_test
   - buf_breaking_test

4. Verify Go codegen:
   bazel build //proto/payments/v1:payments_go_proto

5. Verify TS codegen:
   cd proto && buf generate --template buf.gen.ts.yaml
   This produces files in libs/ts/api-client/src/gen/

6. Create libs/ts/api-client/ to wrap generated TS code:
   - libs/ts/api-client/package.json:
     name: @{org}/api-client, private: true
     dependencies: @bufbuild/protobuf, @connectrpc/connect, @connectrpc/connect-web
   - libs/ts/api-client/tsconfig.json
   - libs/ts/api-client/src/index.ts (re-exports from gen/)
   - libs/ts/api-client/.gitignore (empty; we DO commit gen/)
   - libs/ts/api-client/BUILD.bazel

7. Update apps/web:
   - Add @{org}/api-client: workspace:* to dependencies
   - In apps/web/src/app/page.tsx, import a Payment type from
     @{org}/api-client (just to verify the chain works)

8. Update apps/api-gateway:
   - Import the generated Go proto package
   - Add a stub gRPC handler that returns a Payment (no real implementation,
     just verifies imports work)

9. Run bazel run //:gazelle to update Go BUILD files for the new imports.

10. Commit the generated TS files (libs/ts/api-client/src/gen/*).
    Do NOT commit generated Go files (Bazel produces them on demand).

11. Update .github/CODEOWNERS:
    - /proto/payments/      @{org}/payments @{org}/frontend
    - /libs/ts/api-client/  @{org}/platform

12. Update .github/workflows/apps.yml:
    - Add `bazel test //proto/...` (runs lint and breaking checks)
    - Add a step that regenerates TS proto and verifies no diff:
      cd proto && buf generate --template buf.gen.ts.yaml
      git diff --exit-code libs/ts/api-client/src/gen/

After completion:
1. Summarize files created/modified.
2. List verification commands.
```

### Verification

```bash
bazel build //proto/...
bazel test //proto/...

bazel build //apps/api-gateway/...
bazel test //apps/api-gateway/...

pnpm install
pnpm --filter=@{org}/web typecheck

# Regeneration is no-op
cd proto && buf generate --template buf.gen.ts.yaml
git diff --exit-code libs/ts/api-client/src/gen/
```

---

## Phase 5: Database migrations

**Goal:** Migration pattern with goose, embedded in service binary.

### Tasks

```
Phase 5: Database migrations

1. Add goose dependency to go.mod:
   - github.com/pressly/goose/v3
   Run: go mod tidy

2. Create libs/go/pkg-database/:
   - libs/go/pkg-database/database.go: Connect(cfg) → *sql.DB
   - libs/go/pkg-database/migrate.go: Run(db *sql.DB, fs embed.FS, dir string) error
     using goose with advisory locks for safe concurrency
   - libs/go/pkg-database/database_test.go (basic test)
   - Run bazel run //:gazelle

3. Add migration support to apps/api-gateway:
   - apps/api-gateway/internal/migrations/embed.go:
     package migrations
     import "embed"
     //go:embed sql/*.sql
     var FS embed.FS
   - apps/api-gateway/internal/migrations/sql/0001_initial.up.sql:
     -- +goose Up
     CREATE TABLE IF NOT EXISTS health_check (
       id SERIAL PRIMARY KEY,
       checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
     );
   - apps/api-gateway/internal/migrations/sql/0001_initial.down.sql:
     -- +goose Down
     DROP TABLE IF EXISTS health_check;

4. Update apps/api-gateway/cmd/api-gateway/main.go:
   - If len(os.Args) > 1 && os.Args[1] == "migrate":
     run migrations using libs/go/pkg-database, then exit(0)
   - Else: optionally auto-migrate when AUTO_MIGRATE=true, then run server

5. Run bazel run //:gazelle to update BUILD files.
   Verify: bazel run //apps/api-gateway/cmd/api-gateway -- migrate

6. Create deploy/migrate-job.yaml.tmpl (K8s Job template):
   apiVersion: batch/v1
   kind: Job
   metadata:
     name: ${SERVICE_NAME}-migrate-${IMAGE_TAG}
     namespace: ${NAMESPACE}
   spec:
     backoffLimit: 0
     ttlSecondsAfterFinished: 86400
     template:
       spec:
         restartPolicy: Never
         containers:
         - name: migrate
           image: ${REGISTRY}/${SERVICE_NAME}:${IMAGE_TAG}
           args: ["migrate"]
           env:
           - name: DB_URL
             valueFrom:
               secretKeyRef:
                 name: ${SERVICE_NAME}-db
                 key: url

7. Create scripts/deploy-service.sh (executable):
   - Args: SERVICE_NAME, SHA, ENV
   - Sets NAMESPACE based on ENV
   - Generates Job YAML via envsubst, applies it
   - Waits for Job completion (kubectl wait)
   - On Job failure: print logs, exit 1
   - On Job success: kubectl set image to roll out the Deployment
   - Waits for rollout completion
   - On rollout failure: kubectl rollout undo, exit 1

8. Update docker-compose.yml:
   - Add api-gateway-migrate service:
     image: {org}/api-gateway:local
     command: ["/app/api-gateway", "migrate"]
     environment:
       DB_URL: postgresql://postgres:dev@postgres:5432/acme
     depends_on: [postgres]
     profiles: ["migrate", "platform", "full"]
     restart: "no"

9. Update Justfile:
   - migrate-local SERVICE: docker compose run --rm {{SERVICE}}-migrate
   - Or for the natively-run case: just deps; bazel run //apps/{{SERVICE}}/cmd/{{SERVICE}} -- migrate

10. Create docs/database-migrations.md covering:
    - Expand-contract rule (always backwards-compatible migrations)
    - Local development pattern (auto-migrate locally, K8s Job in production)
    - Dangerous migration handling (manual gate, separate runbook)
    - Each service owns its own database/schema/migrations
    - Cross-service data goes through proto APIs, never shared schemas

11. Update docs/architecture.md to reference docs/database-migrations.md
    (add a section pointer near §11 Risks).

12. Update .github/CODEOWNERS:
    - /libs/go/pkg-database/    @{org}/platform
    - /deploy/                  @{org}/platform
    - /docs/database-migrations.md  @{org}/platform

After completion:
1. Summarize files created/modified.
2. List verification commands.
```

### Verification

```bash
just deps                                # Postgres up
bazel run //apps/api-gateway/cmd/api-gateway -- migrate

# Verify table exists
docker compose exec postgres psql -U postgres -d acme -c "\dt"
# Should list: health_check

# Service uses the schema
bazel run //apps/api-gateway/cmd/api-gateway &
sleep 2
curl http://localhost:8080/health
kill %1

# Template renders
SERVICE_NAME=api-gateway IMAGE_TAG=test NAMESPACE=dev REGISTRY={registry} \
  envsubst < deploy/migrate-job.yaml.tmpl

# Deploy script syntax check
bash -n scripts/deploy-service.sh

just down
```

---

## Phase 6: Infrastructure (Terraform)

**Goal:** One environment (dev) with state backend; service-deployment module.

### Tasks

```
Phase 6: Terraform infrastructure

1. Create infra/.terraform-version (matching mise.toml: {terraform_version})

2. Create infra/.tflint.hcl with reasonable defaults:
   plugin "terraform" { ... }
   plugin "aws" { ... }

3. Create infra/modules/service-deployment/:
   - main.tf: K8s Deployment + Service + HPA per architecture.md §7.3
     CRITICAL: container image has lifecycle.ignore_changes = [image]
   - variables.tf: service_name, namespace, image_repo, replicas (default 2),
     cpu_limit (default "500m"), memory_limit (default "512Mi"), env (map)
   - outputs.tf: deployment_name, service_endpoint, service_port
   - README.md with usage example

4. Create infra/envs/dev/:
   - backend.tf:
     terraform {
       required_version = ">= 1.9.0"
       backend "s3" {
         bucket         = "{state_bucket}-dev"
         key            = "dev/terraform.tfstate"
         region         = "{region}"
         dynamodb_table = "{state_lock_table}"
         encrypt        = true
       }
       required_providers per architecture.md §7.2
     }
   - main.tf: provider config (aws, kubernetes); call to api-gateway service
   - variables.tf: env-specific
   - outputs.tf: empty for now
   - terraform.tfvars: env=dev, region={region}

5. Create infra/services/api-gateway/main.tf:
   module "deployment" {
     source = "../../modules/service-deployment"
     service_name = "api-gateway"
     namespace = var.namespace
     image_repo = "{registry}/api-gateway"
     # ... defaults from variables ...
   }

6. Create infra/README.md:
   - State management policy
   - How to run plan/apply locally for emergencies
   - Required AWS credentials and IAM roles
   - WARNING: do not run apply locally for production

7. Create .github/workflows/infra.yml per architecture.md §8.2 exactly:
   - Triggers on infra/** path only
   - Jobs: detect, validate, plan (on PR), apply (on push to main)
   - Apply uses environment-based manual approval gates

8. Update .github/CODEOWNERS:
   - /infra/modules/                @{org}/platform
   - /infra/envs/                   @{org}/platform
   - /infra/services/api-gateway/   @{org}/platform

9. Update Justfile to add:
   - tf-init ENV: terraform -chdir=infra/envs/{{ENV}} init
   - tf-plan ENV: terraform -chdir=infra/envs/{{ENV}} plan
   - tf-validate: terraform fmt -check -recursive infra/ &&
     tflint --recursive --config=$(pwd)/infra/.tflint.hcl

10. Create docs/setup-aws-iam.md documenting required IAM roles:
    - TF_PLAN_ROLE (read-only state + dry-run permissions)
    - TF_APPLY_ROLE (full write to managed resources)
    - DEPLOY_ROLE (ECR push, EKS access)
    These cannot be auto-created by the agent. User must set up.

After completion:
1. Summarize files created/modified.
2. List verification commands.
3. Note: phase 6 cannot fully verify without real AWS infrastructure.
```

### Verification

```bash
# Format and validate (no AWS needed)
terraform fmt -check -recursive infra/
tflint --recursive --config=$(pwd)/infra/.tflint.hcl

# Validate without backend (no AWS needed)
terraform -chdir=infra/envs/dev init -backend=false
terraform -chdir=infra/envs/dev validate

# Workflow YAML
yamllint .github/workflows/infra.yml || echo "yamllint optional"

# Full init (requires AWS state bucket and DynamoDB table to exist)
# terraform -chdir=infra/envs/dev init
# Skip if AWS not yet provisioned; document the gap.
```

---

## Phase 7: CI/CD with affected detection

**Goal:** Full pipeline that builds, tests, and deploys only affected services.

### Tasks

```
Phase 7: Full CI/CD pipeline

1. Update .github/workflows/apps.yml to the full pipeline per
   architecture.md §8.1 exactly. Key elements:
   - test job: bazel test //... (with proper Bazel cache config)
   - deploy job (main only):
     a. Compute affected via bazel query rdeps for oci_push targets
     b. For each affected service:
        - bazel run //apps/<svc>:push -- --tag=<sha>
        - Apply migrate Job and wait for completion
        - kubectl set image and wait for rollout
        - On any failure: kubectl rollout undo and exit 1

2. Create scripts/affected-services.sh (executable):
   - Args: BASE_SHA, HEAD_SHA
   - Uses bazel query to find affected oci_push targets
   - Outputs JSON array of service names to stdout
   - Used by the workflow to drive the deploy matrix

3. Create scripts/migrate-and-deploy.sh (executable):
   - Args: SERVICE_NAME, IMAGE_TAG, NAMESPACE
   - Wraps scripts/deploy-service.sh from Phase 5
   - Adds smoke test after rollout: curl /health on the service

4. Update Justfile:
   - deploy-affected ENV (DRY-RUN ONLY for safety):
     Lists what would be deployed; does not actually deploy.

5. Add a smoke-test job to .github/workflows/apps.yml:
   - Runs after each service rollout
   - Hits /health on the deployed service via cluster-internal DNS
   - Aborts subsequent steps on failure

6. Create docs/setup-ci-secrets.md documenting:
   - DEPLOY_ROLE: AWS IAM role assumable by GitHub Actions OIDC
   - REGISTRY_TOKEN: container registry credentials
   - KUBECONFIG: cluster access (or use IRSA + aws-auth)
   - GITHUB_TOKEN scopes needed
   These cannot be auto-created. User must configure in repo settings.

7. Update apps.yml to use OIDC (aws-actions/configure-aws-credentials with
   role-to-assume) rather than long-lived access keys.

After completion:
1. Summarize files created/modified.
2. List verification commands.
3. Note: full CI verification requires a real PR after merge to main.
```

### Verification

```bash
# Locally simulate affected detection
git checkout -b test-affected
echo "// touch" >> apps/api-gateway/cmd/api-gateway/main.go
git add . && git commit -m "test"
./scripts/affected-services.sh HEAD~1 HEAD
# Should output: ["api-gateway"]
git checkout - && git branch -D test-affected

# Workflow YAML validates
yamllint .github/workflows/apps.yml || echo "yamllint optional"

# Scripts pass syntax check
bash -n scripts/affected-services.sh
bash -n scripts/migrate-and-deploy.sh

# Full CI verification: open a real PR and merge to main.
```

---

## Phase 8: Multi-team scaffolding

**Goal:** Structure ready for multiple teams; example services per team.

### Tasks

```
Phase 8: Multi-team scaffolding

For each team in pre-flight teams config (skip platform, already done):

For PAYMENTS team:

1. Create apps/payments/ following the api-gateway template from Phase 2:
   - cmd/payments/main.go (port 8082)
   - internal/{handlers,domain,persistence,config}/
   - internal/migrations/sql/0001_initial.up.sql (creates payments table)
   - internal/migrations/sql/0001_initial.down.sql
   - BUILD.bazel with oci_image, oci_load, oci_push
   - README.md

2. Update docker-compose.yml:
   - Add payments service (image: {org}/payments:local, port 8082)
   - Add payments-migrate service
   - Profiles: ["payments", "team-payments", "full"]

3. Update Justfile:
   - build-team-payments: bazel run //apps/payments:load
   - payments-dev: deps build-team-payments build-team-identity;
     docker compose --profile team-payments --profile identity up -d

4. Create proto/payments/v1/payments.proto (already done in Phase 4 — verify
   it exists and consume it from apps/payments to demonstrate the pattern).

5. Create infra/services/payments/main.tf using service-deployment module.

6. Create docs/teams/payments.md per architecture.md TEAM_OPERATIONS pattern:
   - Owned services: payments, billing
   - Dependencies: identity, platform infra
   - Database/schema: payments DB
   - Local dev: just payments-dev; bazel run //apps/payments/cmd/payments

7. Create tools/dev/Procfile.payments-flow for overmind:
   payments:  bazel run //apps/payments/cmd/payments
   gateway:   bazel run //apps/api-gateway/cmd/api-gateway

8. Update .github/CODEOWNERS:
   - /apps/payments/                   @{org}/payments
   - /infra/services/payments/         @{org}/payments @{org}/platform
   - /docs/teams/payments.md           @{org}/payments

For IDENTITY team: repeat the above with these specifics:
- Service: apps/identity (port 8081)
- Library: libs/go/pkg-auth (token validation; consumed by other services)
  - Document stability commitment in libs/go/pkg-auth/README.md
- Procfile: tools/dev/Procfile.identity-flow

For FRONTEND team: already partially done in Phase 3.
- Verify apps/web exists and works
- Add docs/teams/frontend.md
- Update CODEOWNERS for frontend areas

Final consolidation:

9. Update master Justfile:
   - build-all: aggregates all team build recipes
   - all-dev: full backend + frontend instructions

10. Update top-level README.md with:
    - Team list and links to docs/teams/
    - Quick start for each team

11. Update .github/CODEOWNERS to its full form per architecture.md §9.1,
    now that all referenced paths exist.

12. Add docs/adr/0002-multi-team-monorepo.md documenting the team structure
    decisions: open code with CODEOWNERS routing, proto for cross-team
    contracts, platform-as-enabler model.

After completion:
1. Summarize files created per team.
2. List verification commands.
```

### Verification

```bash
# Each team can independently bring up their stack
just payments-dev
docker compose ps                        # Shows payments + identity services
just down

just identity-dev
docker compose ps
just down

# Run the full backend natively via overmind (if installed)
just deps
overmind start -f tools/dev/Procfile.payments-flow &
sleep 5
curl http://localhost:8082/health
curl http://localhost:8080/health
# Stop overmind: Ctrl+C in its terminal, or overmind quit
just down

# CODEOWNERS routes correctly (manual: open a test PR)
# A PR touching apps/payments/ should auto-request @{org}/payments review.
```

---

## Phase 9: Documentation finalization

**Goal:** Docs match reality; onboarding works end-to-end.

### Tasks

```
Phase 9: Documentation finalization

1. Audit all docs against the actual codebase:
   - Verify every code example compiles and runs
   - Verify every command in ONBOARDING.md and LOCAL_DEVELOPMENT.md works
   - Verify file paths and team names are consistent
   - Update any version numbers that drifted

2. Create CONTRIBUTING.md at repo root:
   - PR workflow summary
   - Branch naming convention
   - Conventional commits
   - Link to TEAM_OPERATIONS.md for cross-team work

3. Create SECURITY.md:
   - Vulnerability disclosure process
   - Security contact
   - Supported versions

4. Create CHANGELOG.md:
   - Initially empty; documented to be auto-updated
   - Link to release process

5. Run scripts/onboard.sh end-to-end on a clean directory.
   Document any friction encountered. Fix.

6. Open a test PR with a small change in apps/payments/:
   - Verify CODEOWNERS auto-requests @{org}/payments review
   - Verify CI runs and passes
   - Verify affected detection identifies only payments
   - Merge and verify deploy pipeline (if AWS configured)

7. Verify docs/teams/<each-team>.md exists and is reasonable.

8. Final ADR: docs/adr/0003-bootstrap-complete.md
   - Status: Accepted
   - Records the bootstrap completion
   - Lists known gaps (e.g., AWS not yet configured, third-team not added)
   - References the next steps

After completion:
1. Summarize the final state.
2. List the verification of the onboarding flow.
3. Document any remaining gaps for the user to address.
```

### Verification

The ultimate test: someone clones the repo on a fresh laptop and follows `docs/ONBOARDING.md`. They should reach a running service in under 2 hours. Document friction. Fix.

---

## After bootstrap: First real service

Once Phases 1–9 are done, prove the platform works for product code:

1. Pick a real product feature.
2. Implement it end-to-end:
   - Define the proto contract in proto/<domain>/v1/.
   - Implement the Go service handler.
   - Add a frontend UI consuming the contract.
   - Write tests.
   - Open a PR.
3. Verify the PR flows correctly through CI, CODEOWNERS, and deploy.
4. Capture friction in `docs/adr/` and fix in the platform.

The first real feature is when you discover what the architecture got wrong. Plan for one round of iteration.

---

## Risk register

| Risk | Mitigation |
|---|---|
| Agent picks wrong rule versions | Pre-flight specifies exact versions; verify in Phase 1 |
| Agent uses WORKSPACE | Master prompt forbids; verify in Phase 1 |
| Agent commits generated Go proto | Master prompt forbids; verify in Phase 4 |
| Agent skips gazelle | Master prompt requires; symptom is broken Go BUILD files |
| Agent guesses cloud config | Pause and ask user; do not let placeholders ship to prod |
| TS-in-Bazel fails | Document and proceed with pnpm-only; revisit later |
| Phase 6 stalls without AWS | Document and pause; create AWS resources out-of-band |
| Phase 7 stalls without CI secrets | Document and pause; configure in repo settings |

---

## Tips for driving the agent

1. **Approve each phase explicitly.** "Do all 9" almost always degrades quality.
2. **Review BUILD files carefully.** Bazel rules are subtle.
3. **Run verification commands yourself.** Don't trust "I verified it works."
4. **When stuck on cloud config, pause.** Document and resume after manual setup.
5. **Document deviations in ADRs.** When agent skips something (e.g., Bazel TS), record why.
6. **Iterate after the first real feature.** First product PR reveals what's awkward.

---

*Total estimated time: 1–2 weeks of agent work + your review, depending on cloud setup complexity.*
