# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

> **Every change must be tested before shipping. If no test exists for the changed behavior, write one.**

## Commands

Always use Bazel to build — never `pnpm build` or `go build` directly.

```bash
# Build & test
bazel build //...
bazel test //...
bazel test //apps/<service>/...
bazel test //apps/payments/internal/persistence:persistence_test --test_env=DB_URL=postgresql://postgres:dev@localhost:5432/app
just check                    # gazelle + build + test all (run before pushing)

# Code generation (run after adding Go imports or editing protos)
bazel run //:gazelle
bazel build //proto/...       # Go proto stubs (not committed)
cd proto && buf generate --template buf.gen.ts.yaml  # TS stubs (commit to libs/ts/api-client/src/gen/)

# Local dev
just deps                     # start infra (Postgres :5432, Redis :6379, NATS :4222)
just dev <app>                # hot reload
just decrypt-env <service>    # decrypt apps/<service>/.env.enc → .env

# Migrations (direct goose scripts — no Go migration code)
just deps && just migrate <app>   # auto-detects apps/<app>/sql/migration/ or apps/<app>/migrations/
just deps && just seed <app>      # uses apps/<app>/sql/seed/ (goose_seed_revisions table)
```

## Architecture

Polyglot monorepo (Go services, TypeScript frontend, Protocol Buffers, Terraform) built with Bazel (bzlmod).

```
apps/      # api-gateway, payments, identity, iam (Go); web (TS)
libs/go/   # auth, database, tracing, errs, api, buf (generated stubs), val, retry, chunk, must
libs/ts/   # ui (React), api-client (committed TS proto stubs)
proto/     # contracts versioned by domain (payments/v1, iam/v1)
deploy/    # Helm + Terraform — NOT under Bazel (.bazelignore)
```

### Rules

1. Apps never import other apps — cross-app calls go through proto-defined gRPC.
2. TS ↔ Go cross-language imports are forbidden; use `proto/` for contracts.
3. Go proto stubs are **not** committed; TS proto stubs **are** committed to `libs/ts/api-client/src/gen/`.
4. `deploy/terraform/` is invisible to Bazel.
5. Never edit a released proto version — use a new `v2/` directory for breaking changes.
6. DB migrations follow expand-contract: add nullable columns before code references them.

### Shared Go libs (`libs/go/`)

| Library | Key exports |
|---|---|
| `database` | `Connect` |
| `tracing` | `Init` — OTLP traces + Prometheus metrics; `StartTracing(ctx, name)` — start a span |
| `auth` | `Validator`, `NoOpValidator`, `Claims` |
| `errs` | Typed error codes, `NewXxxError()`, `Check()`, `IsCode()` |
| `api` | `NewRPCError(err)`, `ResOK[T](msg)` |
| `val` | `Or[T]()`, `Ptr[T]()`, `Deref[T]()` |
| `must` | `Must[T](v, err)`, `OK(err)` — panic helpers for init code |

### Bazel notes

- Run `bazel run //:gazelle` after any Go import change.
- `oci_image`/`oci_load`/`oci_push` targets are added manually; Go targets are managed by Gazelle.
- Never read or edit BUILD.bazel files directly — regenerate with `bazel run //:gazelle -- update apps/<app>`.
- When adding a new Go package (new import not previously in the module), run both:
  ```bash
  go mod tidy
  bazel mod tidy
  ```
