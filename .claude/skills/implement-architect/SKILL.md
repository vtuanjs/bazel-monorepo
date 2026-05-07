---
name: implement-architect
description: Execute the polyglot monorepo bootstrap plan phase-by-phase using isolated sub-agents with checkpoint tracking. Use this skill when the user wants to implement, continue, or resume the monorepo bootstrap plan — trigger on phrases like "implement plan", "continue phase", "run next phase", "run phase N", "bootstrap monorepo", "next step", or any reference to implementing a specific phase from the architecture plan. Also trigger when the user mentions checkpoint.json in the context of running phases.
---

# Implement Architect

A skill for executing the polyglot monorepo bootstrap plan using sub-agents per phase, with checkpoint-driven progress tracking.

## Startup: always read state first

Before doing anything else:

1. Read `checkpoint.json` in the project root
2. Read `agent-bundle/IMPLEMENTATION_PLAN.md`
3. Summarize current progress to the user:
   - Which phases are completed / in_progress / pending / skipped
   - What you're about to do

## Determining scope

Based on the user's request:

- **"run next phase"** → find the first phase with `"status": "not_started"`
- **"run phase N"** → run that specific phase
- **"run all"** → run all pending phases in sequence, confirming between each
- **"retry step X"** → set that step back to `"pending"` in checkpoint.json and rerun
- **"resume"** → continue from the first incomplete step in the current in-progress phase

Confirm with the user which phase(s) you're about to run before starting, unless they said "run all".

## Sub-agent strategy: one agent per phase

Each phase runs in its own sub-agent. This is critical — phases produce many file writes and significant context. Mixing them causes errors. The parent (you) coordinates; sub-agents implement.

For independent sub-phases within Phase 8 (payments vs identity scaffolding), spawn them as parallel sub-agents in the same turn.

## Before spawning a sub-agent

Read and include in the sub-agent prompt:
1. The full phase task block from `agent-bundle/IMPLEMENTATION_PLAN.md`
2. All `agent-bundle/architecture.md` sections the phase references (look for "§" markers in the tasks)
3. Config values from `checkpoint.json`: `org`, `github_org`, `registry`, `toolchain_versions`

## Sub-agent prompt structure

```
You are implementing Phase N (<title>) of a polyglot monorepo bootstrap.
Working directory: /Volumes/Project/SELF_PROJECT/bazel

## Config
org: <org>
github_org: <github_org>
registry: <registry>
toolchain_versions: <paste from checkpoint.json>

## Constraints (never violate)
- Use bzlmod (MODULE.bazel), never WORKSPACE
- Use rules_oci, never rules_docker
- Use aspect_rules_js for TypeScript, never rules_nodejs
- All Go imports: github.com/<org>/...
- All TS packages: @<org>/...
- After adding any Go imports, run `bazel run //:gazelle`
- Deploy logic only in CI workflows and scripts, never in BUILD files or Terraform
- Never commit generated proto Go code; always commit generated TS proto code
- Each service owns its own database, schema, and migrations
- Container image tags in production: full git SHA; local images: :local

## Phase N: <title>

<exact task list from IMPLEMENTATION_PLAN.md, with relevant architecture.md sections inlined>

## Instructions
- Implement every numbered step in order
- When a step says "use the exact content from architecture.md §X.Y", use the inlined content above
- After all steps, report: files created, files modified, any issues
- Do NOT modify checkpoint.json — the calling agent handles that
```

## Updating checkpoint.json

Update incrementally as steps complete — don't batch to the end:

- Phase starts → `"status": "in_progress"`, `"started_at": "<date>"`
- Step completes → step's `"status": "completed"`
- Phase finishes → `"status": "completed"`, `"completed_at": "<date>"`
- Step fails → `"status": "failed"`, `"error": "<brief description>"`
- User skips → `"status": "skipped"`, `"reason": "<why>"`

Always read checkpoint.json before writing to get the current state.

## Handling failures

When a step fails:
1. Mark it `"status": "failed"` in checkpoint.json
2. Report clearly: what failed, what error, which file
3. Ask: retry, skip, or stop
4. Do not auto-proceed past a failure

Common issues:
- **Bazel TS build fails** → document it, proceed with pnpm as primary TS path (architecture allows this hybrid)
- **gazelle missing** → ensure MODULE.bazel has gazelle; verify Phase 1 completed
- **Cloud/AWS steps** → if no credentials, mark skipped with `"resume_when"` note
- **buf generate fails** → check buf version in mise.toml matches `toolchain_versions.buf`

## Phase order and dependencies

Respect this order; skip phases already marked `"completed"` or `"skipped"` in checkpoint:

1. Foundation
2. Go service (api-gateway)
3. TypeScript app (web)
4. Proto contracts
5. Database migrations
6. Infrastructure (pre-marked skipped — honor it)
7. CI/CD
8. Multi-team scaffolding
9. Documentation finalization

## Reporting after each phase

1. List files created and modified
2. Show the verification commands from IMPLEMENTATION_PLAN.md for that phase
3. State what comes next
4. Wait for user confirmation before starting the next phase (unless "run all")
