# Onboarding Guide

**Audience:** Engineers writing code in `apps/`.
**Goal:** Get to your first `bazel test` pass in under an hour.

---

## 1. Prerequisites

- macOS, Linux, or WSL2
- Git configured with your work email
- Docker Desktop (Mac/Windows) or Docker Engine (Linux) running

Everything else (Go, Node, Bazel, etc.) is installed by the bootstrap script.

---

## 2. Setup

```bash
git clone git@github.com:vtuanjsorg/monorepo.git vtuanjsorg
cd vtuanjsorg
./scripts/onboard.sh
```

The script installs toolchains (Go, Node, Bazel, pnpm, just, …), JS deps, and pre-commit hooks. Takes 10–20 min the first time.

### Decrypt env config

Service config is stored encrypted. Get the age private key (`AGE-SECRET-KEY-1...`) from your team lead, then:

```bash
echo "AGE-SECRET-KEY-1..." >> ./secrets/age.txt
just decrypt-env <service>   # e.g. payments, identity, api-gateway
```

### Buf Schema Registry token

Proto codegen uses remote plugins from [buf.build](https://buf.build). Create a free account, generate a token at **Settings → Tokens**, then save it:

```bash
echo "your-token-here" > ./secrets/buf.txt
```

This is required to run `just proto` locally. CI uses the `BUF_TOKEN` repository secret for the same purpose.

### Verify

```bash
just doctor   # should be all green
```

---

## 3. Repo layout

```
apps/      # services you edit: payments, identity, iam-service, api-gateway (Go); web (TS)
libs/go/   # shared Go libs — database, auth, errs, tracing, api, val
libs/ts/   # shared TS libs — ui, api-client
proto/     # gRPC contracts (versioned by domain)
```

Rules that matter day-to-day:
- Apps never import each other — cross-service calls go through gRPC.
- After adding a Go import, run `just generate` to regenerate BUILD files.
- Never edit `BUILD.bazel` by hand — Gazelle manages them.

---

## 4. Daily workflow

```bash
# 1. Start infra (Postgres :5432, Redis :6379, NATS :4222)
just deps

# 2. Run your service (hot reload)
just dev <service>

# 3. Edit code under apps/<service>/

# 4. Run tests
just test <service>

# 5. Pre-flight before pushing
just check
```

### Frontend

```bash
just dev web
```

---

## 5. Key commands

| Task | Command |
|---|---|
| Start infra | `just deps` |
| Run service (hot reload) | `just dev <service>` |
| Run tests | `just test <service>` |
| Full test suite | `bazel test //...` |
| Regenerate BUILD files | `just generate` |
| Decrypt env | `just decrypt-env <service>` |
| Run DB migrations | `just migrate <service>` |
| Pre-flight check | `just check` |

---

## 6. Troubleshooting

| Problem | Fix |
|---|---|
| `bazel: command not found` | Restart shell or `eval "$(mise activate zsh)"` |
| Go import not found by Bazel | `bazel run //:gazelle` |
| Can't decrypt `.env.enc` | Verify age key in `./secrets/age.txt` |
| `buf generate` fails with auth error | Add your buf.build token to `./secrets/buf.txt` |
| Tests pass locally, fail in CI | `just check` locally first |
| ibazel restarts too often | Use `just run <service>` for stability |

---

## 7. Questions

| Topic | Where |
|---|---|
| Build / Bazel | `#platform-help` |
| Your service | Your team's channel |

When asking: include what you tried, what you expected, and the full error.
