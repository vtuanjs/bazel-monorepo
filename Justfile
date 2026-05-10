# Justfile — universal recipes

_dc := "docker compose -f local/docker-compose.yml --project-directory ."

deps:
    {{_dc}} up -d

down:
    {{_dc}} --profile full down

ps:
    {{_dc}} ps

logs SERVICE:
    {{_dc}} logs -f {{SERVICE}}

doctor:
    ./scripts/doctor.sh

# Build OCI image for any app (required after every change)
# Usage: just build payments | just build web
build APP:
    bazel run //apps/{{APP}}:load

# Run natively with env loaded — no hot reload
# Web: pnpm dev (Next.js has no separate native prod runner locally)
# Usage: just run payments
run APP:
    #!/usr/bin/env bash
    set -euo pipefail
    if [[ "{{APP}}" == "web" ]]; then
        just decrypt-env web
        cd apps/web && pnpm dev
    else
        just migrate-local {{APP}}
        eval "$(just env-local {{APP}})"
        bazel run //apps/{{APP}}/cmd/{{APP}}
    fi

# Run with hot reload — rebuilds on file changes
# Web: pnpm dev (HMR always on)  |  Go: ibazel run
# Usage: just dev payments
dev APP:
    #!/usr/bin/env bash
    set -euo pipefail
    if [[ "{{APP}}" == "web" ]]; then
        just decrypt-env web
        cd apps/web && pnpm dev
    else
        just migrate-local {{APP}}
        eval "$(just env-local {{APP}})"
        ibazel run //apps/{{APP}}/cmd/{{APP}}
    fi

# Debug a Go service with dlv (Go services only)
# Usage: just debug payments
debug APP:
    #!/usr/bin/env bash
    set -euo pipefail
    bazel build //apps/{{APP}}/cmd/{{APP}}
    eval "$(just env-local {{APP}})"
    dlv exec ./bazel-bin/apps/{{APP}}/cmd/{{APP}}_/{{APP}}

# Decrypt apps/<app>/.env.enc → apps/<app>/.env
# Usage: just decrypt-env payments
decrypt-env APP:
    ./scripts/decrypt-env.sh {{APP}}

# Open a .env.enc file in $EDITOR decrypted. Re-encrypts automatically on save.
# For apps/ paths, also regenerates the local .env after editing.
# Always pass the .env.enc path, not .env.
# Usage: just edit-env apps/payments/.env.enc
#        just edit-env deploy/helm/values/kind/payments/.env.enc
edit-env PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    sops --input-type dotenv --output-type dotenv {{PATH}}
    if [[ "{{PATH}}" =~ ^apps/([^/]+)/\.env\.enc$ ]]; then
        just decrypt-env "${BASH_REMATCH[1]}"
    fi

# Print env var exports for running a service natively (bazel run / ibazel).
# Eval the output: eval "$(just env-local payments)"   ← quotes required to preserve newlines
# apps/<service>/.env.local overrides all config when present (gitignored, personal overrides).
env-local SERVICE:
    #!/usr/bin/env bash
    just decrypt-env {{SERVICE}} >&2
    while IFS='=' read -r key val; do
        [[ -z "$key" || "$key" == \#* ]] && continue
        printf 'export %s=%s\n' "$key" "$val"
    done < <(
        cat apps/{{SERVICE}}/.env
        [[ -f apps/{{SERVICE}}/.env.local ]] && cat apps/{{SERVICE}}/.env.local || true
    )

# Run goose migrations locally for a service (requires: just deps)
# Usage: just migrate-local payments
migrate-local SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    eval "$(just env-local {{SERVICE}})"
    goose -dir apps/{{SERVICE}}/migrations postgres "$DATABASE_URL" up

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...

build-all:
    just build api-gateway
    just build payments
    just build identity
    just build web
    @echo "All service images built"

all-dev: deps build-all
    just decrypt-env api-gateway
    just decrypt-env payments
    just decrypt-env identity
    just migrate-local api-gateway
    just migrate-local payments
    just migrate-local identity
    {{_dc}} --profile full up -d
    @echo "All services running. Frontend: just dev web"

# ─── Terragrunt ────────────────────────────────────────────────────────────

# Usage: just tg kind networking/namespace plan
#        just tg develop apps/payments apply
tg ENV SERVICE CMD:
    terragrunt {{CMD}} --working-dir=deploy/terraform/live/{{ENV}}/{{SERVICE}}

tg-plan ENV:
    terragrunt run-all plan --working-dir=deploy/terraform/live/{{ENV}}

tg-apply ENV:
    terragrunt run-all apply --working-dir=deploy/terraform/live/{{ENV}}

tg-destroy ENV:
    terragrunt run-all destroy --working-dir=deploy/terraform/live/{{ENV}}

# 'kind' works without credentials; 'develop' requires AWS_PROFILE.
tg-validate ENV:
    TF_CLI_ARGS_init="-backend=false" terragrunt run-all validate --working-dir=deploy/terraform/live/{{ENV}}

tg-fmt:
    terraform fmt -recursive deploy/terraform/modules
    terragrunt hclfmt --working-dir=deploy/terraform/live

# ─── kind (local Kubernetes) ───────────────────────────────────────────────

kind-up:
    kind create cluster --config deploy/kind.yaml || true
    terragrunt run-all apply --working-dir=deploy/terraform/live/kind --auto-approve

kind-down:
    kind delete cluster --name vtuanjsorg

# ─── Helm ──────────────────────────────────────────────────────────────────

# Namespace = env name (no mapping needed)
_helm-ns ENV:
    @echo "{{ENV}}"

# Decrypt deploy/helm/values/<env>/<service>/.env.enc and store as a K8s Secret.
# SOPS_AGE_KEY must be set in your environment when the file is SOPS-encrypted.
# Usage: just helm-secret kind payments
helm-secret ENV SERVICE:
    ./scripts/helm-secret.sh {{ENV}} {{SERVICE}}

# First deploy or config change.
# Usage: just helm-deploy kind payments
#        just helm-deploy develop payments
#        just helm-deploy kind web
helm-deploy ENV SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    TAG="-"
    if [[ "{{ENV}}" == "kind" ]]; then
        bazel run //apps/{{SERVICE}}:load_linux 2>/dev/null || bazel run //apps/{{SERVICE}}:load
        kind load docker-image vtuanjsorg/{{SERVICE}}:local --name vtuanjsorg
        TAG="local"
    fi
    ./scripts/deploy-service.sh {{SERVICE}} "$TAG" {{ENV}}

# Roll out a new image tag (CI/CD path).
# Usage: just helm-rollout develop payments abc1234
helm-rollout ENV SERVICE TAG:
    #!/usr/bin/env bash
    set -euo pipefail
    NS=$(just _helm-ns {{ENV}})
    helm upgrade {{SERVICE}} deploy/helm/charts/service \
      --namespace "$NS" \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml \
      --set image.tag={{TAG}}

# Roll back to the previous release.
# Usage: just helm-rollback develop payments
helm-rollback ENV SERVICE:
    helm rollback {{SERVICE}} --namespace $(just _helm-ns {{ENV}})

# Deploy all services to an environment.
# Usage: just helm-deploy-all kind
helm-deploy-all ENV:
    just helm-deploy {{ENV}} api-gateway
    just helm-deploy {{ENV}} payments
    just helm-deploy {{ENV}} identity
    just helm-deploy {{ENV}} web

# Show status of all releases in an environment.
helm-status ENV:
    helm list --namespace $(just _helm-ns {{ENV}})

# Render templates locally without deploying (useful for debugging).
# Usage: just helm-render kind payments
helm-render ENV SERVICE:
    helm template {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml
