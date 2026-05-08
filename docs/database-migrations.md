# Database Migrations

All services use [goose](https://github.com/pressly/goose) for schema migrations.

## Expand-contract rule

All migrations must be **backwards-compatible** with the running service:
- **Expand**: Add nullable columns, new tables, new indexes — always safe.
- **Contract**: Remove or rename columns only after all code references are removed and deployed.
- Never rename or drop a column in the same release as the code change that removes it.

## Local development

Migrations run automatically via `AUTO_MIGRATE=true` (set by default in docker-compose).
To run manually:

```bash
just deps  # Start postgres
just migrate-local api-gateway
```

Or run natively:

```bash
bazel run //apps/api-gateway/cmd/api-gateway -- migrate
```

## Production (K8s)

Migrations run as a K8s Job before the Deployment rollout:

1. Apply the migrate Job from `deploy/migrate-job.yaml.tmpl`
2. Wait for Job completion
3. Roll out the new Deployment image
4. On Job failure: abort, do not roll out

Orchestrated by `scripts/deploy-service.sh`.

## Dangerous migrations

For destructive operations (DROP TABLE, DROP COLUMN):
1. Open a dedicated migration PR with @vtuanjsorg/platform review required
2. Deploy to staging first; verify with a full regression test
3. Use a manual approval gate in CI before production

## Ownership

Each service owns its own database, schema, and migration files:
- `apps/<service>/internal/migrations/sql/`
- Cross-service data flows through proto APIs only — never shared schemas
