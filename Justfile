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

platform-dev: deps build-platform
    docker compose --profile platform up -d
    @echo "Service built. Run: bazel run //apps/api-gateway/cmd/api-gateway"

frontend-dev: deps
    @echo "Now run: cd apps/web && pnpm dev"

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...
