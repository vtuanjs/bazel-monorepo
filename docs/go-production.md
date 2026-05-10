# Go Services — Production Reference

**Audience:** Engineers deploying, operating, or debugging Go backend services in the `develop`/`prod` environment.
**Scope:** Covers production-specific concerns only. For local dev see `LOCAL_DEVELOPMENT.md`; for migrations see `database-migrations.md`; for secrets see `config-and-secrets.md`.

---

## Services at a glance

| Service | HTTP port | Metrics port | Namespace |
|---|---|---|---|
| `api-gateway` | 8080 | 9090 | `prod` |
| `identity` | 8081 | 9091 | `prod` |
| `payments` | 8082 | 9092 | `prod` |

All services expose:
- `GET /healthz` → `{"status":"ok"}` — used by K8s liveness/readiness probes and post-deploy smoke test
- `GET /metrics` (on metrics port) — Prometheus scrape endpoint

---

## Startup sequence

Every service follows the same `main.go` pattern:

```
config.Load()           → read env vars, fail fast on missing required values
telemetry.Init()        → OTLP trace exporter + Prometheus metrics server
handlers.NewServer()    → register routes, wrap mux with otelhttp
srv.Run(ctx)            → listen, block until SIGTERM/SIGINT, then graceful shutdown
```

Shutdown is signal-driven: SIGTERM cancels the root context, which triggers `http.Server.Shutdown`. In-flight requests are drained before the process exits.

---

## Configuration

All config is loaded from environment variables at startup. There are no config files at runtime — env vars are injected into pods from the `{service}-secrets` Kubernetes Secret.

### Common env vars (all services)

| Variable | Description | Production value |
|---|---|---|
| `ENV` | Runtime environment label | `production` |
| `LOG_LEVEL` | Logging verbosity | `info` |
| `PORT` | HTTP listen port | see table above |
| `DATABASE_URL` | PostgreSQL connection string | from SOPS-encrypted `.env.enc` |
| `OTLP_ENDPOINT` | gRPC OTLP collector address | `otel-collector:4317` |
| `METRICS_PORT` | Prometheus metrics listen address | `:909{n}` |

### api-gateway additional vars

| Variable | Description |
|---|---|
| `IDENTITY_URL` | Internal URL of the identity service |
| `PAYMENTS_URL` | Internal URL of the payments service |

Secrets are stored as SOPS age-encrypted `.env.enc` files. See `config-and-secrets.md` for the encryption/decryption workflow.

---

## CI/CD pipeline

Deployments are triggered automatically on every merge to `main`.

```
merge to main
  → GitHub Actions: test job
      pnpm typecheck, buf lint, bazel test //...
  → GitHub Actions: deploy job (needs: test)
      1. affected-services.sh BASE_SHA HEAD   → ["payments","identity"]
      2. bazel run //apps/{svc}:push -- --tag={sha}   (push image to registry)
      3. scripts/deploy-service.sh {svc} {sha} prod --smoke-test
                  decrypt .env.enc → kubectl create secret
                  helm upgrade --install --atomic --timeout=300s
            → smoke test: GET /healthz, 5 retries × 5 s
```

**Affected-only detection**: `affected-services.sh` computes `bazel query "kind('oci_push', rdeps(//..., set($CHANGED_TARGETS)))"` between the last deployed SHA and HEAD. Only services whose transitive build graph changed get built and deployed.

**Helm values in CI**: the `prod` environment uses values from `deploy/helm/values/develop/{service}/values.yaml`. The `develop/` directory is the canonical set of production-grade values (image pull policy `Always`, real registry, migrations enabled).

---

## Manual deployment

Use these commands when CI is not available or for emergency deploys:

```bash
# Build and push image
bazel run //apps/payments:push -- --tag=<sha>

# Deploy (runs migrations + rollout)
ENV=prod ./scripts/deploy-service.sh payments <sha> prod

# Or via just (kind = local cluster only)
just helm-deploy develop payments
just helm-rollout develop payments <sha>
```

`deploy-service.sh` always runs with `--atomic`: if hooks or the rollout fail, Helm automatically rolls back to the previous revision.

---

## Database migrations

Migrations run as a Kubernetes Job **before** the new pods start, via Helm pre-upgrade hooks:

```
helm upgrade (--atomic)
  → hook weight=-1: ConfigMap with SQL file contents (migrate-configmap.yaml)
  → hook weight=0:  goose Job mounts ConfigMap, runs "goose up" (migrate-job.yaml)
  → rollout: new pods start only after hooks succeed
```

SQL files live at `apps/{service}/migrations/` and are passed to Helm via `--set-file migration.files.{filename}={path}` at deploy time. They are not embedded in the binary.

**Migrations are enabled per service** via `migrationEnabled: true` in `deploy/helm/values/develop/{service}/values.yaml`. The `web` service has no migrations.

**Migration is atomic with the deploy**: if the goose Job fails, `--atomic` triggers a Helm rollback and the old pods keep running. See `database-migrations.md` for the expand-contract discipline required for zero-downtime schema changes.

---

## Observability

### Traces

All services export OTLP traces via gRPC to the address in `OTLP_ENDPOINT`. Every inbound HTTP request generates a span automatically via `otelhttp.NewHandler`. Trace context propagates using W3C Trace Context headers.

Telemetry is initialized with:
```go
telemetry.Init(ctx, telemetry.Config{
    ServiceName:  "payments",
    OTLPEndpoint: cfg.OTLPEndpoint,  // e.g. "otel-collector:4317"
    MetricsPort:  cfg.MetricsPort,   // e.g. ":9092"
})
```

If `OTLP_ENDPOINT` is empty, the trace exporter is skipped — no crash, just no traces.

### Metrics

Prometheus scrapes `:{MetricsPort}/metrics`. The telemetry library registers the default Go runtime and process collectors automatically.

### Health checks

K8s probes hit `GET /healthz`:

| Probe | Initial delay | Period |
|---|---|---|
| Liveness | 5 s | 10 s |
| Readiness | 3 s | 5 s |

Post-deploy smoke test (in `deploy-service.sh --smoke-test`) hits `/healthz` via cluster-internal DNS: `http://{service}.prod.svc.cluster.local/healthz`.

---

## Rollback

**Automatic**: `helm upgrade --atomic` rolls back automatically if hooks or the rollout fail within the 300 s timeout.

**Manual**:
```bash
# Roll back to the previous Helm revision
just helm-rollback develop payments

# Or directly
helm rollback payments --namespace prod

# Check release history
helm history payments --namespace prod
```

Rolling back does not undo migrations — migrations are append-only. If a migration is the root cause, follow the expand-contract pattern to add a corrective forward migration.

---

## Image tags and registry

Production images are pushed to `registry.vtuanjsorg.com/{service}:{git-sha}`. The registry URL and credentials are configured in the Bazel `oci_push` target of each service's `BUILD.bazel`.

Local images use the `local` tag and are loaded into the kind cluster with `kind load docker-image`.

---

## Resource limits

Default Helm chart values (overridable per service):

| | Request | Limit |
|---|---|---|
| CPU | 50m | 500m |
| Memory | 64Mi | 256Mi |

Override in `deploy/helm/values/develop/{service}/values.yaml` if a service needs more.

---

## Known gaps

| Area | Status | Notes |
|---|---|---|
| Auth validation | `NoOpValidator` in use | `libs/go/auth` ships a no-op validator that accepts any token. A real JWT validator must be wired before exposing endpoints externally. |
| Smoke test path | Aligned | `deploy-service.sh` smoke test now hits `/healthz`, matching the registered route. |
| Connection pool tuning | Not configured | `libs/go/database` does not set `SetMaxOpenConns` / `SetMaxIdleConns`. Each service uses Go's default (unlimited). Tune before high-traffic load. |
