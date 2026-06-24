import { test as base, expect, type Page } from "@playwright/test";

function corsHeaders(origin: string): Record<string, string> {
  return {
    "Access-Control-Allow-Origin": origin || "http://localhost:3001",
    "Access-Control-Allow-Methods": "POST, GET, OPTIONS",
    "Access-Control-Allow-Headers": "Authorization, Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms",
    "Access-Control-Allow-Credentials": "true",
  };
}

export async function stubConnect(
  page: Page,
  methodPath: string,
  body: unknown = {},
): Promise<void> {
  await page.route(`**/${methodPath}`, async (route) => {
    const origin = route.request().headers()["origin"] ?? "";
    const headers = corsHeaders(origin);
    if (route.request().method() === "OPTIONS") {
      await route.fulfill({ status: 204, headers });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      headers,
      body: JSON.stringify(body, (_key, value) =>
        typeof value === "bigint" ? value.toString() : value,
      ),
    });
  });
}

function base64url(value: object): string {
  return btoa(JSON.stringify(value));
}

export function mintToken(ttlSeconds = 3600): string {
  const now = Math.floor(Date.now() / 1000);
  const header = base64url({ alg: "none", typ: "JWT" });
  const payload = base64url({ sub: "e2e", exp: now + ttlSeconds, iat: now });
  return `${header}.${payload}.e2e-signature`;
}

type Fixtures = {
  browserErrors: string[];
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
    const expiresMs = (Date.now() + 3600 * 1000).toString();
    const token = mintToken();
    await page.addInitScript(
      ({ expires, token }) => {
        window.localStorage.setItem("wms_session_expires", expires);
        window.localStorage.setItem("wms_access_token", token);
        window.localStorage.setItem("wms_access_token_expires", expires);
      },
      { expires: expiresMs, token },
    );
    await use(page);
  },
});

export { expect };
