# Local Development Guide

**Audience:** Engineers working day-to-day in the monorepo.
**Purpose:** Detailed patterns for local development, beyond the basics in `ONBOARDING.md`.

---

## 1. The three-layer model

| Layer | What | How it runs | Why |
|---|---|---|---|
| **Infrastructure** | Postgres, Redis, NATS, queues | Docker Compose, always on | Stateful, vendor-managed, identical for all engineers |
| **Dependency services** | Other teams' services your work depends on | Docker Compose with locally-built images | Stable enough that you don't rebuild constantly; same artifact as production |
| **Work-in-progress** | The 1–2 services you're actively editing | Bazel native (`bazel run` or `ibazel run`) | Fast iteration, debuggability, no Docker rebuild on code change |

This separation is the key insight. Don't run everything in Docker; don't run everything natively. Each layer has the right tool.

---

## 2. The Compose file

`docker-compose.yml` defines all services. Profiles let you start subsets.

```yaml
services:
  # Always-on infrastructure (no profile = always starts)
  postgres:
    image: postgres:16
    environment:
      POSTGRES_PASSWORD: dev
      POSTGRES_DB: vtuanjsorg
    ports: ["5432:5432"]
    volumes: ["pgdata:/var/lib/postgresql/data"]

  redis:
    image: redis:7
    ports: ["6379:6379"]

  nats:
    image: nats:latest
    ports: ["4222:4222"]

  # ─── @payments team services ───
  payments:
    image: vtuanjsorg/payments:local
    profiles: ["payments", "team-payments", "full"]
    ports: ["8082:8082"]
    environment:
      DB_HOST: postgres
      IDENTITY_URL: http://identity:8081
    depends_on: [postgres, identity]

  billing:
    image: vtuanjsorg/billing:local
    profiles: ["billing", "team-payments", "full"]
    ports: ["8085:8085"]
    depends_on: [postgres, payments]

  # ─── @identity team services ───
  identity:
    image: vtuanjsorg/identity:local
    profiles: ["identity", "team-identity", "full"]
    ports: ["8081:8081"]
    depends_on: [postgres, redis]

  auth-service:
    image: vtuanjsorg/auth-service:local
    profiles: ["auth", "team-identity", "full"]
    ports: ["8086:8086"]
    depends_on: [identity, redis]

  # ─── @messaging team services ───
  notifications:
    image: vtuanjsorg/notifications:local
    profiles: ["notifications", "team-messaging", "full"]
    ports: ["8083:8083"]
    depends_on: [postgres, nats]

  # ─── @search team services ───
  search:
    image: vtuanjsorg/search:local
    profiles: ["search", "team-search", "full"]
    ports: ["8084:8084"]

  # ─── @platform team services ───
  api-gateway:
    image: vtuanjsorg/api-gateway:local
    profiles: ["gateway", "platform", "full"]
    ports: ["8080:8080"]
    environment:
      IDENTITY_URL: http://identity:8081
      PAYMENTS_URL: http://payments:8082
      NOTIFICATIONS_URL: http://notifications:8083
      SEARCH_URL: http://search:8084
    depends_on: [identity, payments, notifications, search]

volumes:
  pgdata:
```

Profile naming convention:

- **Single-service** (`payments`, `identity`) — for "I just need this one service."
- **Team** (`team-payments`, `team-identity`) — for "everything my team owns."
- **Functional** (`platform`) — for "the gateway and what it needs."
- **`full`** — everything.

Profiles are additive: `--profile team-payments --profile identity` brings up both groups.

---

## 3. Building local images

Each Go service has an `oci_load` target that builds and tags an image in the local Docker daemon as `vtuanjsorg/<service>:local`.

In `apps/<service>/BUILD.bazel`:

```python
oci_load(
    name = "load",
    image = ":image",
    repo_tags = ["vtuanjsorg/<service>:local"],
)
```

To build:

```bash
bazel run //apps/<service>:load
```

First build takes a minute or two. Subsequent builds (cache hits) take seconds.

---

## 4. The Justfile

`Justfile` at the repo root provides daily commands. Read it once; you'll memorize the few you use most.

```makefile
# Justfile

# ─── Universal ───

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

check:
    bazel run //:gazelle
    bazel build //...
    bazel test //...

# ─── Build images ───

build SERVICE:
    bazel run //apps/{{SERVICE}}:load

build-team-payments:
    bazel run //apps/payments:load
    bazel run //apps/billing:load

build-team-identity:
    bazel run //apps/identity:load
    bazel run //apps/auth-service:load

build-team-messaging:
    bazel run //apps/notifications:load

build-team-search:
    bazel run //apps/search:load

build-platform:
    bazel run //apps/api-gateway:load

build-all: build-team-payments build-team-identity build-team-messaging build-team-search build-platform

# ─── Team workflows ───

payments-dev: deps build-team-payments build-team-identity
    docker compose --profile team-payments --profile identity up -d
    @echo "Payments stack running."
    @echo "Now: bazel run //apps/payments/cmd/payments"

identity-dev: deps build-team-identity
    docker compose --profile team-identity up -d
    @echo "Identity stack running."

messaging-dev: deps build-team-messaging build-team-identity
    docker compose --profile team-messaging --profile identity up -d

search-dev: deps build-team-search
    docker compose --profile team-search up -d

frontend-dev: deps build-all
    docker compose --profile full up -d
    @echo "Backend up. Now: cd apps/web && pnpm dev"

platform-dev: deps build-all
    docker compose --profile full up -d

# ─── Testing ───

test:
    bazel test //...

test-affected:
    #!/usr/bin/env bash
    set -e
    LAST=$(git merge-base origin/main HEAD)
    CHANGED=$(git diff --name-only $LAST HEAD | xargs -I{} bazel query "{}" 2>/dev/null | sort -u | tr '\n' ' ')
    [ -z "$CHANGED" ] && { echo "No affected targets"; exit 0; }
    AFFECTED=$(bazel query "kind('.*_test', rdeps(//..., set($CHANGED)))" --output=label 2>/dev/null)
    [ -z "$AFFECTED" ] && { echo "No tests affected"; exit 0; }
    bazel test $AFFECTED

# ─── Maintenance ───

morning:
    git pull
    mise install
    pnpm install
    bazel run //:gazelle
    just build-all

clean:
    bazel clean
    docker compose --profile full down -v
    rm -rf node_modules
```

---

## 5. Daily workflows by team

### Payments team

```bash
# Morning routine (once per day or when out of date)
just morning

# Bring up dependencies
just payments-dev

# Run the service you're editing
bazel run //apps/payments/cmd/payments

# In another terminal: edit, save, restart, test
```

### Identity team

```bash
just identity-dev
bazel run //apps/identity/cmd/identity
```

### Frontend team

```bash
just frontend-dev
cd apps/web && pnpm dev
```

### Platform team

```bash
just platform-dev
# Run whatever you're building/changing
```

---

## 6. Networking

Mixing Bazel-native and Docker services requires understanding how they talk:

| Direction | How |
|---|---|
| Container → Container | Docker DNS by service name (`identity:8081`) |
| Container → Your laptop | `host.docker.internal:<port>` |
| Your laptop → Container | `localhost:<exposed-port>` |
| Your laptop → Your laptop | `localhost:<port>` |

### Example: working on `payments`

You run `payments` natively on `localhost:8082`. The api-gateway runs in Docker. The api-gateway needs to call your locally-running payments:

```yaml
# docker-compose.yml
api-gateway:
  environment:
    PAYMENTS_URL: http://host.docker.internal:8082
```

Your locally-running payments needs to call identity (in Docker):

```bash
# In your shell or .env
IDENTITY_URL=http://localhost:8081
bazel run //apps/payments/cmd/payments
```

### Linux-specific note

`host.docker.internal` works out of the box on Docker Desktop (Mac/Windows). On Linux, add to your `docker-compose.override.yml`:

```yaml
services:
  api-gateway:
    extra_hosts:
      - "host.docker.internal:host-gateway"
```

Apply this to any service that needs to reach the host.

---

## 7. Per-engineer customization

`docker-compose.override.yml` is gitignored and merged automatically with `docker-compose.yml`. Use it for personal preferences without affecting others.

```yaml
# docker-compose.override.yml (gitignored)
services:
  identity:
    environment:
      LOG_LEVEL: debug
      FEATURE_FLAG_X: enabled
    ports: ["18081:8081"]   # local port override
```

Common uses:

- Debug log levels.
- Feature flags for testing.
- Port overrides if you have conflicts.
- Mount local config files.
- Skip services you never use (`profiles: ["never"]`).

---

## 8. Image rebuild discipline

Local images drift from main as other teams ship. Three strategies:

### Manual (default)

Rebuild when you suspect staleness:

```bash
just build-team-identity
docker compose restart identity
```

Pragmatic. You'll forget sometimes; that's fine — you'll notice and rebuild.

### Daily morning rebuild

Run `just morning` once a day:

```makefile
morning:
    git pull
    mise install
    pnpm install
    bazel run //:gazelle
    just build-all
```

Habit-driven, eliminates most drift.

### Pull from registry (if your team enables it)

If CI publishes `:dev` tags to the registry:

```yaml
identity:
  image: registry.vtuanjsorg.com/identity:dev
  pull_policy: always
```

Always-fresh, but requires internet and registry access. Trade-off your team can choose.

---

## 9. Hot reload

`ibazel` watches inputs and restarts your service on change:

```bash
ibazel run //apps/payments/cmd/payments
```

When to use it:

- Active iteration on a service.
- Fast feedback on changes.

When to skip it:

- Debugging (you want stable processes to attach to).
- Long-running test scenarios.

Plain `bazel run` is fine; restart manually when needed.

---

## 10. Database access

Postgres runs in Docker on `localhost:5432`. Connect with any tool:

```bash
psql postgresql://postgres:dev@localhost:5432/vtuanjsorg
```

Recommended GUI: TablePlus, Postico, DBeaver, or `pgcli` for the terminal.

### Running migrations locally

Your service should run migrations on startup. If you need to reset:

```bash
docker compose down -v       # removes volumes (destroys data)
docker compose up -d
# Restart your service; migrations run automatically
```

---

## 11. Frontend ↔ backend integration

The frontend (`apps/web`) talks to the api-gateway. By default, set:

```bash
# apps/web/.env.local (gitignored, per-engineer)
NEXT_PUBLIC_API_URL=http://localhost:8080
```

The api-gateway (in Docker, port 8080) routes to backend services. If you're running a backend natively, the api-gateway routes to it via `host.docker.internal`.

---

## 12. Testing strategies

### Unit tests

```bash
bazel test //apps/payments/...
```

Fast, no dependencies, run constantly.

### Integration tests (with real database)

Most services have integration tests that talk to a real Postgres. Make sure deps are running:

```bash
just deps
bazel test //apps/payments/internal/persistence:persistence_test --test_env=DB_URL=postgresql://postgres:dev@localhost:5432/vtuanjsorg
```

### End-to-end tests

Bring up the full stack and run e2e:

```bash
just frontend-dev
cd apps/web && pnpm test:e2e
```

### Affected tests only

```bash
just test-affected
```

Runs only tests whose targets are affected by your changes. Fast feedback on PRs.

---

## 13. Debugging

### Go services

Run with Delve:

```bash
bazel build //apps/payments/cmd/payments
dlv exec ./bazel-bin/apps/payments/cmd/payments_/payments
```

Or use VS Code with the Go extension; configure `launch.json` to point at the Bazel-built binary.

### TS apps

Standard Next.js / Vite debugging via your editor.

### Containerized services

You usually don't need to debug images locally — that's what running natively is for. If you must:

```bash
docker compose run --rm --entrypoint sh identity
# or with debugging tools mounted
```

---

## 14. Common pitfalls

### "It worked yesterday"

Other teams ship daily. Run `just morning` and try again.

### "Tests pass locally, fail in CI"

Most likely: stale dependency images locally. CI builds fresh. Run `just build-all` and retry.

### "I can't reach my service from another container"

Networking. Check whether you should be using `host.docker.internal` (container → laptop) or container service name (container → container).

### "My Bazel build is slow"

First build is slow. Second should be fast (cache). If repeatedly slow:

- `bazel info` — check cache directories.
- Remote cache reachable? `bazel build //... --remote_cache=...` should report cache hits.
- `bazel clean --expunge` only as a last resort; loses everything.

### "Compose says image not found"

You haven't built it. `bazel run //apps/<service>:load`.

### "I changed proto, but my code can't see the new fields"

Regenerate stubs:

```bash
bazel build //proto/...                              # Go (auto)
cd proto && buf generate --template buf.gen.ts.yaml  # TS (commit the result)
```

---

## 15. When local dev gets in the way

If you're spending more time on local setup than on code, escalate. Pain points:

- Image rebuilds taking too long → talk to platform team about build optimization.
- Compose stacks consuming too much memory → reduce profiles, kill what you don't need.
- Cross-team integration tests too brittle → may need test environments instead of local.
- Bazel cache misses too frequent → verify remote cache config.

The goal is fast feedback loops. If yours are slow, fix them; don't tolerate them.

---

*Update this guide as patterns evolve. PRs welcome.*
