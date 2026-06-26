# vtuanjsorg monorepo

Polyglot monorepo: Go services · TypeScript apps · Protocol Buffers · Bazel · Docker Compose

## Setup

New engineer? See [docs/workflow/ONBOARDING.md](docs/workflow/ONBOARDING.md) for the full first-time setup guide (prerequisites, mise install, age key, troubleshooting).

**Quick start (if toolchain already installed):**

```bash
./scripts/onboard.sh   # installs all pinned toolchains, pnpm, primes Bazel cache
just doctor            # verify everything is working
```

## Running locally

### Option A — Docker Compose (full stack)

```bash
just deps      # start Postgres :5432, Redis :6379, NATS :4222
just all-dev   # build all images and start all services
just down      # stop everything
```

Per-team shortcuts if you only need one service:

```bash
just dev iam-service   # infra + iam-service
```

### Option B — kind (local Kubernetes)

> **Prerequisite:** Docker must be running (kind uses it to run the cluster).

```bash
just kind-up   # create cluster + terragrunt apply (namespace → postgres → services)
```

Check everything is running:

- Verify the context was set                                                                                  

```bash
kubectl config get-contexts
```
                                                                                                                
- Switch to it if not already active                

```bash
kubectl config use-context kind-vtuanjsorg
```

- Check pods running

```bash
kubectl get pods -n dev
```

Tear down:

```bash
just kind-down   # delete the kind cluster
just down        # stop Docker Compose infra
```

### Frontend

> **Prerequisite:** backend services must be running (Option A or B above).

```bash
just frontend-dev          # starts infra
cd apps/iam-web && pnpm dev    # run Next.js dev server at http://localhost:3000
```

### Logs and status

```bash
just ps               # Docker Compose service status
just logs <service>   # tail logs for a Compose service
kubectl get pods -n dev                        # kind pod status
kubectl logs -f -n dev deployment/<service>    # kind pod logs
```

## Testing

> **Prerequisite for unit tests:** none — Bazel is hermetic.
> **Prerequisite for integration tests:** `just deps` must be running.

```bash
just check                              # gazelle + build all + test all (run before pushing)
bazel test //...                        # all tests
bazel test //apps/iam-service/...       # single service
bazel test //apps/iam-service/internal/modules/user/...        # one module
just integration-test iam-service user  # integration test against a real DB
```

## Deploying (infrastructure)

Infrastructure is managed with Terraform + Terragrunt under `deployments/terraform/`.

```
deployments/terraform/
  live/
    local/     # targets the kind cluster — no cloud credentials needed
    cloud/     # targets AWS — requires AWS_PROFILE
    workspace/ # cross-cutting state (e.g. access-control)
  modules/
    access-control/ # IAM roles/policies
    networking/     # vpc, k8s-namespace
    observability/  # telemetry stack
    stateful/       # rds-postgres, k8s-postgres
```

### Local environment

> **Prerequisite:** kind cluster must be running (`just kind-up` already runs apply).
> Use these commands when you change infra and need to re-apply.

```bash
just kind-tg-validate                         # validate all configs (no credentials needed)
just kind-tg-plan                             # preview changes
just kind-tg-apply                            # apply all in dependency order

# Or run one module at a time:
just kind-tg networking/namespace apply
just kind-tg stateful/postgres apply
```

### Develop environment (AWS)

> **Prerequisite:** AWS credentials must be configured.

```bash
export AWS_PROFILE=your-profile
just cloud-tg-validate
just cloud-tg-plan
just cloud-tg-apply
```

### Format Terraform/HCL

```bash
just tg-fmt
```

## Database migrations

> **Prerequisite:** `just deps` must be running.

```bash
just migrate <service>
```

## Layout

| Path | What |
|---|---|
| `apps/` | Deployable services and frontends |
| `libs/go/` | Shared Go libraries (database, tracing, cserver, kafka, …) |
| `libs/ts/` | Shared TypeScript libraries |
| `proto/` | Protocol Buffer contracts |
| `deployments/terraform/` | Terraform infrastructure |
| `deployments/` | kind cluster config + Terraform |
| `docs/` | Architecture, runbooks, ADRs |

## Teams

| Team | Owns |
|---|---|
| Platform | build system, CI, shared libs |
| IAM | apps/iam-service, proto/iam/ |
| Frontend | apps/iam-web, libs/ts/ui |

