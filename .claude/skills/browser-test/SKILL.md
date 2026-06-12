---
name: browser-test
description: Drive apps/<domain>-web in a real browser to self-test and fix UI behavior — runs the Playwright e2e suite, reads the failure bundle, and loops until green. Triggers on "browser test", "e2e", "self-test the page", "check the UI works", "verify the frontend".
argument-hint: "<page or feature to test, e.g. users | login | dashboard>"
---

Self-test (and fix) **$ARGUMENTS** in `apps/<domain>-web` by driving it in a real
browser. The default tier is **stubbed** (Connect-RPC intercepted, no backend) so
the loop runs deterministically. This is the UI analog of `integration-test`.

Harness lives in `apps/<domain>-web/e2e/` — read `apps/<domain>-web/e2e/README.md` for the
stub pattern, the `authedPage` fixture, and the real-backend tier.

## The loop

### 1. Make sure the harness can run

```bash
ls apps/<domain>-web/node_modules/@playwright/test >/dev/null 2>&1 || pnpm install
pnpm --filter @vtuanjsorg/<domain>-web exec playwright install chromium   # once per machine
```

Playwright auto-starts `pnpm dev` on `:3008` (or reuses a running `just dev <domain>-web`).

### 2. Run the focused spec for what changed

```bash
just e2e $ARGUMENTS        # e.g. just e2e users   (filter by spec name)
```

Run the whole suite with bare `just e2e`.

### 3. On failure, read the bundle — don't guess

- `apps/<domain>-web/e2e/.report/results.json` — **read this first**: which test, which
  assertion (`error.message`), where (`error.location`).
- `apps/<domain>-web/e2e/.report/artifacts/` — for the failing test:
  - `browser-errors.txt` — console errors + failed RPCs (often the real cause).
  - the screenshot (`Read` the PNG to see the rendered state).
  - the trace (`pnpm --filter @vtuanjsorg/<domain>-web exec playwright show-trace <trace.zip>`).

### 4. Localize → fix → re-run

Map the assertion/console error to the page/hook/component under
`apps/<domain>-web/src/app/[locale]/...` and fix it. Re-run the focused spec until
green, then run the **full** suite (`just e2e`) to catch regressions.

### 5. Report

State what failed, the root cause, and the fix. Stop before committing unless
asked.

## Writing a new spec

Copy `apps/<domain>-web/e2e/specs/dashboard.spec.ts` (authenticated private page) or
`auth.spec.ts` (flow that starts at login). Rules:

- Auth via the `authedPage` fixture; stub RPCs with
  `stubConnect(page, "<domain>.v1.<Service>/<Method>", { … })`.
- Locale-agnostic selectors (`getByRole`, `autocomplete`, `type=submit`); use the
  `/en` prefix for English. Default locale is `vi`.
- Add `data-testid` to app elements when a stable hook is needed — prefer it over
  AntD CSS classes.

## Interactive exploration

For open-ended "what does this page do?" debugging, use the **Playwright MCP**
server (configured in `.mcp.json`) to drive the browser live and read the
accessibility tree, then codify what you learn as a spec above.

## Don't

- Don't put e2e under Bazel or in `just check` (too slow; browsers aren't
  hermetic). It runs via `just e2e` only.
- Don't assert on translated text. Don't use `sleep` — rely on Playwright's
  web-first auto-waiting assertions.
