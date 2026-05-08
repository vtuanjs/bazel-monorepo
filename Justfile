# Justfile — universal recipes (Phase 1)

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

deploy-affected ENV:
    @echo "DRY RUN — services that would be deployed to {{ENV}}:"
    @./scripts/affected-services.sh HEAD~1 HEAD
