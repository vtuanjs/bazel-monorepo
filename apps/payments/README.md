# payments

Payments service — handles payment processing, refunds, and payment history.

**Owner:** @vtuanjsorg/payments
**Port:** 8082

## Endpoints

| Method | Path      | Description         |
|--------|-----------|---------------------|
| GET    | /health   | Liveness probe      |
| GET    | /ready    | Readiness probe     |

## Local dev

```bash
just deps
just payments-dev
```

## Configuration

| Variable     | Default                                      | Description      |
|-------------|----------------------------------------------|-----------------|
| PORT         | 8082                                         | HTTP listen port |
| LOG_LEVEL    | info                                         | Log level        |
| ENV          | development                                  | Environment      |
| AUTO_MIGRATE | false                                        | Run migrations   |
| DB_URL       | postgresql://postgres:dev@localhost:5432/... | Database URL     |

