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
# Prefers load_linux (Linux binary for Docker) with fallback to load (native arch)
# Usage: just build payments | just build web
build APP:
    bazel run //apps/{{APP}}:load_linux 2>/dev/null || bazel run //apps/{{APP}}:load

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
        bazel run //apps/{{APP}}/cmd/api:{{APP}}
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
        ibazel run //apps/{{APP}}/cmd/api:{{APP}}
    fi

# Debug a Go service with dlv in headless mode (Go services only)
# All services share port 40000 — debug one at a time
# Usage: just debug payments
debug APP:
    #!/usr/bin/env bash
    set -euo pipefail
    bazel build //apps/{{APP}}/cmd/api:{{APP}}
    eval "$(just env-local {{APP}})"
    dlv exec .bazel/bin/apps/{{APP}}/cmd/api/{{APP}}_/{{APP}} \
        --listen=:40000 --headless --api-version=2 --accept-multiclient --continue --log &
    DLV_PID=$!
    trap "kill $DLV_PID 2>/dev/null; wait $DLV_PID 2>/dev/null; exit 0" INT TERM
    wait $DLV_PID

# Debug a Go service with hot-reload — ibazel watches for changes, restarts dlv on each rebuild
# VS Code will auto-reconnect (restart: true in launch.json)
# Usage: just debug-dev payments
debug-dev APP:
    #!/usr/bin/env bash
    set -euo pipefail
    eval "$(just env-local {{APP}})"
    BINARY=".bazel-bin/apps/{{APP}}/cmd/api/{{APP}}_/{{APP}}"
    DLV_PID=""
    trap 'kill "$DLV_PID" 2>/dev/null; exit 0' INT TERM
    while IFS= read -r line; do
        echo "$line"
        if [[ "$line" == *"Build completed successfully"* ]]; then
            kill "$DLV_PID" 2>/dev/null || true
            wait "$DLV_PID" 2>/dev/null || true
            dlv exec "$BINARY" \
                --listen=:40000 --headless --api-version=2 --accept-multiclient --continue --log &
            DLV_PID=$!
        fi
    done < <(ibazel build //apps/{{APP}}/cmd/api:{{APP}} 2>&1)

# Decrypt apps/<app>/.env.enc → apps/<app>/.env
# Usage: just decrypt-env payments
decrypt-env APP:
    #!/usr/bin/env bash
    set -euo pipefail
    src="apps/{{APP}}/.env.enc"
    dest="apps/{{APP}}/.env"
    [[ -f "$src" ]] || { echo "Error: $src not found"; exit 1; }
    if grep -q 'sops_version=' "$src"; then
        sops --decrypt --input-type dotenv --output-type dotenv "$src" > "$dest"
    else
        cp "$src" "$dest"
    fi
    echo "Generated $dest"

# Encrypt apps/<app>/.env → apps/<app>/.env.enc  (uses .sops.yaml for key selection)
# Usage: just encrypt-env payments
encrypt-env APP:
    #!/usr/bin/env bash
    set -euo pipefail
    src="apps/{{APP}}/.env"
    dest="apps/{{APP}}/.env.enc"
    [[ -f "$src" ]] || { echo "Error: $src not found"; exit 1; }
    # SOPS matches creation rules against the file path being encrypted; copy the
    # plaintext to the .enc destination so the path matches .sops.yaml, then encrypt in-place.
    cp "$src" "$dest"
    sops --encrypt --in-place --input-type dotenv --output-type dotenv "$dest"
    echo "Generated $dest"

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

# Usage: just edit-env-path apps/payments/.env.enc
#        just edit-env-path deploy/helm/values/local/develop/payments/.env.enc
edit-env-path PATH:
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
    just decrypt-env web
    just migrate-local api-gateway
    just migrate-local payments
    just migrate-local identity
    {{_dc}} --profile full up -d
    @echo "All services running at: web=:3000 api-gateway=:8080 payments=:8082 identity=:8081"

# ─── Terragrunt ────────────────────────────────────────────────────────────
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

# ─── local Kubernetes (kind) ───────────────────────────────────────────────

kind-up:
    kind create cluster --config deploy/kind.yaml || true
    terragrunt run-all apply --working-dir=deploy/terraform/live/local --auto-approve

kind-down:
    kind delete cluster --name vtuanjsorg

# Restart the kind control-plane container to rebind host ports (fixes port conflicts after killing a local dev server).
kind-restart:
    docker restart vtuanjsorg-control-plane

# ─── Helm (local kind cluster, develop namespace) ──────────────────────────
# Values: deploy/helm/values/local/develop/<service>/values.yaml

# Push decrypted .env.enc as a K8s Secret.
# Usage: just helm-secret payments
helm-secret SERVICE:
    ./scripts/helm-secret.sh local develop {{SERVICE}}

# First deploy or config change (builds and loads the image first).
# Usage: just helm-deploy payments
helm-deploy SERVICE:
    #!/usr/bin/env bash
    set -euo pipefail
    bazel run //apps/{{SERVICE}}:load_linux 2>/dev/null || bazel run //apps/{{SERVICE}}:load
    kind load docker-image vtuanjsorg/{{SERVICE}}:local --name vtuanjsorg
    ./scripts/deploy-service.sh {{SERVICE}} local local develop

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
