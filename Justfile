# Justfile — universal recipes

deps:
    docker compose up -d

down:
    docker compose --profile full down

ps:
    docker compose ps

logs SERVICE:
    docker compose logs -f {{SERVICE}}

doctor:
    ./scripts/doctor.sh

build-platform:
    bazel run //apps/api-gateway:load

build-team-payments:
    bazel run //apps/payments:load

payments-dev: deps build-team-payments
    docker compose --profile team-payments up -d
    @echo "Payments service running at http://localhost:8082"

build-team-identity:
    bazel run //apps/identity:load

identity-dev: deps build-team-identity
    docker compose --profile team-identity up -d
    @echo "Identity service running at http://localhost:8081"

platform-dev: deps build-platform
    docker compose --profile platform up -d
    @echo "Service built. Run: bazel run //apps/api-gateway/cmd/api-gateway"

frontend-dev: deps
    @echo "Now run: cd apps/web && pnpm dev"

migrate-local SERVICE:
    docker compose run --rm {{SERVICE}}-migrate

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...

build-all: build-platform build-team-payments build-team-identity
    @echo "All service images built"

all-dev: deps build-all
    docker compose --profile full up -d
    @echo "All services running. Frontend: cd apps/web && pnpm dev"

# ─── Terragrunt ────────────────────────────────────────────────────────────

# Usage: just tg local networking/namespace plan
#        just tg local apps/payments apply
tg ENV SERVICE CMD:
    terragrunt {{CMD}} --working-dir=deploy/terraform/live/{{ENV}}/{{SERVICE}}

tg-plan ENV:
    terragrunt run-all plan --working-dir=deploy/terraform/live/{{ENV}}

tg-apply ENV:
    terragrunt run-all apply --working-dir=deploy/terraform/live/{{ENV}}

tg-destroy ENV:
    terragrunt run-all destroy --working-dir=deploy/terraform/live/{{ENV}}

# 'local' works without credentials; 'develop' requires AWS_PROFILE.
tg-validate ENV:
    TF_CLI_ARGS_init="-backend=false" terragrunt run-all validate --working-dir=deploy/terraform/live/{{ENV}}

tg-fmt:
    terraform fmt -recursive deploy/terraform/modules
    terragrunt hclfmt --working-dir=deploy/terraform/live

# ─── kind (local Kubernetes) ───────────────────────────────────────────────

kind-up:
    kind create cluster --config deploy/kind.yaml || true
    terragrunt run-all apply --working-dir=deploy/terraform/live/local --auto-approve

kind-down:
    kind delete cluster --name vtuanjsorg
