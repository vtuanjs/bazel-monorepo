import { defineConfig, devices } from "@playwright/test";

const PORT = 3001;
const BASE_URL = `http://localhost:${PORT}`;

export default defineConfig({
  testDir: "./browser-tests/specs",
  outputDir: "./browser-tests/.report/artifacts",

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

  webServer: {
    command: "pnpm dev",
    url: BASE_URL,
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
    env: {
      NEXT_PUBLIC_IAM_API_URL: BASE_URL,
      NEXT_PUBLIC_IAM_WEB_URL: BASE_URL,
      // Tests stub WMS RPCs via page.route — pointing at the test server's origin
      // means stubConnect() intercepts the requests before they leave the browser.
      NEXT_PUBLIC_WMS_API_URL: BASE_URL,
    },
  },
});
