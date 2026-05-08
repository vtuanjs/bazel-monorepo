# Frontend Team

## Owned apps

- `apps/web` — Customer-facing Next.js frontend
- `libs/ts/ui` — Shared React component library
- `libs/ts/api-client` — Generated TypeScript proto client

## Dependencies

- **platform** — `@vtuanjsorg/api-client` (generated TS types)
- **payments** — Payment data via `proto/payments/v1/`
- **identity** — Auth flows (future: `proto/identity/v1/`)

## Local dev

```bash
just frontend-dev
cd apps/web && pnpm dev
# Open http://localhost:3000
```

## Ownership

Frontend team must review any changes to:
- `proto/payments/v1/` — affects TS client generation
- `libs/ts/api-client/` — shared client code
