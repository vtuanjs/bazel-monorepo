import { expect, test } from "../fixtures";
import { testIds } from "../../src/testIds";

/**
 * Bedrock smoke tests — NO backend, NO stubs, locale-agnostic selectors.
 * If these pass, the harness (dev server + browser + reporting) is wired up.
 *
 * We use the explicit `/en` locale prefix (default locale is `vi`, which has no
 * prefix) and target structural attributes — `autocomplete`, `type=submit` —
 * rather than translated text, so the assertions don't depend on the catalog.
 */
test.describe("smoke", () => {
  test("login page renders the credential form", async ({ page }) => {
    await page.goto("/en/login");

    await expect(page.getByTestId(testIds.usernameField)).toBeVisible();
    await expect(page.getByTestId(testIds.passwordField)).toBeVisible();
    await expect(page.getByTestId(testIds.loginButton)).toBeVisible();
  });

  test("unauthenticated access to a private route redirects to login", async ({
    page,
  }) => {
    await page.goto("/en/dashboard");

    // The (private) layout guard checks isAuthenticated() on mount and replaces
    // the route with /login?callbackUrl=… when there's no valid token.
    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByTestId(testIds.usernameField)).toBeVisible();
  });
});
