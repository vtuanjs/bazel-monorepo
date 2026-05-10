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

build-platform:
    bazel run //apps/api-gateway:load

build-team-payments:
    bazel run //apps/payments:load

payments-dev: deps build-team-payments
    just decrypt-env payments
    {{_dc}} --profile team-payments up -d
    @echo "Payments service running at http://localhost:8082"

build-team-identity:
    bazel run //apps/identity:load

identity-dev: deps build-team-identity
    just decrypt-env identity
    {{_dc}} --profile team-identity up -d
    @echo "Identity service running at http://localhost:8081"

platform-dev: deps build-platform
    just decrypt-env api-gateway
    {{_dc}} --profile platform up -d
    @echo "Service built. Run: bazel run //apps/api-gateway/cmd/api-gateway"

frontend-dev: deps
    just decrypt-env web
    @echo "Config generated. Now run: cd apps/web && pnpm dev"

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

migrate-local SERVICE:
    {{_dc}} run --rm {{SERVICE}}-migrate

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...

build-web:
    bazel run //apps/web:load

build-all: build-platform build-team-payments build-team-identity build-web
    @echo "All service images built"

all-dev: deps build-all
    just decrypt-env api-gateway
    just decrypt-env payments
    just decrypt-env identity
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

# Decrypt deploy/helm/values/<env>/<service>/.env.enc and store as a K8s Secret.
# SOPS_AGE_KEY must be set in your environment when the file is SOPS-encrypted.
# Usage: just helm-secret kind payments
helm-secret ENV SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    NS=$(just _helm-ns {{ENV}})
    SRC="deploy/helm/values/{{ENV}}/{{SERVICE}}/.env.enc"
    tmp=$(mktemp /tmp/helm-secrets.XXXXXX.env)
    trap "rm -f $tmp" EXIT
    if grep -q 'sops_version=' "$SRC"; then
        sops --decrypt --input-type dotenv --output-type dotenv "$SRC" > "$tmp"
    else
        cp "$SRC" "$tmp"
    fi
    kubectl create secret generic {{SERVICE}}-secrets \
      --from-env-file="$tmp" \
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
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml

# Roll out a new image tag (CI/CD path).
# Usage: just helm-rollout develop payments abc1234
helm-rollout ENV SERVICE TAG:
    helm upgrade {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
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
    just helm-deploy-web {{ENV}}

# Web uses individual Secret keys — decrypts .env.enc at deploy time.
# Usage: just helm-secret-web kind
#        just helm-secret-web develop
helm-secret-web ENV:
    #!/usr/bin/env bash
    set -euo pipefail
    NS=$(just _helm-ns {{ENV}})
    SRC="deploy/helm/values/{{ENV}}/web/.env.enc"
    tmp=$(mktemp /tmp/web-secrets.XXXXXX.env)
    trap "rm -f $tmp" EXIT
    if grep -q 'sops_version=' "$SRC"; then
        sops --decrypt --input-type dotenv --output-type dotenv "$SRC" > "$tmp"
    else
        cp "$SRC" "$tmp"
    fi
    kubectl create secret generic web-secrets \
      --from-env-file="$tmp" \
      --namespace "$NS" \
      --dry-run=client -o yaml | kubectl apply -f -

# Web has no configmap layers — all config is in envFrom: secretRef in values.yaml.
# Usage: just helm-deploy-web kind
#        just helm-deploy-web develop
helm-deploy-web ENV:
    just helm-secret-web {{ENV}} || true
    helm upgrade --install web deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      --create-namespace \
      -f deploy/helm/values/{{ENV}}/web/values.yaml

# Show status of all releases in an environment.
helm-status ENV:
    helm list --namespace $(just _helm-ns {{ENV}})

# Render templates locally without deploying (useful for debugging).
# Usage: just helm-render kind payments
helm-render ENV SERVICE:
    helm template {{SERVICE}} deploy/helm/charts/service \
      --namespace $(just _helm-ns {{ENV}}) \
      -f deploy/helm/values/{{ENV}}/{{SERVICE}}/values.yaml
