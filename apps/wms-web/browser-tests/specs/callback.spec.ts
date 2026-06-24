import { expect, mintToken, stubConnect, test } from "../fixtures";
import {
  mockLoginByCodeResponse,
  mockLoginByCodeMultiOrgResponse,
  mockLoginByCodeNoOrgResponse,
  mockExchangeTokenResponse,
  mockGetCurrentUserResponse,
} from "../mocks";

test.describe("callback", () => {
  test("single org — auto-exchanges and lands on dashboard", async ({
    page,
  }) => {
    const token = mintToken();
    await stubConnect(
      page,
      "iam.v1.AuthService/LoginByCode",
      mockLoginByCodeResponse(token),
    );
    await stubConnect(
      page,
      "iam.v1.AuthService/ExchangeToken",
      mockExchangeTokenResponse(token),
    );
    await stubConnect(
      page,
      "iam.v1.UserService/GetCurrentUser",
      mockGetCurrentUserResponse,
    );

    await page.goto("/en/callback?code=test-code");
    await expect(page).toHaveURL(/\/dashboard/, { timeout: 30_000 });

    const dashboard = page.getByTestId("dashboard-page");
    await expect(dashboard).toBeVisible();
    await expect(dashboard.getByText("E2E User", { exact: true })).toBeVisible();
    await expect(dashboard.getByText("E2E Organization")).toBeVisible();
  });

  test("multiple orgs — shows org picker, pick one, lands on dashboard", async ({
    page,
  }) => {
    const token = mintToken();
    await stubConnect(
      page,
      "iam.v1.AuthService/LoginByCode",
      mockLoginByCodeMultiOrgResponse(token),
    );
    await stubConnect(
      page,
      "iam.v1.AuthService/ExchangeToken",
      mockExchangeTokenResponse(token),
    );
    await stubConnect(
      page,
      "iam.v1.UserService/GetCurrentUser",
      mockGetCurrentUserResponse,
    );

    await page.goto("/en/callback?code=test-code");
    await expect(page.getByRole("dialog")).toBeVisible({ timeout: 15_000 });
    await expect(page.getByText("Alpha Corporation")).toBeVisible();
    await expect(page.getByText("Beta Technologies")).toBeVisible();

    await page.getByTestId("select-org-option-ALPHA").click();
    await expect(page).toHaveURL(/\/dashboard/, { timeout: 30_000 });
    await expect(page.getByTestId("dashboard-page")).toBeVisible();
  });

  test("no orgs — redirects to access-denied", async ({ page }) => {
    const token = mintToken();
    await stubConnect(
      page,
      "iam.v1.AuthService/LoginByCode",
      mockLoginByCodeNoOrgResponse(token),
    );

    await page.goto("/en/callback?code=test-code");
    await expect(page).toHaveURL(/\/access-denied/, { timeout: 30_000 });
    await expect(page.getByTestId("access-denied-page")).toBeVisible();
  });

  test("no code param — redirects to iam-web login", async ({ page }) => {
    await page.goto("/en/callback");
    await expect(page).toHaveURL(/\/login/, { timeout: 30_000 });
  });
});
