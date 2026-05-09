# Config and Secrets

How service configuration and secrets are loaded, encrypted, and injected across environments.

---

## Overview

Every service loads config by merging three YAML layers in order:

```
APP_COMMON  →  APP_CONFIGS  →  APP_SECRETS
(shared)       (per-service)   (per-service, SOPS-encrypted)
```

Each layer is an environment variable containing raw YAML. Later layers override earlier ones. `APP_SECRETS` is SOPS-encrypted with age — the app decrypts it at startup using the age private key from the environment.

---

## File layout

```
local/                              # native bazel run / ibazel (localhost URLs)
├── .gitignore                      # ignores */.env.yaml
├── common.yaml                     # shared across all services
├── docker-compose.yml              # infra + app services for Docker-based dev
├── payments/
│   ├── configs.yaml                # service config (localhost DB)
│   ├── secrets.enc.yaml            # committed defaults (localhost credentials)
│   └── .env.yaml                   # personal override — gitignored, optional
├── identity/                       # same structure
└── api-gateway/                    # no secrets (no secrets.enc.yaml)

deploy/helm/values/
├── .gitignore                      # ignores kind/*/secrets.enc.yaml
├── kind/                           # kind cluster (Docker hostnames)
│   ├── common.yaml
│   ├── payments/
│   │   ├── values.yaml             # Helm overrides (image, replicas, etc.)
│   │   ├── configs.yaml            # service config (postgres:5432)
│   │   └── secrets.enc.yaml        # plaintext locally, gitignored
│   ├── identity/                   # same structure
│   └── api-gateway/
└── develop/
    ├── common.yaml
    ├── payments/
    │   ├── values.yaml
    │   ├── configs.yaml
    │   └── secrets.enc.yaml        # SOPS-encrypted with age, committed
    ├── identity/                   # same structure
    └── api-gateway/
```

**Key difference:** `local/` uses `localhost:5432` for native bazel run; `kind/` uses `postgres:5432` (Docker/K8s service name).

---

## SOPS + age

Secrets files are encrypted with [SOPS](https://github.com/getsops/sops) using [age](https://age-encryption.org) keys. No cloud account or billing required.

Configured in `.sops.yaml` at the repo root. The age public key is stored there; the private key lives only on developer machines and in the `SOPS_AGE_KEY` CI secret.

### Encrypting a secrets file

```bash
sops --encrypt --in-place deploy/helm/values/develop/payments/secrets.enc.yaml
```

### Editing an encrypted file

```bash
sops deploy/helm/values/develop/payments/secrets.enc.yaml
```

SOPS opens the file decrypted in your editor and re-encrypts on save.

### Required setup

Generate your age keypair and export the private key:

```bash
age-keygen -o ~/.config/sops/age/vtuanjsorg.txt
export SOPS_AGE_KEY_FILE=~/.config/sops/age/vtuanjsorg.txt  # add to shell profile
```

See [setup-gcp-kms-sops.md](./setup-gcp-kms-sops.md) for full setup, adding team members, and the GCP KMS migration path.

---

## Runtime decryption

The app decrypts `APP_SECRETS` at startup using the `pkg-config` library (`libs/go/pkg-config`). It detects SOPS encryption by checking for a `sops:` key in the YAML, then calls the SOPS SDK with the age key from `SOPS_AGE_KEY`.

```
APP_SECRETS (encrypted YAML)
    ↓  pkg-config detects sops: key
    ↓  calls sops/v3/decrypt.Data()
    ↓  SOPS reads age key from SOPS_AGE_KEY env var
    ↓  age decrypts the data key
    ↓  plaintext YAML merged into Config struct
```

No decryption happens at deploy time. The encrypted content is stored in a K8s Secret alongside the age private key, and the app decrypts it at runtime.

---

## Local development (bazel run / ibazel)

Load the env vars from `local/`, then run:

```bash
# Load config into shell
eval "$(just env-local payments)"

# Run the service
bazel run //apps/payments/cmd/payments
```

`just env-local SERVICE` sets:
- `APP_COMMON` — content of `local/common.yaml`
- `APP_CONFIGS` — content of `local/<service>/configs.yaml`
- `APP_SECRETS` — content of `local/<service>/.env.yaml` if non-empty, otherwise `secrets.enc.yaml`

`secrets.enc.yaml` is committed with sensible localhost defaults and works out of the box. Create `.env.yaml` (gitignored) only if you need personal overrides — a different DB host, credentials, or any config key:

```yaml
# local/payments/.env.yaml  (gitignored — your personal overrides)
database:
  url: postgresql://myuser:mypass@myhost:5432/mydb
```

`.env.yaml` is the final merge layer, so it can override any key from COMMON or CONFIGS too.

Age credentials (`SOPS_AGE_KEY_FILE`) are only required locally if you need to **encrypt or edit** a `develop/` secrets file via SOPS. See [setup-gcp-kms-sops.md](./setup-gcp-kms-sops.md) for full setup.

## Docker Compose development

For running services as Docker containers (instead of native bazel run):

```bash
just deps                            # start infra only (postgres, redis, nats)
just payments-dev                    # infra + payments image
just all-dev                         # infra + all service images
```

Config is injected via `APP_COMMON` and `APP_CONFIGS` directly in `local/docker-compose.yml`. No secrets file needed — the DB URL is embedded in `APP_CONFIGS` for Docker-based local dev.

---

## Kubernetes injection

In K8s (kind or develop), config is injected as env vars from a ConfigMap and Secret:

| Env var | Source | Content |
|---|---|---|
| `APP_COMMON` | `<service>-config` ConfigMap, key `common.yaml` | Shared YAML |
| `APP_CONFIGS` | `<service>-config` ConfigMap, key `configs.yaml` | Service YAML |
| `APP_SECRETS` | `<service>-secrets` K8s Secret, key `secrets.yaml` | SOPS-encrypted YAML |
| `SOPS_AGE_KEY` | `<service>-secrets` K8s Secret, key `age-key` | age private key |

### Creating the K8s Secret (CI/CD or manual)

```bash
# Pushes the encrypted file content + age key into a K8s Secret
just helm-secret develop payments
```

---

## Adding a new service

1. Create `local/<service>/configs.yaml` and `secrets.enc.yaml` (plaintext, localhost URLs)
2. Create `deploy/helm/values/kind/<service>/` and `deploy/helm/values/develop/<service>/`
3. Encrypt `develop/<service>/secrets.enc.yaml` with SOPS
4. In `apps/<service>/internal/config/config.go`, call:
   ```go
   func Load() (*Config, error) {
       return configs.Load[Config]("APP_COMMON", "APP_CONFIGS", "APP_SECRETS")
   }
   ```
   Omit `"APP_SECRETS"` if the service has no secrets.
5. No changes to `main.go` — config loading is flag-free.

---

## Service config struct

Each service defines its own `Config` struct with `yaml:` tags. Fields from later layers override earlier ones:

```go
type Config struct {
    Env         string         `yaml:"env"`
    LogLevel    string         `yaml:"log_level"`
    Port        string         `yaml:"port"`
    AutoMigrate bool           `yaml:"auto_migrate"`
    Database    DatabaseConfig `yaml:"database"`
}

type DatabaseConfig struct {
    URL string `yaml:"url"`
}
```

`common.yaml` sets `env` and `log_level`. `configs.yaml` sets `port` and `auto_migrate`. `secrets.enc.yaml` sets `database.url`.
