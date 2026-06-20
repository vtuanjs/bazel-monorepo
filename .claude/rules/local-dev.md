# Local Dev Environment

## Dev credentials (seeded)

When testing iam-web in the browser, use these credentials (from `apps/iam-service/sql/seed/001_init.sql`):

- **Username:** `internal.admin@vtuan.js`
- **Password:** `123456`
- **Role:** INTERNAL_ADMIN

Login URL: `http://localhost:3000/en/login`

## Ports

| Service | Port |
|---|---|
| iam-web | 3000 |
| iam-service (Connect-RPC) | 6000 |
| Postgres | 5432 |
| Redis | 6379 |
| NATS | 4222 |
