# api-gateway

API Gateway service — entry point for all inbound HTTP traffic. Routes requests to downstream services, handles auth middleware, and exposes health/readiness probes.

**Owner:** @vtuanjsorg/platform

## Endpoints

| Method | Path      | Description         |
|--------|-----------|---------------------|
| GET    | /health   | Liveness probe      |
| GET    | /ready    | Readiness probe     |

## Local dev

```bash
# Start infrastructure
just deps

# Run the service directly
bazel run //apps/api-gateway/cmd/api-gateway

# Build and load container image
just build-platform

# Start full platform stack
just platform-dev
```

## Configuration (environment variables)

| Variable     | Default       | Description              |
|--------------|---------------|--------------------------|
| PORT         | 8080          | HTTP listen port         |
| LOG_LEVEL    | info          | Logging level            |
| ENV          | development   | Runtime environment      |
| AUTO_MIGRATE | false         | Run DB migrations on boot |
