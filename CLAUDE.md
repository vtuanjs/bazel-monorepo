# CLAUDE.md

Guidance for Claude Code when working in this repository.

> - **Test every change before shipping.** If no test covers the changed behavior, write one.
> - **Before writing Go code** read `.claude/rules/go-code-style.md`; **Go tests** `.claude/rules/go-test-style.md`; **SQL** `.claude/rules/sqlc-queries.md`; **protos** `.claude/rules/proto-style.md`; **TS/React** `.claude/rules/web-ts-style.md`.
> - **After editing any `.proto`, run `just proto`.**

## Commands

Always build/test via Bazel — never `go build`/`pnpm build` directly.

```bash
# Build & test
bazel build //...
bazel test //apps/<service>/...
just check                    # gazelle + build + test all (run before pushing)

# Codegen (after Go import changes or proto/sql edits)
just generate                 # bazel run //:gazelle
just proto                    # regenerate Go (libs/gobuf/) + TS (libs/tsbuf/src/gen/) stubs — both committed
just sqlc <app>               # SQL → repository/db/  ·  just mock <app>  # interfaces → mock/

# Local dev
just deps                     # infra: Postgres :5432, Redis :6379, NATS :4222
just dev <app>                # hot reload
just decrypt-env <service>    # apps/<service>/.env.enc → .env

# Migrations (goose scripts; no Go migration code)
just deps && just migrate <app>   # apps/<app>/sql/migration/ or apps/<app>/migrations/
just deps && just seed <app>      # apps/<app>/sql/seed/

# Terraform — always use just, never run terraform/terragrunt directly
just kind-tg <module> <cmd>   # e.g. just kind-tg networking init
just kind-tg-plan             # plan all local modules
just kind-tg-apply            # apply all local modules
just kind-tg-destroy          # destroy all local modules
just kind-tg-validate         # validate all local modules
just cloud-tg <module> <cmd>  # e.g. just cloud-tg iam plan
just cloud-tg-plan            # plan all cloud modules
just cloud-tg-apply           # apply all cloud modules
just tg-fmt                   # format all HCL/Terraform files
just encrypt-tf <path>        # encrypt secrets
just decrypt-tf <path>        # decrypt secrets
just edit-tf <path>           # edit encrypted secrets in-place
```

## Architecture

Polyglot monorepo (Go, TypeScript, Protocol Buffers, Terraform) built with Bazel (bzlmod).

```
apps/      # iam-service (Go); iam-web, wms-web (TS)
libs/go/   # api, chunk, crypto, cserver, database, errorevent, errs, idutil, jwt, kafka, logger, must, outboxevent, retry, testutil, tracing, transaction, val
libs/ts/   # ui (React primitives), lib (web runtime: auth/transport/connect-error + config-injection), hooks, components
libs/gobuf/  # committed Go proto stubs (iam, shared)   ·  libs/tsbuf/  # committed TS proto stubs (@vtuanjsorg/api-client)
libs/gosdk/, libs/tssdk/  # hand-written Go/TS SDKs for the iam service
proto/     # contracts versioned by domain (iam/v1, shared/v1)
deployments/    # Helm + Terraform — NOT under Bazel (.bazelignore)
```

### Rules

1. Apps never import other apps — cross-app calls go through proto-defined gRPC.
2. TS ↔ Go cross-language imports forbidden; use `proto/` for contracts.
3. Both Go (`libs/gobuf/`) and TS (`libs/tsbuf/src/gen/`) proto stubs are committed.
4. `deployments/terraform/` is invisible to Bazel.
5. Never edit a released proto version — use a new `v2/` directory for breaking changes.
6. DB migrations follow expand-contract: add nullable columns before code references them.
7. In the JWT, `org_roles` is a list of org-role **IDs** (UUIDs), not names. The server resolves names from the DB after token validation.

### Bazel notes

- Run `bazel run //:gazelle` after any Go import change.
- **Never read or edit `BUILD.bazel`** — Gazelle-generated, no hand-written logic. After editing Go, run `bazel run //:gazelle` instead.
- `oci_image`/`oci_load`/`oci_push` targets are added manually; Go targets are Gazelle-managed.
- New Go package (import not previously in the module) → run `go mod tidy` and `bazel mod tidy`.
