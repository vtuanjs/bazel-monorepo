# identity

Identity service — handles authentication, user management, and token issuance.

**Owner:** @vtuanjsorg/identity
**Port:** 8081

## Endpoints

| Method | Path      | Description         |
|--------|-----------|---------------------|
| GET    | /health   | Liveness probe      |
| GET    | /ready    | Readiness probe     |

## Local dev

```bash
just deps
just identity-dev
```

## Configuration

| Variable     | Default                                      | Description      |
|-------------|----------------------------------------------|-----------------|
| PORT         | 8081                                         | HTTP listen port |
| LOG_LEVEL    | info                                         | Log level        |
| ENV          | development                                  | Environment      |
| AUTO_MIGRATE | false                                        | Run migrations   |
| DB_URL       | postgresql://postgres:dev@localhost:5432/... | Database URL     |

