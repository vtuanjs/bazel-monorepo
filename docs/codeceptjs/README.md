# CodeceptJS — End-to-End Testing Guide

This guide explains what CodeceptJS is, why we use it, and how everything is wired up in this project. Read it top-to-bottom the first time; use it as a reference after that.

---

## What is CodeceptJS?

CodeceptJS is an end-to-end (E2E) test framework. It drives a real browser, clicks through pages, fills forms, and asserts what the user would see — testing the full stack (frontend → backend → database) together.

Under the hood it wraps **Playwright** (or Puppeteer / WebDriver) but hides the low-level driver API behind a clean, readable actor interface:

```ts
// Playwright raw API
await page.locator('input[name="email"]').fill('admin@example.com');
await page.locator('button[type="submit"]').click();
await expect(page).toHaveURL('/dashboard');

// CodeceptJS equivalent
I.fillField('Email', 'admin@example.com');
I.click('Submit');
I.seeInCurrentUrl('/dashboard');
```

The CodeceptJS version reads like a manual test script, which makes it easy to write, review, and understand.

---

## Why CodeceptJS instead of raw Playwright?

| Concern | Raw Playwright | CodeceptJS |
|---|---|---|
| Readability | Driver API noise | Natural English steps |
| Auth reuse | Manual per-file | `auth` plugin — one login per run |
| Page objects | Convention only | First-class `include` DI |
| Gherkin / BDD | Third-party | Built-in |
| Session restore | Manual | `fetch` / `restore` lifecycle |

We use it because our tests are written in **Gherkin** (`.feature` files in plain English), which lets non-engineers read and contribute test cases.

---

## Core Concepts

### 1. The `I` actor

`I` is the single object you use to drive the browser. Every action is a method on it:

```ts
I.amOnPage('/login');           // navigate
I.fillField('Email', 'a@b.com'); // type into a field
I.click('Sign in');             // click something
I.see('Dashboard');             // assert visible text
I.seeInCurrentUrl('/dashboard'); // assert URL
I.waitForText('Loaded', 10);    // wait up to 10s
```

You never create `I` yourself — CodeceptJS injects it.

### 2. Helpers

Helpers are the actual Playwright/WebDriver drivers. They provide all the `I.*` methods. In this project we use the **Playwright** helper:

```ts
// codecept.conf.ts
helpers: {
  Playwright: {
    browser: 'chromium',
    url: 'http://localhost:3000',
  },
},
```

You rarely touch helpers directly. Everything goes through `I`.

### 3. `inject()` — accessing shared objects outside a test

Inside a **Scenario** you get `I` and page objects via the function signature. Outside a Scenario (e.g. in a page object file), you call `inject()`:

```ts
// page object file
const { I } = inject();

export default {
  open() {
    I.amOnPage('/users');
  },
};
```

`inject()` gives you everything registered in `include` in `codecept.conf.ts`: `I`, `loginPage`, `usersPage`, etc.

### 4. No `await` on action steps

CodeceptJS records your steps on an internal queue and runs them in order. You only need `await` when you need a **return value**:

```ts
// NO await needed — just queuing steps
I.amOnPage('/dashboard');
I.click('Users');
I.see('Register');

// await needed — you're reading a value
const text = await I.grabTextFrom('h1');
expect(text).toBe('Dashboard');
```

### 5. Auto-waiting

Actions automatically wait for elements before interacting. You rarely need explicit waits except when waiting for something not tied to a click — like a spinner disappearing or localStorage being set.

```ts
I.click('Save');                   // waits for the button to exist
I.waitForText('Saved', 10);        // explicit: wait for async feedback
```

### 6. Locators

Pick locators in this priority order (most resilient first):

```ts
// 1. Semantic (text / label / placeholder)
I.click('Sign in');
I.fillField('Email', 'a@b.com');

// 2. ARIA role + name
I.click({ role: 'button', name: 'Save' });

// 3. data-testid (our standard for tables, modals, buttons)
I.seeElement('[data-testid="users-page"]');

// 4. CSS / XPath (last resort)
I.click({ xpath: '//button[@type="submit"]' });
```

In this project, pages expose `data-testid` anchors on tables, modals, and action buttons (e.g. `data-testid="users-register-button"`).

---

## How This Project Is Structured

```
e2e/iam/
  codecept.conf.ts          # config — helpers, plugins, page object registry
  steps_file.ts             # custom I.* actions (e.g. I.login())
  features/                 # Gherkin .feature files — one per page/flow
    login.feature
    dashboard.feature
    users.feature
    organizations.feature
    roles.feature
    feature-flags.feature
  step_definitions/         # Gherkin step implementations
    auth_steps.ts           # Given I am logged in, When I sign in…
    navigation_steps.ts     # When I navigate to the users page…
  pages/                    # page objects — one per app page
    loginPage.ts
    dashboardPage.ts
    usersPage.ts
    organizationsPage.ts
    rolesPage.ts
    featureFlagsPage.ts
```

### Gherkin BDD

Tests are written as `.feature` files in plain English. Each scenario maps 1:1 to a set of step definitions that call `I.*` or page object methods.

```gherkin
# features/users.feature
Feature: Users
  Background:
    Given I am logged in       # runs before every Scenario in this file

  Scenario: Users page loads with table and register button
    When I navigate to the users page
    Then I should see the users page
    And I should see the register user button
```

```ts
// step_definitions/navigation_steps.ts
const { usersPage } = inject();

When('I navigate to the users page', () => {
  usersPage.open();
});

Then('I should see the users page', () => {
  usersPage.seePage();
});
```

### Page Objects

A page object groups all actions and assertions for a single page. It calls `I` via `inject()` at the top of the file.

```ts
// pages/usersPage.ts
const { I } = inject();

export default {
  url: '/users',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="users-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="users-page"]');
  },

  seeRegisterButton() {
    I.seeElement('[data-testid="users-register-button"]');
  },
};
```

Page objects are registered in `codecept.conf.ts` under `include`:

```ts
include: {
  I: './steps_file.ts',
  loginPage: './pages/loginPage.ts',
  usersPage: './pages/usersPage.ts',
  // ...
},
```

### Custom `I` actions (`steps_file.ts`)

You can add your own `I.*` methods in `steps_file.ts`:

```ts
// steps_file.ts
import { actor } from 'codeceptjs';

export default function () {
  return actor({
    async login() {
      const { loginPage } = inject();
      await loginPage.signIn(
        process.env.IAM_USERNAME ?? 'internal.admin@vtuan.js',
        process.env.IAM_PASSWORD ?? '123456',
      );
    },
  });
}
```

This adds `I.login()` to the actor so any step or page object can call it.

---

## Authentication — How It Works

Login is the most important thing to understand. Here is the exact flow:

### First scenario of the run

1. `Given I am logged in` → calls `login('admin')` from the `auth` plugin
2. `auth` plugin calls `I.login()` (our custom action in `steps_file.ts`)
3. `loginPage.signIn(username, password)` fills the form and submits
4. App sets **access token** in JS memory + **refresh cookie** (HttpOnly) in the browser + `iam_session_expires` in localStorage
5. `auth` plugin calls `fetch` to snapshot: cookies + localStorage

### Every subsequent scenario

1. `auth` plugin calls `restore` with the snapshot
2. `restore` navigates to `/en/login` (safe — no RPCs here)
3. Checks `iam_session_expires` in localStorage — if still valid, returns early (keeps the already-rotated cookie)
4. The scenario runs; on the **first RPC call**, the app's `authInterceptor` sees no in-memory token but a valid session → calls `generateToken` with the refresh cookie → gets a fresh access token
5. The refresh cookie is rotated — the next scenario will use the new cookie

**Why not save to disk?** The refresh token is single-use. If we saved the login snapshot to disk, scenario 2 would try to use a cookie that scenario 1 already consumed. In-memory reuse is the correct model.

**Why no `window.__IAM_ACCESS_TOKEN__`?** CodeceptJS never needs to read the access token directly. It's managed transparently by the app's interceptor on each RPC call.

### Credentials

From `apps/iam-service/sql/seed/001_init.sql` or `.env`:

| Variable | Default |
|---|---|
| `IAM_USERNAME` | `internal.admin@vtuan.js` |
| `IAM_PASSWORD` | `123456` |

---

## Running Tests

From `e2e/iam/`:

```bash
# Run all tests (headless, skips @login and @wip tags)
npm test

# Run all tests headed (visible browser)
npm run test:headed

# Run the login test only
npm run test:login

# Run everything including @login scenarios
npm run test:all

# Run in parallel (3 workers)
npm run test:parallel

# List all registered Gherkin step patterns
npm run gherkin:steps

# Open the HTML report after a run
npm run report:open

# Open Playwright trace viewer for a failed test
npm run trace:open
```

### Run a single feature

```bash
npx codeceptjs run --features --steps --grep 'Users'
```

### Run a tagged scenario

Tags go on the `Scenario:` line in the `.feature` file:

```gherkin
@smoke
Scenario: Dashboard shows summary statistics
```

```bash
npx codeceptjs run --features --grep '@smoke'
```

### Headless vs headed

`HEADLESS=true` forces headless. The config calls `setHeadlessWhen(process.env.HEADLESS)` so any truthy value works. Without it the browser window is visible (useful for debugging).

---

## Writing a New Test

### 1. Add a `.feature` file

Create `features/my-flow.feature`. Use `Background: Given I am logged in` unless the scenario is specifically about the login page.

```gherkin
Feature: My Flow
  Background:
    Given I am logged in

  Scenario: Something works
    When I navigate to the users page
    Then I should see the users page
```

### 2. Add a page object (if the page doesn't have one yet)

```ts
// pages/myPage.ts
const { I } = inject();

export default {
  url: '/my-page',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="my-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="my-page"]');
  },
};
```

Register it in `codecept.conf.ts`:

```ts
include: {
  // ...existing...
  myPage: './pages/myPage.ts',
},
```

### 3. Add step definitions

```ts
// step_definitions/my_steps.ts
const { myPage } = inject();

When('I navigate to my page', () => {
  myPage.open();
});

Then('I should see my page', () => {
  myPage.seePage();
});
```

Register the file in `codecept.conf.ts`:

```ts
gherkin: {
  features: './features/*.feature',
  steps: [
    './step_definitions/auth_steps.ts',
    './step_definitions/navigation_steps.ts',
    './step_definitions/my_steps.ts',  // add here
  ],
},
```

### 4. Make sure the app has `data-testid` anchors

The frontend (`apps/iam-web`) must add `data-testid` on the page root, tables, modals, and action buttons. For example:

```tsx
<div data-testid="my-page">...</div>
<Button data-testid="my-create-button">Create</Button>
```

### 5. Run the scenario to verify

```bash
npx codeceptjs run --features --steps --grep 'Something works'
```

---

## Debugging Tips

### See every step

```bash
npm run test:headed   # headed with step output
```

### Pause on failure

The `pause` plugin opens an interactive REPL when a step fails. To enable for one run:

```bash
npx codeceptjs run -p pause
```

### Narrow to one scenario

```bash
npx codeceptjs run --features --steps --grep 'exact scenario name'
```

### Open the Playwright trace

After a run, each failed test produces a trace file in `output/`. Open it with:

```bash
npm run trace:open
# or
npx playwright show-trace output/<trace-file>.zip
```

The trace shows screenshots, network requests, and console output for every step.

---

## Quick Reference

| Command | What it does |
|---|---|
| `npm test` | Run all tests headless |
| `npm run test:headed` | Run all tests with browser visible |
| `npm run test:login` | Run the login feature only |
| `npm run gherkin:steps` | List all registered step patterns |
| `npx codeceptjs run --grep 'X'` | Run scenarios matching name X |
| `npx codeceptjs run -p pause` | Pause on first failure |
| `npm run report:open` | Open HTML report |
| `npm run trace:open` | Open Playwright trace viewer |

| File | Purpose |
|---|---|
| `codecept.conf.ts` | Config — helpers, plugins, page object registry |
| `steps_file.ts` | Custom `I.*` methods (e.g. `I.login()`) |
| `features/*.feature` | Test scenarios in Gherkin |
| `step_definitions/*.ts` | Step implementations |
| `pages/*.ts` | Page objects — actions + assertions per page |
