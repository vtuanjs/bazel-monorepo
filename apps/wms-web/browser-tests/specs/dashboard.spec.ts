import { expect, stubConnect, test } from "../fixtures";

test.describe("dashboard", () => {
  test("renders user session info from stored context", async ({
    authedPage,
  }) => {
    await stubConnect(
      authedPage,
      "iam.v1.AuthService/GenerateToken",
      { accessToken: "", accessTokenExpiresAt: "0", refreshToken: "", refreshTokenExpiresAt: "0" },
    );

    const userInfo = JSON.stringify({
      user: {
        id: "user-e2e",
        email: "e2e@example.com",
        name: "E2E User",
      },
      org: { id: "org-e2e", name: "E2E Organization", code: "E2E" },
      orgRoles: ["Developer"],
    });

    await authedPage.addInitScript((info) => {
      window.localStorage.setItem("wms_user_info", info as string);
    }, userInfo);

    await authedPage.goto("/en/dashboard");

    const dashboard = authedPage.getByTestId("dashboard-page");
    await expect(dashboard).toBeVisible({ timeout: 30_000 });
    await expect(dashboard.getByText("E2E User", { exact: true })).toBeVisible();
    await expect(dashboard.getByText("E2E Organization")).toBeVisible();
    await expect(dashboard.getByText("Developer")).toBeVisible();
  });
});
