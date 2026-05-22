# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Structure

```
deploy/helm/
├── charts/service/      # Single reusable chart for all microservices
└── values/
    ├── local/develop/   # Kind cluster — one subdirectory per service
    └── cloud/develop/   # Remote cluster — one subdirectory per service
```

Each service directory under `values/` contains:
- `values.yaml` — Helm values override
- `.env.enc` — SOPS/Age-encrypted secrets (committed)
- `.env` — Decrypted secrets (gitignored, generated at deploy time)

Services: `api-gateway`, `iam`, `identity`, `payments`, `web`

## Local Development Commands

All Helm operations go through Justfile recipes (run from repo root):

```bash
# Full deploy: build image, load into kind, helm install/upgrade
just kind-helm-deploy <service>

# Update only the image tag (no rebuild)
just kind-helm-rollout <service> <tag>

# Push encrypted .env as a Kubernetes Secret
just kind-helm-secret <service>

# Render templates locally without deploying (debugging)
just kind-helm-render <service>

# List all releases
just kind-helm-status

# Rollback to previous release
just kind-helm-rollback <service>

# Deploy all services
just kind-helm-deploy-all
```

Deploy script directly (e.g., from CI):
```bash
# SERVICE IMAGE_TAG CLUSTER NAMESPACE [--smoke-test]
./scripts/deploy/service.sh identity abc1234 local develop
./scripts/deploy/service.sh identity - local develop   # "-" keeps values.yaml tag
```

Secret management:
```bash
just decrypt-env-path deploy/helm/values/local/develop/<service>/.env.enc
just encrypt-env-path deploy/helm/values/local/develop/<service>/.env
just edit-env-path    deploy/helm/values/local/develop/<service>/.env.enc
just rotate-sops-keys   # re-encrypt all .env.enc with updated Age keys
```

## Chart Architecture

One chart (`charts/service/`) handles all services. Service-specific behaviour is controlled entirely by values files — never by chart branching.

**Key values:**

| Field | Purpose |
|---|---|
| `name` | Service name; drives all Kubernetes resource names |
| `migrationEnabled` | Set `true` to create the pre-upgrade migration Job + ConfigMap |
| `dbCredentialsSecret` | Name of an external Secret that holds `DATABASE_URL` for the migration Job. Leave empty when `DATABASE_URL` is in `<name>-secrets`. |
| `env` | Non-sensitive vars → ConfigMap. Secrets belong in the `<name>-secrets` K8s Secret. |
| `image.pullPolicy: Never` | Required for local kind images (never pulled from registry) |

**Migration flow (when `migrationEnabled: true`):**
1. Pre-upgrade hook creates `<name>-migrations` ConfigMap from `apps/<service>/migrations/*.sql` (injected at deploy time via `--set-file`).
2. Pre-upgrade hook runs `<name>-migrate` Job using Goose against the database.
3. Deployment rolls out only after the Job succeeds.

## Adding a New Service

1. Create `values/local/develop/<service>/values.yaml` and `values/cloud/develop/<service>/values.yaml`.
2. Follow the existing pattern — set `name`, `image`, `port`, and `env` at minimum.
3. If the service needs DB migrations, set `migrationEnabled: true` and ensure `apps/<service>/migrations/` contains the `.sql` files.
4. Create and encrypt the secrets file: add a `.env`, then `just encrypt-env-path deploy/helm/values/local/develop/<service>/.env`.

## Environment Differences

| | Local | Cloud |
|---|---|---|
| Registry | `vtuanjsorg` | `registry.vtuanjsorg.com` |
| `image.pullPolicy` | `Never` | `Always` |
| Migration image | `vtuanjsorg/goose:local` | `ghcr.io/pressly/goose:latest` |
| Atomic rollout | No | Yes (preprod/prod only) |

## Naming Conventions

- Kubernetes resources: `{name}` (Deployment, Service), `{name}-env` (ConfigMap), `{name}-secrets` (Secret), `{name}-migrations` (migration ConfigMap), `{name}-migrate` (Job)
- Web service uses `NodePort 30000`; all others use `ClusterIP`
- Health probe default: `GET /healthz`
