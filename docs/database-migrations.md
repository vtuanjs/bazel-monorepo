# Database Migrations

All services use [goose](https://github.com/pressly/goose) for schema migrations.

## Expand-contract rule

All migrations must be **backwards-compatible** with the running service:
- **Expand**: Add nullable columns, new tables, new indexes — always safe.
- **Contract**: Remove or rename columns only after all code references are removed and deployed.
- Never rename or drop a column in the same release as the code change that removes it.

## Local development

Migrations are run via goose:

```bash
just deps  # Start postgres
just migrate-local api-gateway
```

## Production (K8s)

Migrations run as a Helm pre-upgrade hook (K8s Job) before the Deployment rollout:

1. SQL files from `apps/<service>/migrations/` are passed to Helm via `--set-file`
2. A ConfigMap is created with the SQL file contents
3. A goose Job mounts the ConfigMap and runs `goose up`
4. On Job success: new pods roll out
5. On Job failure: `--atomic` triggers Helm rollback, old pods keep running

Orchestrated by `helm upgrade --atomic` (see `Justfile` helm recipes).

## Dangerous migrations

For destructive operations (DROP TABLE, DROP COLUMN):
1. Open a dedicated migration PR with @vtuanjsorg/platform review required
2. Deploy to staging first; verify with a full regression test
3. Use a manual approval gate in CI before production

## Ownership

Each service owns its own database, schema, and migration files:
- `apps/<service>/migrations/`
- Cross-service data flows through proto APIs only — never shared schemas
