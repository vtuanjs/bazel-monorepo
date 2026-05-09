# Justfile — universal recipes

_dc := "docker compose -f local/docker-compose.yml"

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

build-platform:
    bazel run //apps/api-gateway:load

build-team-payments:
    bazel run //apps/payments:load

payments-dev: deps build-team-payments
    {{_dc}} --profile team-payments up -d
    @echo "Payments service running at http://localhost:8082"

build-team-identity:
    bazel run //apps/identity:load

identity-dev: deps build-team-identity
    {{_dc}} --profile team-identity up -d
    @echo "Identity service running at http://localhost:8081"

platform-dev: deps build-platform
    {{_dc}} --profile platform up -d
    @echo "Service built. Run: bazel run //apps/api-gateway/cmd/api-gateway"

frontend-dev: deps gen-web-env
    @echo "Config generated. Now run: cd apps/web && pnpm dev"

# Generate apps/<APP>/.env.local from local YAML config layers.
# Usage: just gen-env web
#        just gen-env admin
gen-env APP:
    ./scripts/gen-dotenv.sh {{APP}}

gen-web-env:
    just gen-env web

migrate-local SERVICE:
    {{_dc}} run --rm {{SERVICE}}-migrate

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...

build-all: build-platform build-team-payments build-team-identity
    @echo "All service images built"

all-dev: deps build-all
    {{_dc}} --profile full up -d
    @echo "All services running. Frontend: cd apps/web && pnpm dev"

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

# Namespaces per environment
_helm-ns ENV:
    @case "{{ENV}}" in kind) echo dev ;; develop) echo development ;; *) echo "{{ENV}}" ;; esac

# Create/update the K8s Secret holding encrypted secrets + age private key.
# SOPS_AGE_KEY must be set in your environment (the age private key string).
# Usage: just helm-secret kind payments
helm-secret ENV SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    NS=$(just _helm-ns {{ENV}})
    kubectl create secret generic {{SERVICE}}-secrets \
      --from-file=secrets.yaml=deploy/helm/values/{{ENV}}/{{SERVICE}}/secrets.enc.yaml \
      --from-literal=age-key="${SOPS_AGE_KEY:?SOPS_AGE_KEY is not set}" \
      --namespace "$NS" \
      --dry-run=client -o yaml | kubectl apply -f -

# First deploy or config change.
# Usage: just helm-deploy kind payments
#        just helm-deploy develop payments
helm-deploy ENV SERVICE:
    just helm-secret {{ENV}} {{SERVICE}} || true
    helm upgrade --install {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      --create-namespace \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml \
      --set-file config.common=deploy/helm/values/{{ENV}}/common.yaml \
      --set-file config.configs=deploy/helm/values/{{ENV}}/{{SERVICE}}/configs.yaml

# Roll out a new image tag (CI/CD path).
# Usage: just helm-rollout develop payments abc1234
helm-rollout ENV SERVICE TAG:
    helm upgrade {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml \
      --set-file config.common=deploy/helm/values/{{ENV}}/common.yaml \
      --set-file config.configs=deploy/helm/values/{{ENV}}/{{SERVICE}}/configs.yaml \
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

# Show status of all releases in an environment.
helm-status ENV:
    helm list --namespace $(just _helm-ns {{ENV}})

# Render templates locally without deploying (useful for debugging).
# Usage: just helm-render kind payments
helm-render ENV SERVICE:
    helm template {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml \
      --set-file config.common=deploy/helm/values/{{ENV}}/common.yaml \
      --set-file config.configs=deploy/helm/values/{{ENV}}/{{SERVICE}}/configs.yaml

# Print env var exports for running a service natively (bazel run / ibazel).
# Eval the output: eval "$(just env-local payments)"   ← quotes required to preserve newlines
# local/<service>/.env.yaml overrides all config when non-empty (gitignored, personal overrides).
# Otherwise falls back to secrets.enc.yaml (committed, sensible defaults).
env-local SERVICE:
    #!/usr/bin/env bash
    echo "export APP_COMMON=\"$(cat local/common.yaml)\""
    echo "export APP_CONFIGS=\"$(cat local/{{SERVICE}}/configs.yaml)\""
    echo "export APP_SECRETS=\"$(cat local/{{SERVICE}}/secrets.enc.yaml 2>/dev/null || true)\""
    echo "export APP_OVERRIDE=\"$(cat local/{{SERVICE}}/.env.yaml 2>/dev/null || true)\""
