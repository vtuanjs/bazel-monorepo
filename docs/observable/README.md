# Observability

The local observability stack for this monorepo. Three signals — **metrics**,
**traces**, **logs** — collected from the services and unified in a single
**Grafana** pane.

Everything lives in `local/docker-compose.yml` under the opt-in `obs` profile
(also included in `full`) and is configured from `local/observability/`.

```bash
just obs-up      # start the stack (Grafana, Prometheus, Jaeger, Loki, Alloy)
just obs-down    # stop it
```

---

## The three signals

| Signal | Emitted by the service as | Collector | Store | Queried in Grafana via |
|---|---|---|---|---|
| **Metrics** | OTel → Prometheus `/metrics` endpoint | Prometheus (scrape) | Prometheus TSDB | Prometheus datasource |
| **Traces** | OTel → OTLP/gRPC export | — (direct to Jaeger) | Jaeger | Jaeger datasource |
| **Logs** | `log/slog` JSON → `logs/app.log` | Alloy (tail file) | Loki | Loki datasource |

The pattern is the same in each row: the service produces the signal, something
collects it, something stores it, and Grafana reads it back.

---

## Architecture

```
                          iam-service
                          ┌──────────────────────────────────────┐
                          │  OTel SDK                  log/slog    │
                          │   ├── metrics ──► /metrics (:9001)     │
                          │   ├── traces  ──► OTLP gRPC            │
                          │   └──────────────────────► app.log     │
                          └────┬──────────────┬──────────────┬─────┘
                               │              │              │
                  scrape /metrics      OTLP :4317       tail file
                               │              │              │
                        ┌──────▼─────┐  ┌─────▼──────┐  ┌────▼─────┐
                        │ Prometheus │  │   Jaeger   │  │  Alloy   │
                        │   :9090    │  │  :16686    │  │ :12345   │
                        └──────┬─────┘  └─────┬──────┘  └────┬─────┘
                               │              │         push │ :3100
                               │              │         ┌────▼─────┐
                               │              │         │   Loki   │
                               │              │         │  :3100   │
                               │              │         └────┬─────┘
                               │ datasource   │ datasource   │ datasource
                               └──────────────┼──────────────┘
                                       ┌──────▼──────┐
                                       │   Grafana   │  :8001
                                       └─────────────┘
```

There is **no OTEL Collector** in the middle — services export OTLP traces
straight to Jaeger and expose `/metrics` for Prometheus to scrape. Keeps the
local stack simple.

---

## Components

### Grafana — `:8001`
The single pane of glass. Anonymous access with Admin role (no login) for
frictionless local use. Datasources and dashboards are **provisioned from
files**, so they exist the moment Grafana starts:

- `local/observability/grafana/provisioning/datasources/datasources.yml` —
  Prometheus (default), Jaeger, Loki.
- `local/observability/grafana/provisioning/dashboards/dashboards.yml` +
  `local/observability/grafana/dashboards/*.json` — the **IAM RPC** dashboard
  (request rate, error rate, latency p95, goroutines, plus Loki log-volume and a
  live logs panel).

> Host ports 3000/3001 are taken by iam-web/wms-web, so Grafana is exposed on **8001**.

### Prometheus — `:9090` (metrics)
Scrapes the service `/metrics` endpoint (OTel Prometheus exporter, served on
`METRICS_PORT` = `:9001`). Config: `local/observability/prometheus/prometheus.yml`.
Two targets cover both run modes — `iam-service:9001` (compose) and
`host.docker.internal:9001` (host-run `just dev iam-service`); the unused one is
marked DOWN, which is expected.

### Jaeger — `:16686` (traces)
`jaegertracing/all-in-one` with OTLP enabled. Services export spans over OTLP
gRPC to `OTLP_ENDPOINT`:

- `jaeger:4317` over the compose network (set in the compose `iam` profile)
- `localhost:4317` for a host-run service (default in `apps/iam-service/.env`)

Leave `OTLP_ENDPOINT` empty to disable tracing.

### Loki — `:3100` (log storage)
Single-binary Loki, filesystem storage, 7-day retention. It only **stores and
queries** logs — it does not collect them; Alloy does that. Config:
`local/observability/loki/loki.yml`.

### Alloy — `:12345` (log collector)
**Grafana Alloy** tails the services' rotating slog files and pushes them to
Loki. Replaces the deprecated Promtail. Config (Alloy's HCL-style syntax):
`local/observability/alloy/config.alloy`.

Pipeline:

```
local.file_match  →  loki.source.file  →  loki.process  →  loki.write
 (find app.log)       (tail -f)            (parse JSON)      (push to Loki)
```

Because the logs are JSON (`log/slog`), `loki.process` lifts fields out of the
payload: `time` becomes the log entry's real timestamp, and `level` is promoted
to a queryable label. The host log dir (`apps/iam-service/logs`) is mounted
read-only into the container at `/var/log/iam-service`, so the same path works
whether the service runs in compose or on the host.

**Log rotation.** The logger rotates the file via lumberjack (100 MB, 7
backups, gzip) by renaming `app.log` → `app-<ts>.log` and opening a fresh
`app.log` — *not* copytruncate. Alloy follows the active file across the rename
by inode, draining the rotated file to EOF before switching, so no lines are
lost or duplicated. The match targets `app.log` exactly (not `*.log`) so rotated
backups are never picked up; the gzipped `.gz` backups wouldn't match anyway.

Alloy ships a live component-graph UI at **http://localhost:12345** — useful for
seeing whether log lines are flowing through to Loki.

---

## Ports

| Service | Host port | Purpose |
|---|---|---|
| Grafana | 8001 | UI / single pane |
| Prometheus | 9090 | metrics UI + scrape store |
| Jaeger | 16686 | trace UI |
| Jaeger OTLP | 4317 / 4318 | span ingest (gRPC / HTTP) |
| Loki | 3100 | log store + query API |
| Alloy | 12345 | collector UI |
| iam-service `/metrics` | 9001 | Prometheus scrape target |

---

## How to use it

1. Run a service so it emits signals:
   ```bash
   just dev iam-service          # host (OTLP_ENDPOINT=localhost:4317)
   # or via compose:  just all-dev
   ```
2. Start the stack: `just obs-up`
3. Open Grafana at **http://localhost:8001**:
   - **Dashboards → IAM RPC** for RPC metrics + logs side by side.
   - **Explore → Prometheus** for ad-hoc metric queries (PromQL).
   - **Explore → Jaeger** to search traces by service/operation.
   - **Explore → Loki** for logs, e.g.:
     ```logql
     {service="iam-service"}                    # all logs
     {service="iam-service", level="ERROR"}     # errors only
     {service="iam-service"} |= "database"       # text search
     ```

---

## Adding another service

The stack is wired for iam-service only. To onboard another service:

- **Metrics** — add its `/metrics` target to `prometheus.yml`.
- **Traces** — set its `OTLP_ENDPOINT` to `jaeger:4317` (compose) /
  `localhost:4317` (host). No collector changes needed.
- **Logs** — add a `local.file_match` + `loki.source.file` block (or extend the
  glob) in `config.alloy`, and mount the service's log dir into the Alloy
  container in `local/docker-compose.yml`.
