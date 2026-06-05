# Checklists

## Create a new service

### 1. App skeleton (`apps/<service>/`)

- [ ] Create `apps/<service>/` directory
- [ ] Clone existing code
- [ ] Setup env
- [ ] Setup Dockerfile for web
- [ ] Run `go mod tidy && bazel mod tidy && bazel run //:gazelle` to wire up Bazel targets

### 2. OCI image targets (`apps/<service>/BUILD.bazel`)

Add manually (Gazelle does not generate these):

```python
load("@rules_oci//oci:defs.bzl", "oci_image", "oci_load", "oci_push")
load("@rules_pkg//:pkg.bzl", "pkg_tar")
load("@rules_pkg//pkg:mappings.bzl", "pkg_attributes", "pkg_files")

pkg_tar(
    name = "binary_layer",
    srcs = ["//apps/<service>/cmd/api:<service>"],
    package_dir = "/app",
)

oci_image(
    name = "image",
    base = "@distroless_base",
    entrypoint = ["/app/<service>"],
    tars = [":binary_layer"],
)

oci_load(
    name = "load",
    image = ":image",
    repo_tags = ["vtuanjsorg/<service>:local"],
)

oci_push(
    name = "push",
    image = ":image",
    repository = "docker.io/vantuan1303/<service>",
)
```

- [ ] Add `image`, `load`, `push` targets following the pattern above

### 3. Proto contract (`proto/<service>/v1/`)

- [ ] Create `proto/<service>/v1/<service>.proto`
- [ ] Add `proto/<service>/v1/BUILD.bazel` following existing proto packages
- [ ] Run `bazel build //proto/...` to generate Go stubs (not committed)
- [ ] Run `cd proto && buf generate --template buf.gen.ts.yaml` and commit TS stubs to `libs/ts/api-client/src/gen/`

### 4. Helm values

Local cluster (`deployments/helm/values/local/develop/<service>/`):

- [ ] Create `values.yaml`:
  ```yaml
  name: <service>
  image:
    repository: vtuanjsorg
    tag: local
    pullPolicy: Never
  port: <port>
  migrationEnabled: true   # if the service has a DB
  env:
    KEY: "value"
  ```
- [ ] Create `.env` with plaintext secrets, then encrypt:
  ```bash
  just encrypt-env-path deployments/helm/values/local/develop/<service>/.env
  ```
- [ ] Commit `.env.enc`; verify `.env` is gitignored

Cloud cluster (`deployments/helm/values/cloud/develop/<service>/`):

- [ ] Create `values.yaml`:
  ```yaml
  name: <service>
  image:
    repository: registry.vtuanjsorg.com
    pullPolicy: Always
  port: <port>
  ```
- [ ] Create and encrypt `.env.enc` for cloud secrets

### 5. Register the database

**`local/docker-compose.yml`** — two places:

- [ ] Add `<service_db>` to the postgres entrypoint `for db in ...` loop (use underscores, e.g. `my_service`):
  ```sh
  for db in iam identity payments api_gateway <service_db>; do
  ```
- [ ] Add a service entry under `services:` (use hyphens for the service name, underscore for the DB name):
  ```yaml
  <service>:
    image: vtuanjsorg/<service>:local
    profiles: ["<service>", "full"]
    ports:
      - "<port>:<port>"
    depends_on:
      postgres:
        condition: service_healthy
    env_file:
      - apps/<service>/.env
      - path: apps/<service>/.env.local
        required: false
    environment:
      DATABASE_URL: postgresql://postgres:dev@postgres:5432/<service_db>?sslmode=disable
  ```

**`deployments/terraform/live/<environment>/stateful/postgres/terragrunt.hcl`** — add the service name to the `services` list:

- [ ] Add `"<service>"` to `inputs.services` (Terraform creates the `<service>-db-credentials` Secret automatically):
  ```hcl
  services = ["api-gateway", "identity", "iam-service", "payments", "<service>"]
  ```

### 6. Update Justfile hardcoded service lists

Three recipes in `Justfile` contain an explicit list of services:

- [ ] `run` (line ~14) — add `just decrypt-env <service>` and `just migrate <service>` calls, and update the summary `echo`
- [ ] `build-all` (line ~47) — add `just build <service>`
- [ ] `kind-helm-deploy-all` (line ~346) — add `just kind-helm-deploy <service>`

### 7. Register the app in CI / build pipelines

Three places must be updated together:

- [ ] `.github/actions/app-list/action.yml` — add `<service>` to the `APPS` variable:
  ```bash
  APPS="api-gateway,payments,identity,iam-service,web,<service>"
  ```
- [ ] `.github/workflows/tbd.build.yml` — update the `apps` input default to match:
  ```yaml
  default: 'api-gateway,payments,identity,iam-service,web,<service>'
  ```
- [ ] `.github/workflows/tbd.deploy.yml` — update the `apps` input default to match

### 8. Local smoke test

- [ ] `just deps` — start Postgres, Redis, NATS
- [ ] `just migrate <service>` — run migrations
- [ ] `just dev <service>` — confirm hot-reload starts cleanly
- [ ] `just kind-helm-deploy <service>` — deploy to local Kind cluster
- [ ] `bazel test //apps/<service>/...` — all unit tests pass

### 9. Verify CI

- [ ] Open a PR — `ci-gate` job passes (proto lint, Go tests, affected-targets detection picks up the new app)
- [ ] Confirm `tbd.build` workflow lists the new service in its matrix
