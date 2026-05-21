---
name: adhoc-script
description: Ad-hoc bash scripts for one-off DB changes in scripts/ad-hoc/. TRIGGERS: "create an ad-hoc script", "write a one-off SQL for prod", "ad-hoc for architect/eureka/usermgmt/etc.", "I need to update data in prod/stag/preprod"
argument-hint: "<description> [team] [env]"
---

Create an ad-hoc database script for: $ARGUMENTS

**Path:** `scripts/ad-hoc/sql/{team}/{feature}/{YYYYMMDD}-{description}-{env}.bash`
Env (prod/preprod/stag/dorp/uat) must be the last filename segment. Ex: `sql/eureka/quiz/20260410-backfill-deleted-quizzes-stag.bash`

## Team → DB

| Team(s) | DB |
|---------|-----|
| `bob` | `bob` |
| `eureka`, `syllabus` | `eureka` |
| `usermgmt` | `usermgmt` |
| `adobo`, `payment` | `fatima` |
| `lesson` | `lessonmgmt` |
| `notificationmgmt` | `notificationmgmt` |
| `timesheet` | `timesheet` |
| `chat` | `tom` |
| `grade` | `grade` |
| `entryexitmgmt` | `entryexitmgmt` |
| `architect`, `platform` | varies |

## Template

```bash
#!/bin/bash
# {description} | Env: {env} | Ticket: {ticket-id}
set -euo pipefail
DB_NAME="{database}"
psql -h "${DB_HOST}" -U "${DB_USER}" -d "${DB_PREFIX}${DB_NAME}" -p "${DB_PORT}" \
     -v ON_ERROR_STOP=1 --single-transaction --echo-all <<EOF
-- {SQL here}
EOF
```

**Rules:** never hardcode DB creds (`DB_HOST`/`DB_USER`/`DB_PREFIX`/`DB_PORT` injected by executor); `ON CONFLICT DO NOTHING` for idempotency; document CLI args in top comments.

## Steps

1. Parse team, feature, env, SQL intent
2. Build path using today's date and naming format
3. Write script with correct `DB_NAME` and SQL (`-- TODO: add SQL here` if unknown)
4. Confirm path to user
