# Terraform — Observability

Deploys the observability stack into the Kind cluster via Terragrunt + Helm.
Mirrors the local docker-compose `obs` profile but runs inside Kubernetes.

All modules live under `deployments/terraform/modules/observability/` with
Terragrunt live configs in `deployments/terraform/live/local/observability/`.

---

## Dependency graph

```
namespace (monitoring)
├── jaeger
├── loki
│   ├── alloy          (depends on loki)
│   └── kube-prometheus-stack  (depends on loki — wires Loki datasource)
```

Apply order is resolved automatically by `terragrunt run-all`.

---

## Modules

### namespace

Reuses `modules/networking/k8s-namespace` to create the `monitoring` namespace.
All observability Helm releases are installed here.

### jaeger

Helm chart: `jaeger` from `jaegertracing.github.io/helm-charts` (v3.3.1).

- All-in-one mode with OTLP collector enabled.
- **Badger persistent storage** (not in-memory) — data survives pod restarts.
  - 1Gi PVC, `ReadWriteOnce`.
  - Env vars: `SPAN_STORAGE_TYPE=badger`, `BADGER_EPHEMERAL=false`.
- Services point `OTLP_ENDPOINT` at `jaeger-collector.monitoring.svc.cluster.local:4317`.

### loki

Helm chart: `loki` from `grafana.github.io/helm-charts` (v6.16.0).

- **SingleBinary** deployment mode (1 replica) — simple, suitable for dev/staging.
- Filesystem storage, TSDB schema v13, 7-day retention.
- No gateway, no caches — minimal footprint.
- Alloy and Grafana reach Loki at `loki.monitoring.svc.cluster.local:3100`.

### alloy

Helm chart: `alloy` from `grafana.github.io/helm-charts` (v0.9.2).

- Log collector replacing the deprecated Promtail.
- Uses **Kubernetes pod discovery** (not file tailing like docker-compose).
  - Discovers pods with label `app=iam-service` in namespace `develop`.
  - Relabels: `pod`, `namespace`, `app`.
- Pipeline: `discovery.kubernetes` → `loki.source.kubernetes` → `loki.process`
  (JSON parse, extract `time`/`level`) → `loki.write` (push to Loki).
- Alloy config is passed inline from the Terragrunt `inputs` block.

### kube-prometheus-stack

Helm chart: `kube-prometheus-stack` from `prometheus-community` (v65.5.1).

Bundles Prometheus + Grafana + Alertmanager. Custom config:

- `podMonitorSelectorNilUsesHelmValues = false` — scrapes PodMonitors from all
  namespaces (so the service chart's PodMonitor in `develop` is picked up).
- Grafana datasources provisioned automatically:
  - **Prometheus** (bundled)
  - **Jaeger** — `jaeger-query.monitoring.svc.cluster.local:16686`
  - **Loki** — `loki.monitoring.svc.cluster.local:3100`
- Grafana admin password pulled from SOPS-encrypted `tokens.enc.yaml`
  (key: `grafana_admin_password`).

---

## Commands

```bash
# Format all Terraform/Terragrunt files
just tg-fmt

# Plan the full observability group
just kind-tg observability plan
# or run-all:
terragrunt run-all plan --working-dir=deployments/terraform/live/local/observability

# Apply a single module
just kind-tg observability/loki apply

# Apply the full observability group (respects dependency order)
terragrunt run-all apply --auto-approve --working-dir=deployments/terraform/live/local/observability

# Destroy everything
terragrunt run-all destroy --working-dir=deployments/terraform/live/local/observability
```

---

## Docker-compose vs Kubernetes differences

| Aspect | docker-compose (`just obs-up`) | Kubernetes (Terragrunt) |
|---|---|---|
| Alloy log source | File tailing (`app.log` on host) | Kubernetes pod discovery |
| Jaeger storage | Badger on named volume | Badger on PVC (1Gi) |
| Loki mode | Single binary, local config file | Helm-managed SingleBinary |
| Grafana password | Anonymous (no login) | From `tokens.enc.yaml` |
| Prometheus config | Static file (`prometheus.yml`) | Operator + PodMonitor CRDs |

---

## Adding another service

1. **Metrics** — enable `metrics.podMonitor.enabled: true` in the service's Helm
   values. The Prometheus Operator picks it up automatically.
2. **Traces** — set `OTLP_ENDPOINT: jaeger-collector.monitoring.svc.cluster.local:4317`
   in the service's Helm values `env` block.
3. **Logs** — add another `discovery.kubernetes` + `loki.source.kubernetes` block
   in the Alloy config (in `alloy/terragrunt.hcl`), targeting the new service's
   pod label.

---

## TODO / future enhancements

- [ ] Add Alloy RBAC — currently relies on the default service account; a
      dedicated `ClusterRole` with pod list/watch permissions is needed for
      multi-namespace discovery.
- [ ] Cloud environment — create `live/cloud/observability/` with managed
      backends (S3 for Loki, Elasticsearch/OpenSearch for Jaeger).
- [ ] Alerting rules — add PrometheusRule CRDs for error-rate / latency alerts.
- [ ] Tempo migration — consider replacing Jaeger with Grafana Tempo for a
      fully Grafana-native stack (Loki + Tempo + Mimir).
- [ ] Dashboard provisioning — port the `iam-rpc.json` dashboard to the
      kube-prometheus-stack Grafana (currently only in docker-compose Grafana).
- [ ] Log rotation / retention — configure Loki compactor limits for
      cloud environments.
