import { expect, mintToken, stubConnect, test } from "../fixtures";
import {
  mockDirectLoginResponse,
  mockListOrganizationsResponse,
  mockListUsersResponse,
} from "../mocks";
import { testIds } from "../../src/testIds";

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
  await page.getByTestId(testIds.usernameField).fill("admin");
  await page.getByTestId(testIds.passwordField).fill("secret");
  await page.getByTestId(testIds.loginButton).click();

  await expect(page).toHaveURL(/\/dashboard/, { timeout: 30_000 });
  await expect(page.getByTestId(testIds.usernameField)).toHaveCount(0);
});
