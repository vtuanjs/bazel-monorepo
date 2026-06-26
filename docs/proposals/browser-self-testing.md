# Proposal: Browser-based self-testing & self-healing for the agent

| | |
|---|---|
| **Status** | Implemented — see `apps/iam-web/browser-tests/` and the `browser-test` skill |
| **Author** | (proposed by Claude Code) |
| **Date** | 2026-06-11 |
| **Scope** | `apps/iam-web` (Next.js frontend). Backend (`iam-service`) only as a test dependency. |
| **Related** | `.claude/skills/verify`, `.claude/skills/integration-test`, `.claude/rules/go-test-style.md` |

> **Implementation note:** This shipped under `apps/iam-web/browser-tests/` (not the
> `e2e/` directory sketched below), and the dev server runs on `:3000` (not `:3008`).
> The proposal text below is preserved as the original design record.

## 1. Summary

Give the coding agent **eyes and hands in a real browser** plus a **machine-readable pass/fail signal**, so it can close the loop on UI work itself: make a change → drive the app → observe what broke (assertion, console error, failed RPC, screenshot) → fix → re-run → repeat until green, then commit.

Today the agent can verify Go (`bazel test`, `integration-test` skill) and React logic (Vitest + Testing Library). It **cannot** observe the running UI — whether a page renders, a form submits, a redirect fires, or an RPC round-trips through the real backend. This proposal adds that missing tier. Browser self-testing is the **UI analog of the existing `integration-test` skill**, and the concrete engine behind the existing `verify` skill for the frontend.

## 2. Problem

`apps/iam-web` is a non-trivial app — auth flow (login → code → token exchange → JWT in `localStorage`), private-route guards, and CRUD pages (`users`, `organizations`, `roles`, `feature-flags`, `org-configs`) talking to `iam-service` over Connect-RPC. The current test stack stops at the component boundary:

- **Vitest + Testing Library** (`src/**/*.test.tsx`) — renders components against an **in-memory mock transport** (`createMockTransport()`). Great for logic; never exercises a real browser, real routing, real network, or the real backend.
- **No e2e / browser tests** exist at all.

So when the agent edits a page, it is flying blind: it can typecheck and unit-test, but it cannot confirm the page actually works. Bugs that only appear at runtime (hydration errors, broken redirects, AntD form wiring, RPC shape mismatches, auth-guard regressions) slip through to a human.

## 3. Goals / Non-goals

**Goals**
- The agent can **drive the live app in a browser** during a normal session (navigate, click, type, read the DOM/console/network).
- A **durable e2e suite** the agent runs to get a structured pass/fail signal it can parse and act on.
- A **repeatable self-heal loop** packaged as a `.claude/skill`, mirroring `integration-test`/`verify`.
- Runs locally and in CI; fits the `just`-based workflow.

**Non-goals (for v1)**
- Visual-regression / pixel-diffing (Phase 3, optional).
- Cross-browser matrix (Chromium only to start).
- Putting browser tests **under Bazel** (see §7 — they run alongside Bazel, like `deployments/`).
- Testing `identity` / `payments` apps (stubs today).

## 4. What "self-test and fix" means — the loop

```
        ┌─────────────────────────────────────────────────────────┐
        │  agent edits apps/iam-web  (page, hook, component, RPC)   │
        └───────────────────────────┬─────────────────────────────┘
                                     ▼
                    just browser  (or  just browser users  — focused)
                                     ▼
        ┌─────────────────────────────────────────────────────────┐
        │  Playwright emits an AGENT-READABLE failure bundle:       │
        │   • JSON report  (which test, which assertion)            │
        │   • console errors + failed network/RPC calls             │
        │   • screenshot + trace.zip on failure                     │
        └───────────────────────────┬─────────────────────────────┘
                                     ▼
              agent reads the bundle → localizes → fixes code
                                     ▼
                 re-run focused test ── red ──┐ (loop)
                          │ green             │
                          ▼                   └──────────────┘
                 run full suite → green → commit
```

Two capabilities power this, and we want **both**:

1. **Interactive driving (eyes + hands)** — the agent opens a browser ad-hoc to explore/repro a bug ("what does `/users` look like after I click *Create*?"). Best served by the **Playwright MCP server**, which returns an **accessibility-tree snapshot** (structured text, not just pixels) — token-cheap and gives stable selectors.
2. **Durable signal (regression net)** — committed Playwright specs the agent runs to get a parseable verdict and to prevent regressions over time. Served by the **Playwright Test runner**.

## 5. Tooling decision

**Use [Playwright](https://playwright.dev) (test runner) + [`@playwright/mcp`](https://github.com/microsoft/playwright-mcp) (MCP server).** Recommendation, not a survey:

- **vs Cypress** — Playwright has a better trace viewer, true headless, first-class JSON reporter, auto-waiting/web-first assertions (kills most flake), and an **official Microsoft MCP server**. The MCP server is the decisive factor: it's purpose-built for agents and exposes the accessibility tree, which is exactly the structured signal the agent needs.
- **Why the MCP server *and* the test runner** — the MCP server is for **exploration** (open-ended, during a session); the test runner is for a **durable, CI-able verdict**. The MCP server alone leaves nothing to regress against; the runner alone gives no interactive debugging. They compose: the agent explores with MCP, then codifies what it learned as a spec.

**Agent-readability is the primary design constraint** (more in §8): prefer structured JSON + accessibility snapshots over screenshots, and surface console/network errors explicitly — UI bugs in this app will often be a failed Connect-RPC or a console throw, not a visual diff.

## 6. Architecture — three layers

```
apps/iam-web/
  e2e/
    fixtures/
      auth.ts            # programmatic login → storageState (JWT in localStorage)
    specs/
      smoke.spec.ts      # login → redirect → dashboard renders
      users.spec.ts      # list, search, create-user modal, validation
      organizations.spec.ts
      roles.spec.ts
      ...
    playwright.config.ts # baseURL :3008, JSON+HTML reporters, trace on-first-retry
    .report/             # gitignored — JSON report, traces, screenshots (the agent reads this)
```

- **Layer 1 — MCP (interactive):** add `@playwright/mcp` to the project's MCP config so the agent can drive a browser on demand. Pin the version; Chromium only.
- **Layer 2 — Test runner (durable):** specs in `apps/iam-web/e2e/specs/`, config points `baseURL` at `http://localhost:3008` (the `just dev iam-web` port).
- **Layer 3 — Loop (`browser-test` skill):** encodes "start deps → start app → run suite → read `.report/` → fix → re-run → commit" so it's one repeatable invocation (§10).

## 7. Test environment & data

The honest hard part. Three decisions:

**a) Backend: real vs mocked — offer both tiers.**
- **Real backend (default, high fidelity):** `just deps` (Postgres/Redis/NATS) → `just migrate iam-service` → `just seed iam-service` → run `iam-service` (`:4000`) → run `iam-web` (`:3008`). Catches real RPC/integration bugs. This is the analog of how `integration-test` already runs Go against a real DB.
- **Network-stubbed (fast UI-only):** Playwright `page.route()` to stub Connect-RPC responses, reusing the same fixtures as the existing `createMockTransport()` tests. No backend needed; deterministic; for pure-UI iteration.
- **Recommendation:** smoke + critical journeys run against the **real seeded backend**; broad per-page UI tests can stub. Tag specs (`@integration` vs `@ui`) so the agent picks the tier.

**b) Auth: log in once, reuse.** A `storageState` fixture performs the login + token-exchange flow **once**, captures the JWT from `localStorage`, and injects it into every other spec — so tests don't replay the slow login UI each time. Keep **one** real end-to-end login spec to guard that flow itself. Use **seeded test users**, never real secrets (the encrypted `.env.enc` stays out of e2e).

**c) Stable selectors.** AntD CSS classes (`.ant-table`, `button[type=primary]`) are brittle across AntD upgrades. Do a small **`data-testid` pass** on key interactive elements and prefer Playwright's `getByRole`/`getByTestId`. This is the single biggest flake-reducer and makes the agent's job deterministic.

**Bazel stance:** keep e2e **outside Bazel** for v1 — Playwright downloads large, platform-specific browser binaries that are painful to make hermetic, and there's clean precedent: `deployments/` is already `.bazelignore`d. Run via `just browser` / `pnpm` and a dedicated CI job. Revisit `rules_playwright` later if hermeticity becomes worth it. **Do not** add e2e to the `Stop` hook (`just check`) — too slow; the agent/skill invokes it deliberately.

## 8. Agent-readable feedback contract

This is what makes the loop *work* rather than just *exist*. The suite must emit signal the agent can parse without a human:

- **JSON reporter** (`reporter: [['json', { outputFile: 'e2e/.report/results.json' }], ['html', ...]]`) — the agent reads `results.json` for `{test, status, error.message, error.location}`. The HTML report is for humans.
- **Console + network capture** — each spec attaches captured `console.error` and failed/4xx-5xx network responses to the report. UI failures in this app frequently *are* a thrown console error or a failed RPC; the agent must see them, not infer them.
- **Screenshot + `trace.zip` on failure only** — for "assertion passed but UI is wrong" cases the agent can `Read` the PNG. Failure-only keeps token cost down.
- **`getByRole`/testid selectors** so a failure message names a stable element, not a generated AntD hash.

Convention: everything lands under `apps/iam-web/e2e/.report/` (gitignored). The `browser-test` skill tells the agent to read `results.json` first, then pull the trace/screenshot only for failing tests.

## 9. Repo integration

**`Justfile` recipes (new):**
```make
# Run browser e2e (assumes: just deps && just dev iam-web running, or use browser-full)
browser MODULE="":
    cd apps/iam-web && pnpm playwright test {{MODULE}}

# One-shot: bring up backend+web, seed, run full suite, tear down
browser-full:
    just deps && just migrate iam-service && just seed iam-service
    # start iam-service + iam-web, wait for :4000 and :3008, then:
    cd apps/iam-web && pnpm playwright test
```

**CI:** a separate GitHub Actions job (not the Bazel job) that runs `just browser-full` against a service container, uploads `.report/` as an artifact. Gated on `apps/iam-web/**` changes.

**`.gitignore`:** add `apps/iam-web/e2e/.report/` and `apps/iam-web/test-results/`.

## 10. The `browser-test` skill

Package the loop as `.claude/skills/browser-test/SKILL.md`, consistent with the existing `integration-test`/`verify` skills. Triggers: *"browser test", "e2e", "check the UI works", "self-test the page"*. It instructs the agent to:

1. Ensure deps + app are up (or run `just browser-full`).
2. Run the **focused** spec for the page under change (`just browser users`).
3. Read `e2e/.report/results.json`; on failure, pull console/network + trace for the failing test.
4. Localize → fix → re-run focused → when green, run the full suite.
5. Report what failed and what was changed; stop before committing unless asked.

For broad self-heal across many pages, a **Workflow** can fan out one agent per spec (find failing → fix → verify) — but that's opt-in, not the default.

## 11. Phased rollout

| Phase | Deliverable | Est. |
|---|---|---|
| **0 — Spike** | Add Playwright + `@playwright/mcp`; one smoke spec (login → dashboard). Prove the loop by injecting a deliberate UI break and watching the agent fix it. | ~0.5 day |
| **1 — Harness** | `e2e/` layout, `storageState` auth fixture, JSON reporter + `.report/` contract, `just browser`/`browser-full`, CI job, the `browser-test` skill. | ~2 days |
| **2 — Coverage** | Specs for `users`, `organizations`, `roles`, `feature-flags`, `org-configs`; `data-testid` pass; seed data. | ~2 days |
| **3 — Optional** | Visual regression; Workflow-based fan-out self-heal; wire into PR review. | later |

## 12. Risks & mitigations

| Risk | Mitigation |
|---|---|
| **Flaky tests** erode trust | Playwright auto-waiting + web-first assertions; `retries: 2` in CI; `trace: on-first-retry`; testid selectors; no arbitrary `sleep`. |
| **Backend dependency** makes tests heavy/slow | Two tiers (§7a): stub for UI-only, real seeded backend for critical journeys only. |
| **Browser binaries** hard under Bazel | Keep e2e out of Bazel for v1 (deployments precedent); pin Playwright + browser version. |
| **Agent token cost** reading screenshots | Prefer JSON + a11y snapshots; screenshots/trace only on failure. |
| **Secrets** in auth | Seeded test users only; `.env.enc` stays out of e2e. |
| **MCP server trust** | `@playwright/mcp` is official Microsoft; pin the version; Chromium only. |
| **Maintenance drift** (selectors rot) | testid convention + colocate specs with pages; treat e2e like the code it tests. |

## 13. Open questions (need your call)

1. **Default backend tier** — real seeded backend (high fidelity, heavier) or stubbed (fast, less coverage) as the *default* for v1? (Recommendation: stubbed default + a small real-backend smoke set.)
2. **CI** — add the e2e job now, or local-only until the suite stabilizes?
3. **Where the skill lives** — confirm `.claude/skills/browser-test/` is the right home.
4. **Scope of v1 coverage** — just the smoke path, or all CRUD pages in Phase 2?

## 14. Success metrics

- **Time-to-green** on an injected UI regression (target: agent fixes a planted break unaided).
- **% of `apps/iam-web` changes self-verified** by the agent before reaching a human.
- **e2e flake rate** < 2% over a rolling window.
- **Critical journeys under e2e**: login, user CRUD, org CRUD, role assignment (target by end of Phase 2).
