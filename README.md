# vtuanjsorg monorepo

Polyglot monorepo: Go services · TypeScript apps · Protocol Buffers · Bazel · Docker Compose

## Quick start

```bash
# One-time setup
./scripts/onboard.sh

# Daily health check
just doctor

# Bring up infrastructure
just deps

# Check everything builds
just check
```

## Layout

| Path | What |
|---|---|
| `apps/` | Deployable services and frontends |
| `libs/go/` | Shared Go libraries |
| `libs/ts/` | Shared TypeScript libraries |
| `proto/` | Protocol Buffer contracts |
| `infra/` | Terraform infrastructure |
| `docs/` | Architecture, runbooks, ADRs |
| `scripts/` | Bootstrap and deploy helpers |

## Docs

- [Architecture](docs/architecture.md)
- [Onboarding](docs/ONBOARDING.md)
- [Local Development](docs/LOCAL_DEVELOPMENT.md)
- [Team Operations](docs/TEAM_OPERATIONS.md)

## Teams

| Team | Handle | Docs | Owns |
|------|--------|------|------|
| Platform | @vtuanjsorg/platform | — | api-gateway, build system, CI, shared libs |
| Payments | @vtuanjsorg/payments | [docs/teams/payments.md](docs/teams/payments.md) | payments service, proto/payments/ |
| Identity | @vtuanjsorg/identity | [docs/teams/identity.md](docs/teams/identity.md) | identity service, pkg-auth |
| Frontend | @vtuanjsorg/frontend | [docs/teams/frontend.md](docs/teams/frontend.md) | web app, UI lib, TS client |

### Quick start per team

```bash
# Platform
just platform-dev

# Payments
just payments-dev

# Identity
just identity-dev

# Frontend
just frontend-dev
cd apps/web && pnpm dev
```
