# Identity Team

## Owned services

- `apps/identity` (port 8081) — Authentication and user management
- `apps/auth-service` (future) — Token issuance and validation

## Shared library

- `libs/go/pkg-auth` — Token validation primitives consumed by all services
  - Stable API — breaking changes require ADR

## Dependencies

- **platform infra** — shared database, Redis for session storage

## Local dev

```bash
just deps           # Start infra
just identity-dev   # Build image + start identity service
curl http://localhost:8081/health
just down
```

## Proto contracts

Identity team owns:
- `proto/identity/v1/` (future)
