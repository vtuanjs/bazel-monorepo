# Documentation Index

## Getting Started

| Document | Audience | Purpose |
|---|---|---|
| [ONBOARDING.md](ONBOARDING.md) | New engineers | First-time setup (~2 hours) |
| [LOCAL_DEVELOPMENT.md](LOCAL_DEVELOPMENT.md) | All engineers | Day-to-day dev patterns |

## Architecture & Operations

| Document | Audience | Purpose |
|---|---|---|
| [architecture.md](architecture.md) | Tech leads, platform engineers | Authoritative spec for repo structure and conventions |
| [TEAM_OPERATIONS.md](TEAM_OPERATIONS.md) | Tech leads, managers | Multi-team coordination, ownership, ADRs |
| [go-production.md](go-production.md) | Engineers deploying/operating services | Production-specific concerns |

## Topic Guides

| Document | Topic |
|---|---|
| [config-and-secrets.md](config-and-secrets.md) | SOPS encryption, env var loading, K8s secret injection |
| [database-migrations.md](database-migrations.md) | Goose migrations, expand-contract pattern |
| [setup-gcp-kms-sops.md](setup-gcp-kms-sops.md) | Initial SOPS/age keypair setup, GCP KMS migration |
| [setup-ci-secrets.md](setup-ci-secrets.md) | GitHub Actions secrets and GCP Workload Identity |

## Team Runbooks

| Team | Runbook |
|---|---|
| Payments | [teams/payments.md](teams/payments.md) |
| Identity | [teams/identity.md](teams/identity.md) |
| Frontend | [teams/frontend.md](teams/frontend.md) |

## Architecture Decision Records

See [adr/](adr/) for past decisions.

## Reading Order

1. **New engineer?** Start with [ONBOARDING.md](ONBOARDING.md), then [LOCAL_DEVELOPMENT.md](LOCAL_DEVELOPMENT.md), then your [team runbook](teams/).
2. **Understanding the system?** Read [architecture.md](architecture.md).
3. **Working across teams?** Read [TEAM_OPERATIONS.md](TEAM_OPERATIONS.md).
