---
name: commit
description: "Commit staged/unstaged changes as multiple logical commits — one per step. Use this skill whenever the user types /commit, says 'commit my changes', 'commit the code', 'commit these changes', 'save my work to git', or asks to commit anything. Always invoke for commit requests even if the user doesn't say /commit explicitly."
model: haiku
context: fork
---

## Task

Commit all pending changes as separate commits per logical step. The goal is a clean, readable git history where each commit tells one coherent story — not a dump of everything into one blob.

### Step 1 — Inspect changes

Run both of these:
```
git status
git diff HEAD
```

`git status` reveals untracked files and new directories that `git diff HEAD` won't show. Never skip it.

### Step 2 — Group changes into logical commits

Look at what changed and group files by what they implement together. Each group becomes one commit.

Common groupings:

| Group | Typical file patterns |
|-------|----------------------|
| Proto + generated stubs | `proto/**/*.proto`, `**/*.pb.go`, `*_grpc.pb.go` |
| RBAC / auth | `cmd/server/*/auth.go` |
| Domain / model | `*/domain/*.go` |
| Use case / service | `*/usecase/*.go` (non-test) |
| Repository / persistence | `*/repositor*/*.go` (non-test) |
| Transport / handler | `*/transport/**/*.go`, `*/handlers/*.go` (non-test) |
| Generated mocks | `mock/**/*.go` |
| Migrations / DB queries | `migrations/**/*.sql`, `**/db/*.go` |
| Tests | `*_test.go` (with the implementation they test) |
| Config / docs / skills | `*.md`, `*.yaml`, `*.toml`, `.claude/**` |
| Build / infra | `BUILD.bazel`, `Justfile`, `docker-compose*.yml` |

Rules:
- One responsibility = one commit. Files from different layers belong in separate commits.
- Generated files (mocks, pb stubs, sqlc output) go with the commit that required regenerating them.
- Test files go in the same commit as the implementation they test.
- Config and docs can share a commit if they're small and related.

### Step 3 — Commit each group in dependency order

Commit from foundational to higher-level: proto → auth → domain → repo → usecase → transport → config/docs. Adapt to what's actually changed.

For each group:

1. `git add <explicit file paths>` — never use `git add -A` or `git add .`
2. `git commit -m "<message>"`

**Commit message format:**
```
[TICKET-ID] <type>: <what changed in ≤72 chars>
```

Extract the ticket ID from the current branch name — e.g., `feature/LT-98131-add-payments` → `[LT-98131]`, `fix/PROJ-42-bug` → `[PROJ-42]`. If the branch has no ticket number, omit the prefix entirely.

Types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`

**Examples:**
- `[LT-1234] feat: add payment webhook handler and domain model`
- `[LT-1234] test: add unit tests for payment use case`
- `chore: update Bazel build files and mise.toml`

### Step 4 — Verify

Run:
```
git log --oneline -10
git status
```

Print the commit list so the user can see what was committed.
