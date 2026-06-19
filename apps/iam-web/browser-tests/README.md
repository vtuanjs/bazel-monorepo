# iam-web browser tests

Playwright browser tests that let the agent (or you) drive the real app in a browser
and get a machine-readable pass/fail signal. This is the UI analog of the Go
`integration-test` skill, and the engine behind the frontend `verify` loop.

Runs **outside Bazel** (browser binaries aren't hermetic-friendly — same
precedent as `deployments/`). Invoke from the repo root with `just`.

## Run

```bash
just browser                 # run the whole suite (auto-starts the dev server)
just browser smoke           # run one spec by name filter
just browser-ui              # headed/interactive debug runner
just browser-report          # open the last HTML report
```

First-time setup (once per machine — installs the Chromium binary):

```bash
pnpm install                                   # picks up @playwright/test
pnpm --filter @vtuanjsorg/iam-web exec playwright install chromium
```

Playwright auto-starts `pnpm dev` on `:3008` (reusing a running `just dev iam-web`
if present) and stops it when done.

## Tiers

**Stubbed (default).** Specs intercept Connect-RPC calls with `stubConnect()`
(`fixtures.ts`), so no backend is needed and runs are deterministic. Good for UI,
routing, guards, and form behavior. All current specs are this tier.

**Real backend (future, `@integration`).** For true integration fidelity, run
against a seeded `iam-service`:

```bash
just deps && just migrate iam-service && just seed iam-service   # bring up + seed
just dev iam-service        # :8083   (separate terminal)
just dev iam-web            # :3008   (separate terminal)
just browser                    # NEXT_PUBLIC_API_URL must point at :8083
```

Tag such specs `test.describe("@integration", …)` and seed deterministic users so
the login fixture can use real credentials instead of a minted token.

## How specs are written

- **Auth:** `authedPage` (in `fixtures.ts`) injects a valid JWT into
  `localStorage` before any app script runs, so the private-route guard passes.
  Use it for any test that starts logged in.
- **Stubbing RPCs:** `stubConnect(page, "iam.v1.UserService/ListUsers", { … })`.
  The path is `iam.v1.<Service>/<Method>` (PascalCase method). Body is proto3-JSON;
  `{}` returns an all-defaults message.
- **Selectors:** prefer structural/role selectors (`autocomplete`, `type=submit`,
  `getByRole`) over translated text — the default locale is `vi`. Use the `/en`
  prefix when you want English. Add `data-testid` to app elements as coverage grows.

## Self-heal loop (what the agent does)

1. Change app code → `just browser <spec>`.
2. On failure, read `browser-tests/.report/results.json` for the failing test + assertion.
3. Pull the failure bundle from `browser-tests/.report/artifacts/`: `browser-errors.txt`
   (console + failed RPCs), the screenshot, and the trace (`retain-on-failure`).
4. Localize → fix → re-run focused → then the full suite → green.

## Artifacts (gitignored, under `browser-tests/.report/`)

| Path | What |
|---|---|
| `results.json` | machine-readable verdict the agent parses first |
| `html/` | human report (`just browser-report`) |
| `artifacts/` | traces, screenshots, `browser-errors.txt` (failures only) |
