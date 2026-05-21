# Justfile — universal recipes

_dc := "docker compose -f local/docker-compose.yml --project-directory ."

# ─── Local dev (Docker Compose) ───────────────────────────────────────────────

deps:
    {{_dc}} up -d

down:
    {{_dc}} --profile full down

run: deps build-all
    just decrypt-env api-gateway
    just decrypt-env payments
    just decrypt-env identity
    just decrypt-env web
    just migrate-local api-gateway
    just migrate-local payments
    just migrate-local identity
    {{_dc}} --profile full up -d
    @echo "All services running at: web=:3000 api-gateway=:8080 payments=:8082 identity=:8081"

ps:
    {{_dc}} ps

logs SERVICE:
    {{_dc}} logs -f {{SERVICE}}

doctor:
    ./scripts/doctor.sh

# ─── Build & development ──────────────────────────────────────────────────────

generate:
    bazel run //:gazelle

# Build OCI image for any app (required after every change)
# Prefers load_linux (Linux binary for Docker) with fallback to load (native arch)
# Usage: just build payments | just build web
build APP:
    bazel run //apps/{{APP}}:load_linux 2>/dev/null || bazel run //apps/{{APP}}:load

build-all:
    just build api-gateway
    just build payments
    just build identity
    just build web
    @echo "All service images built"

check:
    just generate
    go mod tidy
    bazel mod tidy
    bazel build //...
    bazel test //...

# Run with hot reload — rebuilds on file changes
# Web: pnpm dev (HMR always on)  |  Go: reflex watches .go files, updates BUILD files if imports change, then rebuilds and restarts
# Usage: just dev payments
dev APP:
    #!/usr/bin/env bash
    set -euo pipefail
    {{_dc}} stop {{APP}} 2>/dev/null || true
    if [[ "{{APP}}" == "web" ]]; then
        just decrypt-env web
        cd apps/web && pnpm dev
    else
        just decrypt-env {{APP}}
        set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
        reflex -r 'apps/{{APP}}/.*\.go$' -d none -s -- bash -c '
            bazel run //:gazelle -- update apps/{{APP}}
            bazel build //apps/{{APP}}/cmd/api:{{APP}}
            .bazel/bin/apps/{{APP}}/cmd/api/{{APP}}_/{{APP}}
        '
    fi

# Debug a Go service with dlv in headless mode (Go services only)
# Watches .go files and rebuilds on change; Ctrl+C exits cleanly via reflex
# All services share port 40000 — debug one at a time
# Uses a separate Bazel output base (~/.cache/bazel-debug) so --compilation_mode=dbg
# does not invalidate the fastbuild analysis cache used by dev/run.
# Usage: just debug payments
debug APP:
    #!/usr/bin/env bash
    set -euo pipefail
    {{_dc}} stop {{APP}} 2>/dev/null || true
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    reflex -r 'apps/{{APP}}/.*\.go$' -d none -s -- bash -c '
        lsof -ti tcp:40000 | xargs kill -9 2>/dev/null || true
        bazel --output_base="$HOME/.cache/bazel-debug" build --compilation_mode=dbg --symlink_prefix=.bazel-dbg/ //apps/{{APP}}/cmd/api:{{APP}}
        dlv exec .bazel-dbg/bin/apps/{{APP}}/cmd/api/{{APP}}_/{{APP}} \
            --listen=:40000 --headless --api-version=2 --accept-multiclient --continue --log
    '

# ─── Secrets (SOPS) ───────────────────────────────────────────────────────────

# Decrypt apps/<app>/.env.enc → apps/<app>/.env
# Usage: just decrypt-env payments
decrypt-env APP:
    just decrypt-env-path apps/{{APP}}/.env.enc

# Encrypt apps/<app>/.env → apps/<app>/.env.enc  (uses .sops.yaml for key selection)
# Usage: just encrypt-env payments
encrypt-env APP:
    just encrypt-env-path apps/{{APP}}/.env

# Decrypt an arbitrary .env.enc file to its .env counterpart (strips .enc suffix).
# Usage: just decrypt-env-path apps/payments/.env.enc
#        just decrypt-env-path deploy/helm/values/local/develop/payments/.env.enc
decrypt-env-path PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    src="{{PATH}}"
    dest="${src%.enc}"
    [[ "$dest" != "$src" ]] || { echo "Error: PATH must end in .enc"; exit 1; }
    [[ -f "$src" ]] || { echo "Error: $src not found"; exit 1; }
    if grep -q 'sops_version=' "$src"; then
        sops --decrypt --input-type dotenv --output-type dotenv "$src" > "$dest"
    else
        cp "$src" "$dest"
    fi
    echo "Generated $dest"

# Encrypt an arbitrary .env file to its .env.enc counterpart (appends .enc suffix).
# Usage: just encrypt-env-path apps/payments/.env
#        just encrypt-env-path deploy/helm/values/local/develop/payments/.env
encrypt-env-path PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    src="{{PATH}}"
    dest="${src}.enc"
    [[ -f "$src" ]] || { echo "Error: $src not found"; exit 1; }
    cp "$src" "$dest"
    sops --encrypt --in-place --input-type dotenv --output-type dotenv "$dest"
    echo "Generated $dest"

# Usage: just edit-env-path apps/payments/.env.enc
#        just edit-env-path deploy/helm/values/local/develop/payments/.env.enc
edit-env-path PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    sops --input-type dotenv --output-type dotenv {{PATH}}
    if [[ "{{PATH}}" =~ ^apps/([^/]+)/\.env\.enc$ ]]; then
        just decrypt-env "${BASH_REMATCH[1]}"
    fi

# Re-encrypt all .env.enc files with the current recipients in .sops.yaml.
# Run this after adding or removing an age key from .sops.yaml.
# Requires a private key that can decrypt all files (admin with combined keys.txt).
update-sops-keys:
    #!/usr/bin/env bash
    set -euo pipefail
    files=$(find apps deploy/helm/values -name '*.env.enc' | sort)
    total=$(echo "$files" | wc -l | tr -d ' ')
    echo "Updating keys for $total .env.enc files..."
    n=0
    while IFS= read -r f; do
        n=$((n + 1))
        printf "[%d/%d] %s\n" "$n" "$total" "$f"
        sops updatekeys --yes --input-type dotenv "$f"
    done <<< "$files"
    echo "Done."

# ─── Database ─────────────────────────────────────────────────────────────────

# Run goose migrations locally for a service (requires: just deps)
# Usage: just migrate-local payments
migrate-local SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{SERVICE}}
    set -a; source apps/{{SERVICE}}/.env; [[ -f apps/{{SERVICE}}/.env.local ]] && source apps/{{SERVICE}}/.env.local || true; set +a
    goose -dir apps/{{SERVICE}}/migrations postgres "$DATABASE_URL" up

# Regenerate sqlc db packages for an app
# Usage: just sqlc iam
sqlc APP:
    cd apps/{{APP}} && sqlc generate && go generate ./...

# Run goose migrations for iam (uses sql/migration/ not migrations/)
# Usage: just iam-migrate
iam-migrate:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env iam
    set -a; source apps/iam/.env; [[ -f apps/iam/.env.local ]] && source apps/iam/.env.local || true; set +a
    goose -dir apps/iam/sql/migration postgres "$DATABASE_URL" up

# Run goose seed files for iam (uses separate goose_seed_revisions table)
# Usage: just iam-seed
iam-seed:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env iam
    set -a; source apps/iam/.env; [[ -f apps/iam/.env.local ]] && source apps/iam/.env.local || true; set +a
    GOOSE_TABLE=goose_seed_revisions goose -dir apps/iam/sql/seed postgres "$DATABASE_URL" up

# ─── Terragrunt ────────────────────────────────────────────────────────────────
# Clusters: local (kind, no credentials) | cloud (AWS, requires AWS_PROFILE)
# Usage: just tg local networking/namespace-develop plan
#        just tg cloud stateful/postgres-preprod apply

tg CLUSTER MODULE CMD:
    terragrunt {{CMD}} --working-dir=deploy/terraform/live/{{CLUSTER}}/{{MODULE}}

tg-plan CLUSTER:
    terragrunt run-all plan --working-dir=deploy/terraform/live/{{CLUSTER}}

tg-apply CLUSTER:
    terragrunt run-all apply --working-dir=deploy/terraform/live/{{CLUSTER}}

tg-destroy CLUSTER:
    terragrunt run-all destroy --working-dir=deploy/terraform/live/{{CLUSTER}}

# 'local' works without credentials; 'cloud' requires AWS_PROFILE.
tg-validate CLUSTER:
    TF_CLI_ARGS_init="-backend=false" terragrunt run-all validate --working-dir=deploy/terraform/live/{{CLUSTER}}

tg-fmt:
    terraform fmt -recursive deploy/terraform/modules
    terragrunt hclfmt --working-dir=deploy/terraform/live

# ─── Kubernetes (kind) ────────────────────────────────────────────────────────

kind-up:
    kind create cluster --config deploy/kind.yaml || true
    terragrunt run-all apply --working-dir=deploy/terraform/live/local --auto-approve

kind-down:
    kind delete cluster --name vtuanjsorg

# Restart the kind control-plane container to rebind host ports (fixes port conflicts after killing a local dev server).
kind-restart:
    docker restart vtuanjsorg-control-plane

# ─── Helm (local kind cluster, develop namespace) ─────────────────────────────
# Values: deploy/helm/values/local/develop/<service>/values.yaml

# Push decrypted .env.enc as a K8s Secret.
# Usage: just helm-secret payments
helm-secret SERVICE:
    ./scripts/deploy/secret.sh local develop {{SERVICE}}

# First deploy or config change (builds and loads the image first).
# Usage: just helm-deploy payments
helm-deploy SERVICE:
    just build {{SERVICE}}
    kind load docker-image vtuanjsorg/{{SERVICE}}:local --name vtuanjsorg
    ./scripts/deploy/service.sh {{SERVICE}} local local develop

# Roll out a new image tag.
# Usage: just helm-rollout payments abc1234
helm-rollout SERVICE TAG:
    helm upgrade {{SERVICE}} deploy/helm/charts/service \
      --kube-context kind-vtuanjsorg \
      --namespace develop \
      -f deploy/helm/values/local/develop/{{SERVICE}}/values.yaml \
      --set image.tag={{TAG}}

# Roll back to the previous release.
# Usage: just helm-rollback payments
helm-rollback SERVICE:
    helm rollback {{SERVICE}} --kube-context kind-vtuanjsorg --namespace develop

# Deploy all services.
# Usage: just helm-deploy-all
helm-deploy-all:
    just helm-deploy api-gateway
    just helm-deploy payments
    just helm-deploy identity
    just helm-deploy web

# Show status of all releases.
# Usage: just helm-status
helm-status:
    helm list --kube-context kind-vtuanjsorg --namespace develop

# Render templates locally without deploying (useful for debugging).
# Usage: just helm-render payments
helm-render SERVICE:
    helm template {{SERVICE}} deploy/helm/charts/service \
      --namespace develop \
      -f deploy/helm/values/local/develop/{{SERVICE}}/values.yaml
