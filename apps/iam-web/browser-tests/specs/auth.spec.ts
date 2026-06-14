import { expect, mintToken, stubConnect, test } from "../fixtures";
import {
  mockLoginByCodeResponse,
  mockLoginResponse,
  mockListOrganizationsResponse,
  mockListUsersResponse,
} from "../mocks";

/**
 * The real login journey with the backend stubbed:
 *   /login  --(AuthService/Login)-->  /token?code=…
 *           --(AuthService/LoginByCode)-->  setToken  -->  /dashboard
 *
 * Exercises the actual UI path (form → mutation → redirect → token exchange →
 * guarded route) without needing iam-service running. This is the template for
 * any flow that begins at the login screen.
 */
test("logs in through the form and lands on the dashboard", async ({ page }) => {
  await stubConnect(page, "iam.v1.AuthService/Login", mockLoginResponse);
  // mockLoginByCodeResponse accepts the minted JWT so the guard sees a valid token.
  await stubConnect(page, "iam.v1.AuthService/LoginByCode", mockLoginByCodeResponse(mintToken()));
  await stubConnect(page, "iam.v1.UserService/ListUsers", mockListUsersResponse);
  await stubConnect(page, "iam.v1.OrganizationService/ListOrganizations", mockListOrganizationsResponse);

  await page.goto("/en/login");
  await page.locator('input[autocomplete="username"]').fill("admin");
  await page.locator('input[autocomplete="current-password"]').fill("secret");
  await page.locator('button[type="submit"]').click();

  // login → token-exchange → dashboard can span a couple of route compiles in
  // dev, so give the final hop room.
  await expect(page).toHaveURL(/\/dashboard/, { timeout: 30_000 });
  // We're past the guard, in the private app (no login form on screen).
  await expect(page.locator('input[autocomplete="username"]')).toHaveCount(0);
});
