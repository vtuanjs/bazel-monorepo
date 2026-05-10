# Onboarding Guide

**Audience:** New engineers joining the monorepo.
**Time to productive:** ~2 hours for first-time setup, then daily commands take seconds.

> Read this in order. Run commands as you go. Stop and ask if something doesn't work.

---

## 1. Prerequisites

You need:

- A Unix-like environment: macOS, Linux, or WSL2 on Windows.
- Git configured with your work email.
- Docker Desktop (Mac/Windows) or Docker Engine (Linux) installed and running.
- Access to the GitHub organization and the relevant team membership.
- Access to the container registry (`registry.vtuanjsorg.com`) — your platform team provides credentials.

That's it. Everything else (Go, Node, Bazel, Terraform, etc.) is installed by the bootstrap script.

---

## 2. First-time setup

### Step 1: Clone the repo

```bash
git clone git@github.com:vtuanjsorg/bazel.git vtuanjsorg
cd vtuanjsorg
```

### Step 2: Install `mise` (one-time per machine)

`mise` is our polyglot toolchain manager. It installs and switches between versions of Go, Node, Bazel, Terraform, etc., per project.

```bash
curl https://mise.run | sh

# Add to your shell (one-time)
# bash:
echo 'eval "$(~/.local/bin/mise activate bash)"' >> ~/.bashrc
source ~/.bashrc

# zsh:
echo 'eval "$(~/.local/bin/mise activate zsh)"' >> ~/.zshrc
source ~/.zshrc
```

### Step 3: Run the bootstrap script

```bash
./scripts/onboard.sh
```

This script:

1. Installs all toolchains pinned in `mise.toml` (Go, Node, pnpm, Bazel, Terraform, Buf, golangci-lint, just).
2. Installs JS/TS dependencies via `pnpm install`.
3. Initializes Bazel caches.
4. Generates Go BUILD files via `bazel run //:gazelle`.
5. Generates initial proto stubs.
6. Logs you into the container registry.
7. Pulls base Docker images for local infrastructure.

Expected duration: 10–20 minutes the first time.

If any step fails, the script stops and prints what to fix. Common issues are listed in §8 below.

### Step 4: Set up the age decryption key

All service config (including secrets) is stored encrypted in `.env.enc` files using [SOPS](https://github.com/getsops/sops) + [age](https://age-encryption.org). You need the team's age private key to decrypt them locally.

**Get the key from your team lead** — they'll share the private key string (`AGE-SECRET-KEY-1...`) securely (1Password, Signal, etc.). Then save it to the SOPS default location:

```bash
mkdir -p ~/.config/sops/age
# Paste the key string your team lead shared:
echo "AGE-SECRET-KEY-1..." >> ~/.config/sops/age/keys.txt
```

SOPS reads this file automatically — no environment variables needed.

Verify it works by decrypting your team's env config:

```bash
just decrypt-env payments   # or identity, api-gateway, web
```

You should see `Generated apps/payments/.env` with no errors.

> If you're the first engineer setting this up, see [docs/setup-gcp-kms-sops.md](./setup-gcp-kms-sops.md) to generate a keypair and configure `.sops.yaml`.

### Step 5: Verify the setup

```bash
just doctor
```

This runs a series of health checks. You should see all green.

---

## 3. Understand the layout

Read these in order:

1. **`README.md`** — high-level overview.
2. **`docs/architecture.md`** — the full specification of how everything fits together.
3. **`docs/teams/<your-team>.md`** — your team's specific runbook (services owned, dependencies, daily workflow).
4. **`docs/LOCAL_DEVELOPMENT.md`** — daily development patterns.

If you're a first-time monorepo developer, skim these in 30 minutes. Don't try to memorize; come back as needed.

---

## 4. Your first day's workflow

### 4.1 Bring up your team's stack

Each team has a Justfile recipe that brings up their services and dependencies.

```bash
# Example: payments team
just payments-dev
```

This runs:

1. `docker compose up -d` for infrastructure (Postgres, Redis, NATS).
2. `bazel run //apps/<team-services>:load` to build images for your team's services and their dependencies.
3. `docker compose --profile team-payments up -d` to start them.

The first run is slower (downloading base images, building everything). Subsequent runs hit Bazel cache and start in seconds.

### 4.2 Run the service you'll edit

The service you actively work on runs **natively** via Bazel, not in Docker. This gives you fast iteration and direct debugging.

```bash
bazel run //apps/payments/cmd/payments
```

Or with hot reload via `ibazel`:

```bash
ibazel run //apps/payments/cmd/payments
```

The service starts on its configured port (e.g., 8082) on your laptop. Other services running in Docker call it via `host.docker.internal:8082`.

### 4.3 Run your team's frontend (if applicable)

```bash
cd apps/web
pnpm dev
```

The frontend talks to your backend via the api-gateway running in Docker.

### 4.4 Make a change

1. Edit code under `apps/<your-service>/`.
2. The Bazel-run service reloads (with ibazel) or you restart it.
3. Hit your endpoint or trigger via the frontend.
4. Verify the change works.

### 4.5 Run tests

```bash
# Tests for the service you're working on
bazel test //apps/payments/...

# All tests (full suite)
bazel test //...

# Affected tests only (faster)
just test-affected
```

### 4.6 Submit your change

```bash
git checkout -b feature/your-thing
git add .
git commit -m "feat(payments): describe what you did"
git push -u origin feature/your-thing

# Open a PR via:
gh pr create --fill
```

CODEOWNERS auto-assigns reviewers. CI runs build, test, and lint. Address review feedback. Merge when approved.

---

## 5. Daily commands cheatsheet

| Task | Command |
|---|---|
| Start your team's stack | `just <team>-dev` (e.g., `just payments-dev`) |
| Stop everything | `just down` |
| See what's running | `just ps` |
| Logs from a Docker service | `just logs <service>` |
| Run a Go service natively | `bazel run //apps/<service>/cmd/<service>` |
| Run with hot reload | `ibazel run //apps/<service>/cmd/<service>` |
| Run a TS app | `cd apps/<app> && pnpm dev` |
| Run tests | `bazel test //apps/<service>/...` |
| Generate Go BUILD files | `bazel run //:gazelle` (after adding imports) |
| Update Go deps | `bazel mod tidy` |
| Generate proto stubs | `bazel build //proto/...` for Go; `cd proto && buf generate --template buf.gen.ts.yaml` for TS |
| Build a service image locally | `bazel run //apps/<service>:load` |
| Rebuild dependency images | `just build-team-<team>` |
| Format Terraform | `terraform fmt -recursive deploy/terraform/` |
| Pre-flight check before pushing | `just check` |

---

## 6. Working with other teams' services

You don't run every team's service from source. The pattern:

- **Your team's services**: built locally with Bazel as needed.
- **Other teams' services**: run as locally-built Docker images, rebuilt periodically.

### When to rebuild dependency services

- After pulling main (other teams may have shipped changes).
- When you hit unexpected behavior in a dependency.
- Weekly habit: `git pull && just build-all`.

### When to look at another team's code

- You can read all code freely.
- To make changes, open a PR against their directory; CODEOWNERS auto-routes to the right team.
- For cross-cutting changes, open an ADR in `docs/adr/` first.

---

## 7. Pre-commit hooks (recommended)

Save yourself review-cycle pain by setting up local pre-commit checks:

```bash
# Install pre-commit framework (one-time)
pre-commit install
```

Hooks configured in `.pre-commit-config.yaml`:

- `bazel run //:gazelle` (catches missing BUILD updates).
- `terraform fmt -check`.
- `golangci-lint` on changed Go files.
- `eslint` on changed TS files.

If a hook fails on commit, the commit is blocked until fixed.

---

## 8. Troubleshooting

### "bazel: command not found"

`mise` activation hasn't kicked in. Either restart your shell or run:

```bash
eval "$(mise activate bash)"   # or zsh
```

### "permission denied: docker login"

Your registry credentials aren't set up. Get them from your platform team. Then:

```bash
docker login registry.vtuanjsorg.com
```

### "No such image: vtuanjsorg/identity:local"

You haven't built the dependency image yet. Run:

```bash
just build-team-identity
# or for everything
just build-all
```

### "host.docker.internal" not resolving (Linux)

Add this to `docker-compose.override.yml`:

```yaml
services:
  api-gateway:
    extra_hosts:
      - "host.docker.internal:host-gateway"
```

### "Affected detection always returns everything"

CI has a shallow checkout. Locally, this happens if you're not on a tracked branch or have un-fetched history. Run:

```bash
git fetch --all --depth=0
```

### "Bazel says my Go import doesn't exist"

You added an import but didn't update BUILD files. Run:

```bash
bazel run //:gazelle
```

### "Tests pass locally, fail in CI"

Most often: you have a stale dependency image locally. CI builds everything fresh. Try:

```bash
just build-all
bazel test //...
```

If still mismatched, escalate to your platform team — there may be a hermeticity issue.

### "ibazel restarts too often"

`ibazel` watches all inputs of your target. If you're touching files outside the service (e.g., a shared lib), it'll restart for those too. Usually correct behavior; sometimes annoying. Use plain `bazel run` for stability.

---

## 9. Conventions to internalize

These are norms, not rules — no tooling enforces all of them, but they keep the codebase healthy.

### Code

- Public APIs minimal; implementation details in `internal/`.
- One package, one responsibility.
- Errors wrapped with context (Go: `fmt.Errorf("doing X: %w", err)`).
- Logs are structured (`slog` for Go, `pino` or equivalent for TS).
- Configuration via env vars, validated at startup.

### Commits

- Conventional commits: `feat(payments): add refund endpoint`.
- One logical change per PR.
- Squash-merge to main; keep main history clean.

### Reviews

- Expect a review within 24 hours during business hours.
- Address all comments; don't merge with unresolved threads.
- Reviewers focus on architecture, contracts, and tests; CI catches style.

### Cross-team etiquette

- Change in another team's code: open a PR with a clear title and explain why.
- Breaking proto change: must include migration plan; tag the consumer team.
- Major refactor across team boundaries: write an ADR first.

---

## 10. Where to ask questions

| Topic | Channel |
|---|---|
| Build/CI/Bazel issues | `#platform-help` |
| Your team's service questions | Your team's channel |
| Cross-team coordination | `#tech-leads` or relevant team channel |
| Architecture decisions | Open an ADR PR; tag platform team |
| Production incidents | `#incidents` |

When asking, include:

- What you tried.
- What you expected.
- What you got (full error message, not paraphrase).
- The output of `just doctor`.

---

## 11. First-week checklist

- [ ] Bootstrap script ran successfully (`just doctor` shows green).
- [ ] Age private key saved to `~/.config/sops/age/keys.txt` and `just decrypt-env payments` works.
- [ ] Brought up your team's stack via `just <team>-dev`.
- [ ] Ran your team's main service natively via Bazel.
- [ ] Made a small change, ran tests, opened a PR, got it merged.
- [ ] Read your team's runbook (`docs/teams/<your-team>.md`).
- [ ] Skimmed `docs/architecture.md`.
- [ ] Joined relevant Slack channels.
- [ ] Added yourself to CODEOWNERS for your team's areas (if not already).
- [ ] Paired with a teammate on a real task.

If you've checked all these in your first week, you're ramped up. Welcome aboard.

---

## 12. Next reading

- `docs/architecture.md` — full spec.
- `docs/LOCAL_DEVELOPMENT.md` — deeper development patterns.
- `docs/TEAM_OPERATIONS.md` — how teams coordinate.
- `docs/adr/` — past architectural decisions.

---

*Update this guide as the setup evolves. PRs welcome.*
