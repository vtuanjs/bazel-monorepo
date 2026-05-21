---
name: internal-config-create
description: Creates an internal config key migration for mastermgmt. Trigger on: add internal config, create config key, internal config migration.
---

Creates `migrations/mastermgmt/{NNNN}_migrate.up.sql` inserting rows into `public.configuration_key`.

## Steps

### 1. Find next migration number

```bash
ls migrations/mastermgmt/ | grep -E '^[0-9]+_migrate' | sort -n | tail -1
```

Add 1, keep same digit width (e.g. `1390` → `1391`).

### 2. Collect config details

| Field | Default | Notes |
|-------|---------|-------|
| `config_key` | *(required)* | dot-separated, e.g. `syllabus.feature.enabled` |
| `value_type` | `boolean` | also: `string`, `json` |
| `default_value` | `false` | `''` for string, `[]` for json |
| `description` | *(optional)* | human-readable |

**Only ask if `config_key` is missing.** Assume `boolean`/`false` unless user says otherwise.

### 3. Write migration

```sql
INSERT INTO public.configuration_key(
    config_key, value_type, default_value,
    configuration_type, description, created_at, updated_at
)
VALUES(
    'your.config.key',
    'boolean',
    'false',
    'CONFIGURATION_TYPE_INTERNAL',
    'Optional description',
    NOW(), NOW()
) ON CONFLICT DO NOTHING;
```

For multiple keys, add additional `(...)` value tuples before `ON CONFLICT DO NOTHING`. Always include `ON CONFLICT DO NOTHING` for idempotency.

### 4. Run gen-db-schema

```bash
make gen-db-schema
```

Re-run if the migration file is updated after the initial run.
