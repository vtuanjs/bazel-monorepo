# Justfile — universal recipes

_dc := "docker compose -f local/docker-compose.yml --project-directory ."

# ─── Local dev (Docker Compose) ───────────────────────────────────────────────

deps:
    #!/usr/bin/env bash
    set -euo pipefail
    {{_dc}} up -d
    echo "Waiting for Kafka Connect to be ready..."
    until curl -sf http://localhost:8084/connectors > /dev/null; do sleep 3; done
    curl -sf -X POST -H 'Content-Type: application/json' \
      --data @local/debezium/iam-outbox-connector.json \
      http://localhost:8084/connectors > /dev/null 2>&1 || true
    echo "Outbox connector registered."

down:
    {{_dc}} --profile full down

# ─── Observability (Jaeger + Prometheus + Grafana, opt-in "obs" profile) ──────
# UIs: Jaeger http://localhost:16686 · Prometheus http://localhost:9090 · Grafana http://localhost:8001
obs-up:
    {{_dc}} --profile obs up -d

obs-down:
    {{_dc}} --profile obs down

# ─── Outbox relay (Debezium / Kafka Connect) ──────────────────────────────────

outbox-connector-status:
    curl -sf http://localhost:8084/connectors/iam-outbox-connector/status | jq .

outbox-connector-delete:
    curl -sf -X DELETE http://localhost:8084/connectors/iam-outbox-connector

# Start services in Docker. Usage: just up [app...] — defaults to all.
# Example: just up iam-service iam-web
up +APPS="all":
    #!/usr/bin/env bash
    set -euo pipefail
    get_profile() {
        case "$1" in
            iam-service)       echo "iam" ;;
            wms-service)       echo "wms" ;;
            audit-log-service) echo "audit" ;;
            iam-web)     echo "iam-web" ;;
            wms-web)     echo "wms-web" ;;
            *) echo "" ;;
        esac
    }
    needs_migrate() {
        case "$1" in
            iam-service|wms-service|audit-log-service) return 0 ;;
            *) return 1 ;;
        esac
    }
    if [[ "{{APPS}}" == "all" ]]; then
        just deps
        just build-all
        just decrypt-env iam-service
        just decrypt-env wms-service
        just decrypt-env audit-log-service
        just decrypt-env iam-web
        just decrypt-env wms-web
        just migrate iam-service
        just migrate wms-service
        just migrate audit-log-service
        {{_dc}} --profile full up -d
        echo "All services running at: iam-web=:3000 wms-web=:3001 iam-service=:4000 wms-service=:4001"
    else
        IFS=' ' read -ra apps <<< "{{APPS}}"
        just deps
        profile_args=()
        for app in "${apps[@]}"; do
            just build "$app"
            [[ -f "apps/$app/.env.enc" ]] && just decrypt-env "$app" || true
            needs_migrate "$app" && just migrate "$app" || true
            profile=$(get_profile "$app")
            [[ -n "$profile" ]] && profile_args+=(--profile "$profile")
        done
        if [[ ${#profile_args[@]} -gt 0 ]]; then
            {{_dc}} "${profile_args[@]}" up -d
        fi
        echo "Started: ${apps[*]}"
    fi

ps:
    {{_dc}} ps

logs SERVICE:
    {{_dc}} logs -f {{SERVICE}}

doctor:
    ./scripts/doctor.sh

# Install git hooks — run once after cloning
init:
    git config core.hooksPath .githooks
    @echo "Git hooks installed."

check:
    go mod tidy
    bazel mod tidy
    just proto
    just generate
    bazel build //...
    bazel test //...
    go fmt ./...

# ─── Build & development ──────────────────────────────────────────────────────

generate:
    bazel run //:gazelle

# Regenerate proto stubs: Go stubs (not committed) + TS stubs (commit libs/ts/api-client/src/gen/)
proto:
    cd proto && buf generate --template buf.gen.go.yaml
    cd proto && buf generate --template buf.gen.ts.yaml

# Build OCI image for any app (required after every change)
# Prefers load_linux (Linux binary for Docker) with fallback to load (native arch)
# Usage: just build payments | just build web
build APP:
    bazel run //apps/{{APP}}:load_linux 2>/dev/null || bazel run //apps/{{APP}}:load

build-all:
    just build iam-service
    just build iam-web
    just build wms-web
    just build wms-service
    just build audit-log-service
    @echo "All service images built"

test APP:
    go generate ./apps/{{APP}}/...
    bazel test //apps/{{APP}}/...
    just coverage {{APP}}

# ─── Browser tests (apps/iam-web — runs outside Bazel; see apps/iam-web/browser-tests/README.md) ───

# Run the Playwright browser suite (auto-starts the dev server). Optional name filter.
# Usage: just browser | just browser smoke | just browser users
browser FILTER="":
    cd apps/iam-web && pnpm exec playwright test {{FILTER}}

# Headed/interactive debug runner
browser-ui:
    cd apps/iam-web && pnpm exec playwright test --ui

# Open the last HTML report
browser-report:
    cd apps/iam-web && pnpm exec playwright show-report browser-tests/.report/html

# ─── CodeceptJS e2e tests (e2e/<app>) ───

# Run CodeceptJS tests headless, skipping @wip and @login tags
# Usage: just e2e iam | just e2e-all iam | just e2e-login iam | just e2e-headed iam | just e2e-parallel iam
e2e APP:
    cd e2e/{{APP}} && npm test

e2e-all APP:
    cd e2e/{{APP}} && npm run test:all

e2e-login APP:
    cd e2e/{{APP}} && npm run test:login

e2e-headed APP:
    cd e2e/{{APP}} && npm run test:headed

# This test only work when NEXT_PUBLIC_PERSIST_ACCESS_TOKEN-true
e2e-parallel APP:
    cd e2e/{{APP}} && npm run test:parallel

# This test only work when NEXT_PUBLIC_PERSIST_ACCESS_TOKEN-true
e2e-parallel-headed APP:
    cd e2e/{{APP}} && npm run test:parallel:headed

e2e-report APP:
    cd e2e/{{APP}} && npm run report:open

e2e-steps APP:
    cd e2e/{{APP}} && npm run gherkin:steps

# Run integration tests against a real DB (requires: just deps)
# Usage: just integration-test iam-service
# Usage: just integration-test iam-service user   ← run one module
integration-test APP MODULE="":
    #!/usr/bin/env bash
    set -euo pipefail
    just migrate {{APP}}
    just decrypt-env {{APP}}
    if [[ -n "{{MODULE}}" ]]; then
        go test -tags=integration -run Suite -v ./apps/{{APP}}/internal/modules/{{MODULE}}/usecase/...
    else
        pkgs=$(find ./apps/{{APP}}/internal -name integration_test.go -exec dirname {} \; | sort -u | sed 's|$|/...|' | tr '\n' ' ')
        go test -tags=integration -run Suite -v $pkgs
    fi

# Build and run an app directly via Bazel (no hot reload, no docker-compose).
# Usage: just start iam-service | just start iam-web
start APP:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    if [[ "{{APP}}" == "iam-web" || "{{APP}}" == "wms-web" ]]; then
        set -a; [[ -f apps/{{APP}}/.env ]] && source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
        cd apps/{{APP}} && pnpm build && cp -r .next/static .next/standalone/apps/{{APP}}/.next/static && pnpm start
    else
        rm -rf apps/{{APP}}/logs/* 2>/dev/null || true
        set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
        bazel run //apps/{{APP}}/cmd/api:{{APP}}
    fi

# Run with hot reload — rebuilds on file changes
# Web: pnpm dev (HMR always on)  |  Go: reflex watches .go files, updates BUILD files if imports change, then rebuilds and restarts
# Usage: just dev payments
dev APP:
    #!/usr/bin/env bash
    set -euo pipefail
    {{_dc}} stop {{APP}} 2>/dev/null || true
    just decrypt-env {{APP}}
    if [[ "{{APP}}" == "web" || "{{APP}}" == "iam-web" || "{{APP}}" == "wms-web" ]]; then
        set -a; [[ -f apps/{{APP}}/.env ]] && source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
        cd apps/{{APP}} && pnpm dev
    else
        rm -rf apps/{{APP}}/logs/* 2>/dev/null || true
        set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
        reflex -r 'apps/{{APP}}/.*\.go$' -R 'node_modules/' -d none -s -- bash -c '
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
    rm -rf apps/{{APP}}/logs/* 2>/dev/null || true
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    reflex -r 'apps/{{APP}}/.*\.go$' -R 'node_modules/' -d none -s -- bash -c '
        lsof -ti tcp:40000 | xargs kill -9 2>/dev/null || true
        bazel --output_base="$HOME/.cache/bazel-debug" build --compilation_mode=dbg --symlink_prefix=.bazel-dbg/ //apps/{{APP}}/cmd/api:{{APP}}
        dlv exec .bazel-dbg/bin/apps/{{APP}}/cmd/api/{{APP}}_/{{APP}} \
            --listen=:40000 --headless --api-version=2 --accept-multiclient --continue --log
    '

format APP:
    go fmt ./apps/{{APP}}/...

# Show code coverage for an app, excluding generated files (mock/, db/)
# Fails if total coverage is below THRESHOLD (default 80)
# Usage: just coverage iam-service
#        just coverage iam-service 90
coverage APP THRESHOLD="80":
    #!/usr/bin/env bash
    set -euo pipefail
    go test -coverprofile=coverage.out ./apps/{{APP}}/...
    grep -vE '^(.*/(mock|db)/)' coverage.out > coverage.filtered.out
    go tool cover -func=coverage.filtered.out
    total=$(go tool cover -func=coverage.filtered.out | awk '/^total:/ {gsub(/%/,"",$NF); print $NF}')
    echo "Total coverage: ${total}% (threshold: {{THRESHOLD}}%)"
    awk -v total="$total" -v threshold="{{THRESHOLD}}" 'BEGIN { if (total+0 < threshold+0) { print "FAIL: coverage " total "% is below threshold " threshold "%"; exit 1 } }'

# Show code coverage for a specific package path, excluding generated files (mock/, db/)
# Fails if total coverage is below THRESHOLD (default 80)
# Usage: just coverage-path ./apps/iam-service/internal/modules/user/...
#        just coverage-path ./apps/iam-service/internal/modules/user/... 90
coverage-path PATH THRESHOLD="80":
    #!/usr/bin/env bash
    set -euo pipefail
    go test -coverprofile=coverage.out {{PATH}}
    grep -vE '^(.*/(mock|db)/)' coverage.out > coverage.filtered.out
    go tool cover -func=coverage.filtered.out
    total=$(go tool cover -func=coverage.filtered.out | awk '/^total:/ {gsub(/%/,"",$NF); print $NF}')
    echo "Total coverage: ${total}% (threshold: {{THRESHOLD}}%)"
    awk -v total="$total" -v threshold="{{THRESHOLD}}" 'BEGIN { if (total+0 < threshold+0) { print "FAIL: coverage " total "% is below threshold " threshold "%"; exit 1 } }'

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
#        just decrypt-env-path deployments/helm/values/local/develop/payments/.env.enc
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
#        just encrypt-env-path deployments/helm/values/local/develop/payments/.env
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
#        just edit-env-path deployments/helm/values/local/develop/payments/.env.enc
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
    files=$(find apps deployments/helm/values -name '*.env.enc' | sort)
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

# Run goose migrations and dump schema DDL to apps/<app>/sql/schema.sql (requires: just deps)
# Detects apps/<app>/sql/migration/ or apps/<app>/migrations/
# Usage: just migrate payments
migrate APP:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    if [[ -d apps/{{APP}}/sql/migration ]]; then
        goose -dir apps/{{APP}}/sql/migration postgres "$DATABASE_URL" up
    else
        goose -dir apps/{{APP}}/migrations postgres "$DATABASE_URL" up
    fi
    DB_NAME=$(echo "$DATABASE_URL" | sed 's|.*://[^@]*@[^/]*/||; s|?.*||')
    mkdir -p apps/{{APP}}/sql
    {{_dc}} run --rm --no-deps pg_dump \
        --dbname="postgresql://postgres:dev@postgres:5432/${DB_NAME}" \
        --schema=public --schema-only \
        > "apps/{{APP}}/sql/schema.sql"
    sed -i '' \
        -e '/-- Dumped by pg_dump/d' \
        -e '/\\restrict/{N;d;}' \
        -e '/\\unrestrict/{N;d;}' \
        "apps/{{APP}}/sql/schema.sql"
    echo "Schema dumped to apps/{{APP}}/sql/schema.sql"

# Seed global reference catalogs (config keys, feature flags, roles, rule
# labels/fields) from the YAML embedded in the binary. Upserts name/description
# only; idempotent. Run after deploy, the same way as `just migrate`.
# Usage: just refdata iam-service
refdata APP:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    bazel run //apps/{{APP}}/cmd/refdata

# Roll back the last migration for an app (1 step by default)
# Usage: just migrate-down payments
#        just migrate-down payments 3
migrate-down APP STEPS="1":
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    DIR="apps/{{APP}}/sql/migration"
    [[ -d "$DIR" ]] || DIR="apps/{{APP}}/migrations"
    for i in $(seq 1 {{STEPS}}); do
        goose -dir "$DIR" postgres "$DATABASE_URL" down
    done
    DB_NAME=$(echo "$DATABASE_URL" | sed 's|.*://[^@]*@[^/]*/||; s|?.*||')
    mkdir -p apps/{{APP}}/sql
    {{_dc}} run --rm --no-deps pg_dump \
        --dbname="postgresql://postgres:dev@postgres:5432/${DB_NAME}" \
        --schema=public --schema-only \
        > "apps/{{APP}}/sql/schema.sql"
    sed -i '' \
        -e '/-- Dumped by pg_dump/d' \
        -e '/\\restrict/{N;d;}' \
        -e '/\\unrestrict/{N;d;}' \
        "apps/{{APP}}/sql/schema.sql"
    echo "Schema dumped to apps/{{APP}}/sql/schema.sql"

# Regenerate sqlc db packages for an app
# Usage: just sqlc iam-service
sqlc APP:
    cd apps/{{APP}} && sqlc generate && go generate ./...

# Regenerate mock file for an app
# Usage: just mock iam-service
mock APP:
    cd apps/{{APP}} && go generate ./...

# Run goose seed files for an app (uses separate goose_seed_revisions table)
# Usage: just seed iam-service
seed APP:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    GOOSE_TABLE=goose_seed_revisions goose -dir apps/{{APP}}/sql/seed postgres "$DATABASE_URL" up

# Roll back goose seed files for an app
# Usage: just seed-down iam-service
seed-down APP:
    #!/usr/bin/env bash
    set -euo pipefail
    just decrypt-env {{APP}}
    set -a; source apps/{{APP}}/.env; [[ -f apps/{{APP}}/.env.local ]] && source apps/{{APP}}/.env.local || true; set +a
    GOOSE_TABLE=goose_seed_revisions goose -dir apps/{{APP}}/sql/seed postgres "$DATABASE_URL" down

# ─── Secrets (Terraform live) ─────────────────────────────────────────────────

# Encrypt tokens.yaml → tokens.enc.yaml  (pass the plain .yaml source path)
# Usage: just encrypt-tf deployments/terraform/live/workspace/access-control/tokens.yaml
encrypt-tf PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    src="{{PATH}}"
    dest="${src%.yaml}.enc.yaml"
    [[ -f "$src" ]] || { echo "Error: $src not found"; exit 1; }
    cp "$src" "$dest"
    sops --encrypt --in-place "$dest"
    echo "Generated $dest"

# Decrypt tokens.enc.yaml → tokens.yaml
# Usage: just decrypt-tf deployments/terraform/live/workspace/access-control/tokens.enc.yaml
decrypt-tf PATH:
    #!/usr/bin/env bash
    set -euo pipefail
    path="{{PATH}}"
    sops --decrypt "$path" > "${path/.enc/}"

# Edit tokens.enc.yaml in place (re-encrypts on save)
# Usage: just edit-tf deployments/terraform/live/workspace/access-control/tokens.enc.yaml
edit-tf PATH:
    sops {{PATH}}

# ─── AWS auth ─────────────────────────────────────────────────────────────────

# Refresh AWS credentials via browser login.
# Usage: eval $(just aws-login)
aws-login:
    #!/usr/bin/env bash
    set -euo pipefail
    rm -f ~/.aws/login/cache/*.json 2>/dev/null || true
    aws login 1>&2
    python3 -c "
    import json, glob, os, sys
    files = glob.glob(os.path.expanduser('~/.aws/login/cache/*.json'))
    if not files:
        sys.exit('No AWS login cache found — did aws login succeed?')
    c = json.load(open(files[0]))['accessToken']
    print('export AWS_ACCESS_KEY_ID=' + c['accessKeyId'])
    print('export AWS_SECRET_ACCESS_KEY=' + c['secretAccessKey'])
    print('export AWS_SESSION_TOKEN=' + c['sessionToken'])
    "

# ─── Terragrunt (cloud) ───────────────────────────────────────────────────────
# Requires AWS credentials: eval $(just aws-login)
# Usage: just cloud-tg networking/vpc plan
#        just cloud-tg stateful/postgres-develop apply

cloud-tg MODULE CMD:
    terragrunt {{CMD}} --working-dir=deployments/terraform/live/cloud/{{MODULE}}

cloud-tg-init:
    terragrunt run-all init --working-dir=deployments/terraform/live/cloud

cloud-tg-plan:
    terragrunt run-all plan --working-dir=deployments/terraform/live/cloud

cloud-tg-apply:
    terragrunt run-all apply --working-dir=deployments/terraform/live/cloud

cloud-tg-destroy:
    terragrunt run-all destroy --working-dir=deployments/terraform/live/cloud

cloud-tg-validate:
    TF_SKIP_BACKEND=1 terragrunt run-all validate --working-dir=deployments/terraform/live/cloud

# access-control workspace
ac-tg CMD:
    terragrunt {{CMD}} --working-dir=deployments/terraform/live/workspace/access-control

# ─── Terragrunt (local kind cluster) ──────────────────────────────────────────
# Targets the local kind cluster only. For cloud, use the raw terragrunt CLI.
# Usage: just kind-tg networking/namespace-develop plan
#        just kind-tg stateful/postgres apply

kind-tg MODULE CMD:
    terragrunt {{CMD}} --working-dir=deployments/terraform/live/local/{{MODULE}}

kind-tg-init:
    terragrunt run-all init --working-dir=deployments/terraform/live/local --terragrunt-non-interactive -reconfigure

kind-tg-plan:
    terragrunt run-all plan --working-dir=deployments/terraform/live/local

kind-tg-apply:
    terragrunt run-all apply --working-dir=deployments/terraform/live/local --terragrunt-non-interactive

kind-tg-destroy:
    terragrunt run-all destroy --working-dir=deployments/terraform/live/local

kind-tg-validate:
    TF_CLI_ARGS_init="-backend=false" terragrunt run-all validate --working-dir=deployments/terraform/live/local

tg-fmt:
    terraform fmt -recursive deployments/terraform/modules
    terragrunt hclfmt --working-dir=deployments/terraform/live

# ─── Kubernetes (kind) ────────────────────────────────────────────────────────

kind-up:
    kind create cluster --config deployments/kind.yaml || true
    docker build -t vtuanjsorg/postgres-partman:18 local/postgres
    kind load docker-image vtuanjsorg/postgres-partman:18 --name vtuanjsorg
    terragrunt run-all apply --working-dir=deployments/terraform/live/local --auto-approve --terragrunt-non-interactive
    just kind-helm-deploy-all

kind-down:
    kind delete cluster --name vtuanjsorg

# Restart the kind control-plane container to rebind host ports (fixes port conflicts after killing a local dev server).
kind-restart:
    docker restart vtuanjsorg-control-plane

# ─── Helm (local kind cluster, develop namespace) ─────────────────────────────
# Values: deployments/helm/values/local/develop/<service>/values.yaml

# Push decrypted .env.enc as a K8s Secret.
# Usage: just kind-helm-secret payments
kind-helm-secret SERVICE:
    ./scripts/deploy/secret.sh local develop {{SERVICE}}

# First deploy or config change (builds and loads the image first).
# Usage: just kind-helm-deploy payments
kind-helm-deploy SERVICE:
    just build {{SERVICE}}
    kind load docker-image vtuanjsorg/{{SERVICE}}:local --name vtuanjsorg
    ./scripts/deploy/service.sh {{SERVICE}} local local develop

# Roll out a new image tag.
# Usage: just kind-helm-rollout payments abc1234
kind-helm-rollout SERVICE TAG:
    helm upgrade {{SERVICE}} deployments/helm/charts/service \
      --kube-context kind-vtuanjsorg \
      --namespace develop \
      -f deployments/helm/values/local/develop/{{SERVICE}}/values.yaml \
      --set image.tag={{TAG}}

# Roll back to the previous release.
# Usage: just kind-helm-rollback payments
kind-helm-rollback SERVICE:
    helm rollback {{SERVICE}} --kube-context kind-vtuanjsorg --namespace develop

# Deploy all services.
# Usage: just kind-helm-deploy-all
kind-helm-deploy-all:
    just kind-helm-deploy iam-service
    just kind-helm-deploy web
    just kind-helm-deploy wms-service

# Show status of all releases.
# Usage: just kind-helm-status
kind-helm-status:
    helm list --kube-context kind-vtuanjsorg --namespace develop

# Render templates locally without deploying (useful for debugging).
# Usage: just kind-helm-render payments
kind-helm-render SERVICE:
    helm template {{SERVICE}} deployments/helm/charts/service \
      --namespace develop \
      -f deployments/helm/values/local/develop/{{SERVICE}}/values.yaml
