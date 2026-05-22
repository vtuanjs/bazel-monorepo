# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Structure

```
deploy/terraform/
├── live/                    # Terragrunt configurations (environment-specific)
│   ├── root.hcl             # Global: provider versions, versions.tf generation
│   ├── local/               # Kind cluster (local state, kubernetes provider only)
│   │   ├── env.hcl          # Local env vars: namespace, image registry, db_host
│   │   ├── networking/namespace/
│   │   └── stateful/postgres/
│   └── cloud/               # AWS EKS (S3 state, aws + kubernetes providers)
│       ├── env.hcl          # Cloud env vars: AWS region, EKS cluster, image registry
│       ├── networking/vpc/, namespace-develop/, namespace-preprod/, namespace-prod/
│       └── stateful/postgres-develop/, postgres-preprod/, postgres-prod/
└── modules/                 # Reusable Terraform modules
    ├── networking/vpc/       # AWS VPC with public/private subnets and NAT gateways
    ├── networking/k8s-namespace/
    ├── stateful/k8s-postgres/   # Postgres StatefulSet in Kubernetes (local)
    └── stateful/rds-postgres/   # AWS RDS Postgres + Secrets Manager (cloud)
```

## Commands

```bash
# Plan/apply a single component
terragrunt plan  --terragrunt-working-dir live/local/stateful/postgres
terragrunt apply --terragrunt-working-dir live/local/stateful/postgres

# Apply an entire group (runs dependencies first)
terragrunt run-all apply --terragrunt-working-dir live/local/stateful
terragrunt run-all apply --terragrunt-working-dir live/cloud/stateful

# Validate without real state (uses mock_outputs)
terragrunt validate --terragrunt-working-dir live/cloud/stateful/postgres-develop

# Destroy a component
terragrunt destroy --terragrunt-working-dir live/local/stateful/postgres
```

## HCL Inheritance Chain

Each `terragrunt.hcl` includes three parent files, resolved upward through the directory tree:

1. `root.hcl` — required_providers, generates `versions.tf` in every module directory
2. `env.hcl` — environment variables (cluster type, AWS region, image registry, `db_host`)
3. `stateful.hcl` / `networking.hcl` — group-level locals (e.g., `storage_class`)

Access parent locals via `include.<alias>.locals.<key>` after setting `expose = true`.

## Module Responsibilities

**`k8s-postgres`** (local only): Deploys a `postgres:16-alpine` StatefulSet. Accepts a `services` list and automatically creates a `{service}-db-credentials` Kubernetes Secret with a `DATABASE_URL` pointing at `{name}.{namespace}.svc.cluster.local:5432/{service}` for each service. Also creates extra databases listed in `databases`.

**`rds-postgres`** (cloud only): Creates an RDS PostgreSQL 16 instance with `deletion_protection = true` and a final snapshot. Stores credentials as JSON in AWS Secrets Manager at `{identifier}/db-credentials`. Password changes are `ignore_changes` — rotate via Secrets Manager only.

**`vpc`**: Full AWS VPC with one NAT gateway per public subnet. Outputs `private_subnet_ids` and `vpc_security_group_ids` consumed by `rds-postgres`.

## State Backends

| Environment | Backend | Location |
|---|---|---|
| `local` | Local filesystem | inside `.terragrunt-cache/` |
| `cloud` | S3 + DynamoDB lock | `vtuanjsorg-tf-state-development`, table `vtuanjsorg-tf-locks` |

## Adding a New Environment or Component

- To add a new cloud environment (e.g., `staging`): copy an existing `cloud/stateful/postgres-*` directory, update `identifier`, `instance_class`, and the `dependency` paths.
- To register a new service with the local Postgres: add its name to the `services` list in `live/local/stateful/postgres/terragrunt.hcl`. This creates a `{service}-db-credentials` Secret automatically.
- To add a new module: create `modules/<group>/<name>/`, then reference it from a live config with `terraform { source = "../../../../modules/<group>//<name>" }` (double slash separates module root from subdirectory).
