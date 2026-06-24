import { expect, mintToken, stubConnect, test } from "../fixtures";
import {
  mockDirectLoginResponse,
  mockListOrganizationsResponse,
  mockListUsersResponse,
} from "../mocks";

/**
 * The direct-login journey with the backend stubbed:
 *   /login  --(AuthService/DirectLogin)-->  setToken  -->  /dashboard
 *
 * Without a callbackUrl the login page uses the direct flow (no code exchange).
 * Exercises the actual UI path (form → mutation → token set → guarded route)
 * without needing iam-service running.
 */
test("logs in through the form and lands on the dashboard", async ({ page }) => {
  await stubConnect(page, "iam.v1.AuthService/DirectLogin", mockDirectLoginResponse(mintToken()));
  await stubConnect(page, "iam.v1.UserService/ListUsers", mockListUsersResponse);
  await stubConnect(page, "iam.v1.OrganizationService/ListOrganizations", mockListOrganizationsResponse);

  await page.goto("/en/login");
  await page.locator('input[autocomplete="username"]').fill("admin");
  await page.locator('input[autocomplete="current-password"]').fill("secret");
  await page.locator('button[type="submit"]').click();

  await expect(page).toHaveURL(/\/dashboard/, { timeout: 30_000 });
  await expect(page.locator('input[autocomplete="username"]')).toHaveCount(0);
});
