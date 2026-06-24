import { defineConfig, devices } from "@playwright/test";

// iam-web dev server (see package.json `dev` → `next dev -p 3000`).
const PORT = 3000;
const BASE_URL = `http://localhost:${PORT}`;

/**
 * Playwright browser-test config for apps/iam-web.
 *
 * Runs OUTSIDE Bazel (browser binaries aren't hermetic-friendly; same precedent
 * as deployments/). Invoke via `just e2e` from the repo root.
 *
 * The default tier is STUBBED: specs intercept Connect-RPC calls with
 * `stubConnect()` (see browser-tests/fixtures.ts), so no backend is required and runs are
 * deterministic. A real-backend tier (`@integration` tag) is documented in
 * browser-tests/README.md for when higher fidelity is needed.
 *
 * Artifacts the agent reads on failure all land under browser-tests/.report/ (gitignored):
 *   results.json  — machine-readable verdict (status + error per test)
 *   html/         — human report
 *   artifacts/    — traces (retain-on-failure) + screenshots (only-on-failure)
 */
export default defineConfig({
  testDir: "./browser-tests/specs",
  outputDir: "./browser-tests/.report/artifacts",

  // Next dev compiles routes on first hit; keep it serial so parallel workers
  // don't each trigger a cold compile and time out. Bump once routes are warm.
  fullyParallel: false,
  workers: 1,

  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },

  reporter: [
    ["list"],
    ["json", { outputFile: "browser-tests/.report/results.json" }],
    ["html", { outputFolder: "browser-tests/.report/html", open: "never" }],
  ],

  use: {
    baseURL: BASE_URL,
    navigationTimeout: 60_000,
    actionTimeout: 15_000,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    video: "off",
  },

  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],

  // Auto-start the dev server. Locally, reuses a `just dev iam-web` if already up.
  // NEXT_PUBLIC_API_URL is pointed same-origin so stubbed RPCs need no CORS dance
  // (stubConnect still sends CORS headers, so cross-origin reuse also works).
  webServer: {
    command: "pnpm dev",
    url: BASE_URL,
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
    env: { NEXT_PUBLIC_API_URL: BASE_URL },
  },
});
