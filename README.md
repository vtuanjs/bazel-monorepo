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

See `docs/teams/` for per-team runbooks.
