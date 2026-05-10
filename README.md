# vtuanjsorg monorepo

Polyglot monorepo: Go services · TypeScript apps · Protocol Buffers · Bazel · Docker Compose

## Setup

### 1. Install mise

[mise](https://mise.jdx.dev) manages all toolchain versions (Go, Node, Bazel, Terraform, etc.).

```bash
curl https://mise.run | sh

# Add to your shell:
echo 'eval "$(~/.local/bin/mise activate zsh)"' >> ~/.zshrc && source ~/.zshrc
```

### 2. Bootstrap

```bash
./scripts/onboard.sh   # installs all pinned toolchains, pnpm, primes Bazel cache
just doctor            # verify everything is working
```

### 3. Shell completion for `just` (optional)

```bash
mkdir -p ~/.zsh/completions
just --completions zsh > ~/.zsh/completions/_just
```

Add to `~/.zshrc` if not already there:

```zsh
fpath=(~/.zsh/completions $fpath)
autoload -U compinit && compinit
```

Then reload: `source ~/.zshrc`

## Running locally

### Option A — Docker Compose (full stack)

```bash
just deps      # start Postgres :5432, Redis :6379, NATS :4222
just all-dev   # build all images and start all services
just down      # stop everything
```

Per-team shortcuts if you only need one service:

```bash
just payments-dev   # infra + payments
just identity-dev   # infra + identity
just platform-dev   # infra + api-gateway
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
cd apps/web && pnpm dev    # run Next.js dev server at http://localhost:3000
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
bazel test //apps/payments/...          # single service
bazel test //apps/payments/internal/persistence:persistence_test \
  --test_env=DB_URL=postgresql://postgres:dev@localhost:5432/app  # integration test with real DB
```

## Deploying (infrastructure)

Infrastructure is managed with Terraform + Terragrunt under `deploy/terraform/`.

```
deploy/terraform/
  live/
    local/     # targets the kind cluster — no cloud credentials needed
    develop/   # targets AWS — requires AWS_PROFILE
  modules/
    apps/       # k8s-service (Deployment + Service)
    networking/ # vpc, k8s-namespace
    stateful/   # rds-postgres, k8s-postgres
```

### Local environment

> **Prerequisite:** kind cluster must be running (`just kind-up` already runs apply).
> Use these commands when you change infra and need to re-apply.

```bash
just tg-validate local                        # validate all configs (no credentials needed)
just tg-plan local                            # preview changes
just tg-apply local                           # apply all in dependency order

# Or apply one module at a time:
just tg local networking/namespace apply
just tg local stateful/postgres apply
just tg local apps/payments apply
```

### Develop environment (AWS)

> **Prerequisite:** AWS credentials must be configured.

```bash
export AWS_PROFILE=your-profile
just tg-validate develop
just tg-plan develop
just tg-apply develop
```

### Format Terraform/HCL

```bash
just tg-fmt
```

## Database migrations

> **Prerequisite:** `just deps` must be running.

```bash
just migrate-local <service>
```

## Layout

| Path | What |
|---|---|
| `apps/` | Deployable services and frontends |
| `libs/go/` | Shared Go libraries (auth, database, telemetry, …) |
| `libs/ts/` | Shared TypeScript libraries |
| `proto/` | Protocol Buffer contracts |
| `deploy/terraform/` | Terraform infrastructure |
| `deploy/` | kind cluster config + Terraform |
| `docs/` | Architecture, runbooks, ADRs |

## Teams

| Team | Owns |
|---|---|
| Platform | api-gateway, build system, CI, shared libs |
| Payments | apps/payments, proto/payments/ |
| Identity | apps/identity, pkg-auth |
| Frontend | apps/web, libs/ts/ui |
