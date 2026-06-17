---
name: commit
description: "Commit staged/unstaged changes as multiple logical commits — one per step. Triggers on: /commit, commit code, commit changes, commit and push."
model: haiku
context: fork
---

## Task

Commit all pending changes as **separate commits per logical step** — never squash unrelated changes into one commit.

### Step 1 — Inspect changes

```
git status
git diff HEAD
```

Include all changes — tracked, staged, and untracked. Never skip any files (including `.claude/`, generated files). **Always check `git status`** — untracked files won't appear in `git diff HEAD`.

### Step 2 — Group into logical commits

| Group | Pattern |
|-------|---------|
| proto + generated pb | `proto/**/*.proto`, `pkg/manabuf/**/*.pb.go`, `*_grpc.pb.go` |
| RBAC / auth | `cmd/server/*/auth.go` |
| domain / model | `*/domain/*.go` |
| usecase | `*/usecase/*.go` (non-test) |
| repository | `*/repositor*/*.go` (non-test) |
| transport / handler | `*/transport/**/*.go` (non-test) |
| mocks (generated) | `mock/**/*.go` |
| migrations / sqlc | `migrations/**/*.sql`, `**/db/*.go` |
| tests | `*_test.go` |
| config / docs / skills | `*.md`, `*.yaml`, `.claude/**` |

Rules: one responsibility = one commit; generated files go with the commit that required them; test files go with the implementation they test.

### Step 3 — Commit each group lowest→highest level

Order: proto → auth → domain → repo → usecase → transport → config/docs. Adapt to what layers actually changed.

For each group:
1. `git add <explicit file paths>` — include untracked files
2. `git commit -m "<type>: <summary ≤72 chars>"`

Types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`

### Step 4 — Verify

```
git log --oneline -10
git status
```

Print the final commit list for review.
