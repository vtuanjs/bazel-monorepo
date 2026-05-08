# Payments Team

## Owned services

- `apps/payments` (port 8082) — Payment processing
- `apps/billing` (future) — Billing and invoicing

## Dependencies

- **identity** — token validation via `libs/go/pkg-auth`
- **platform infra** — shared database, NATS for events

## Database

- **Schema:** `payments` (in shared postgres DB; each service uses schema isolation)
- **Migrations:** `apps/payments/internal/migrations/sql/`

## Local dev

```bash
just deps           # Start infra
just payments-dev   # Build image + start payments service
curl http://localhost:8082/health
just down
```

## Proto contracts

Payments team owns:
- `proto/payments/v1/payments.proto`

Changes to proto require review from `@vtuanjsorg/frontend` (TS consumer).
