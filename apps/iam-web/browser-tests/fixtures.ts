import { test as base, expect, type Page } from "@playwright/test";

/**
 * Shared browser-test fixtures for iam-web.
 *
 * - `stubConnect()`  — intercept a Connect-RPC method with a canned response.
 * - `mintToken()`    — forge a JWT for stubbed login responses.
 * - `authedPage`     — a page that is already logged in (session flag in
 *                      localStorage before any app script runs).
 * - console/page/network errors are captured and attached to the report when a
 *   test fails (auto fixture) — this is the signal the agent reads to debug.
 */

function corsHeaders(request: { headers(): Record<string, string> }): Record<string, string> {
  const origin = request.headers()["origin"] || "*";
  return {
    "Access-Control-Allow-Origin": origin,
    "Access-Control-Allow-Methods": "POST, GET, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type, Authorization, Connect-Protocol-Version",
    "Access-Control-Allow-Credentials": "true",
  };
}

/**
 * stubConnect fulfills a Connect-RPC unary call with `body` as proto3-JSON.
 *
 * `methodPath` is the wire path WITHOUT the leading slash, e.g.
 *   "iam.v1.AuthService/Login"  ·  "iam.v1.UserService/ListUsers"
 *
 * The `** /` prefix matches whatever origin NEXT_PUBLIC_API_URL points at, and
 * the OPTIONS branch + CORS headers keep it working cross-origin too.
 * Connect unary success = HTTP 200, application/json, the response message JSON.
 */
export async function stubConnect(
  page: Page,
  methodPath: string,
  body: unknown = {},
): Promise<void> {
  await page.route(`**/${methodPath}`, async (route) => {
    const headers = corsHeaders(route.request());
    if (route.request().method() === "OPTIONS") {
      await route.fulfill({ status: 204, headers });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      headers,
      body: JSON.stringify(body, (_k, v) => (typeof v === "bigint" ? String(v) : v)),
    });
  });
}

/** base64url-encode a JSON object (no padding), as JWT segments require. */
function base64url(value: object): string {
  return Buffer.from(JSON.stringify(value)).toString("base64url");
}

/**
 * mintToken forges an unsigned JWT with a future `exp`. The frontend never
 * verifies the signature — `isAuthenticated()` (src/lib/auth.ts) only decodes
 * the `exp` claim — so this is enough to satisfy the private-route guard.
 */
export function mintToken(ttlSeconds = 3600): string {
  const now = Math.floor(Date.now() / 1000);
  const header = base64url({ alg: "none", typ: "JWT" });
  const payload = base64url({ sub: "e2e", exp: now + ttlSeconds, iat: now });
  return `${header}.${payload}.e2e-signature`;
}

type Fixtures = {
  /** Collected browser-side errors; attached to the report only on failure. */
  browserErrors: string[];
  /** A page pre-authenticated with a valid token in localStorage. */
  authedPage: Page;
};

export const test = base.extend<Fixtures>({
  browserErrors: [
    async ({ page }, use, testInfo) => {
      const errors: string[] = [];
      page.on("console", (msg) => {
        if (msg.type() === "error") errors.push(`[console.error] ${msg.text()}`);
      });
      page.on("pageerror", (err) => errors.push(`[pageerror] ${err.message}`));
      page.on("requestfailed", (req) => {
        errors.push(
          `[requestfailed] ${req.method()} ${req.url()} — ${req.failure()?.errorText ?? "?"}`,
        );
      });

      await use(errors);

      if (testInfo.status !== testInfo.expectedStatus && errors.length > 0) {
        await testInfo.attach("browser-errors.txt", {
          body: errors.join("\n"),
          contentType: "text/plain",
        });
      }
    },
    { auto: true },
  ],

  authedPage: async ({ page }, use) => {
    // addInitScript runs before any page script on every navigation, so the
    // session flag is present when the guard's effect first checks isAuthenticated().
    const expiresMs = (Date.now() + 3600 * 1000).toString();
    await page.addInitScript((expires) => {
      window.localStorage.setItem("iam_session_expires", expires as string);
    }, expiresMs);

    // The in-memory access token is empty after a page load, so the
    // authInterceptor will call GenerateToken to mint one from the refresh
    // cookie. Stub that RPC so it succeeds without a real backend.
    const nowMs = Date.now();
    await stubConnect(page, "iam.v1.AuthService/GenerateToken", {
      accessToken: mintToken(),
      accessTokenExpiresAt: String(nowMs + 3600 * 1000),
      refreshTokenExpiresAt: String(nowMs + 7 * 86400 * 1000),
    });

    await use(page);
  },
});

export { expect };
