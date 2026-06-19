# IAM e2e tests (CodeceptJS 4 + Playwright)

BDD end-to-end tests for `iam-web` (`http://localhost:3000`), written with
[CodeceptJS BDD](https://codecept.io/bdd) (Gherkin) on the Playwright helper.

## Layout

```
codecept.conf.ts          Config: Playwright + Gherkin + auth plugin, loads .env
steps_file.ts             Custom I.* steps (I.login() — used by the auth plugin)
tsconfig.json             TypeScript config (editor / tsc type-checking)
steps.d.ts                Generated I.*/page-object types (npm run def)
globals.d.ts              Hand-maintained ambient types (auth plugin's injected login)
features/
  login.feature           Sign-in scenarios
  dashboard.feature       Dashboard overview scenarios
step_definitions/
  auth_steps.ts           Glue: Gherkin steps → page-object calls
pages/
  loginPage.ts            Login form actions + locators
  dashboardPage.ts        Dashboard assertions
.env.example              Credentials template — copy to .env
```

## Setup

```bash
cd e2e/iam
npm install
npx playwright install chromium   # first time only
cp .env.example .env              # defaults already match seeded dev credentials
```

## Prerequisites

The IAM stack must be running locally:

```bash
# from the repo root
just deps          # Postgres, Redis, NATS
just dev iam-web   # Next.js dev server on :3000
# iam-service must also be running on :8083
```

## Running

```bash
npm test              # all features, headless, excludes @wip and @login
npm run test:headed   # same, but watch the browser
npm run test:login    # just the sign-in scenario
npm run test:all      # everything including @wip

# direct CLI
HEADLESS=true npx codeceptjs run --features --steps
npx codeceptjs run --features --grep "Sign in" --steps
```

## Authentication & session reuse

IAM uses a short-lived in-memory access token + an HttpOnly refresh cookie
(`iam_refresh_token`). The auth plugin logs in once and reuses the session:

- `fetch` captures cookies + `localStorage.iam_session_expires` / `iam_user_info`.
- `restore` replays those; the first API call silently refreshes the access token
  via the HttpOnly cookie (no JS interaction needed).
- `check` validates the session by reading `iam_session_expires` and visiting
  `/en/dashboard`; if stale, it logs in fresh.

Delete `output/admin_session.json` to force a clean login.

## Adding tests

1. Write a `.feature` file in `features/`.
2. Add the step glue in `step_definitions/` (or reuse existing steps).
3. Add page-object methods in `pages/` for new locators/actions.
4. Run `npm run def` to regenerate `steps.d.ts`.
5. Run `npm run typecheck` to verify types.
