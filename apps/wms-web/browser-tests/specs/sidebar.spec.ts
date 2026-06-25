import { create, toJsonString } from "@bufbuild/protobuf";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";

import { mockGenerateTokenResponse, mockGetCurrentUserResponse } from "../mocks";
import { expect, mintToken, stubConnect, test } from "../fixtures";

// The persisted user-info is the protobuf-JSON of GetCurrentUserResponse, the
// same shape @/lib/context re-hydrates from localStorage on load.
const userInfoJson = toJsonString(
  GetCurrentUserResponseSchema,
  create(GetCurrentUserResponseSchema, mockGetCurrentUserResponse),
);

test.describe("wms shell", () => {
  test("sidebar navigation + items list render", async ({ authedPage }) => {
    // With access-token persistence off, the guard refreshes on load — return a
    // real minted token so refreshAccessToken yields a non-empty token.
    await stubConnect(
      authedPage,
      "iam.v1.AuthService/GenerateToken",
      mockGenerateTokenResponse(mintToken()),
    );
    await authedPage.addInitScript((info) => {
      window.localStorage.setItem("wms_user_info", info as string);
    }, userInfoJson);

    // Dashboard first (the app shell + sidebar).
    await authedPage.goto("/en/dashboard");
    await expect(authedPage.getByTestId("app-sidebar")).toBeVisible({ timeout: 30_000 });
    await expect(authedPage.getByTestId("dashboard-page")).toBeVisible();
    await authedPage.screenshot({
      path: "browser-tests/.report/dashboard.png",
      fullPage: true,
    });

    // Navigate to the Items master-data list and screenshot it.
    await authedPage.goto("/en/master-data/items");
    await expect(authedPage.getByTestId("items-page")).toBeVisible({ timeout: 30_000 });
    await expect(authedPage.getByTestId("items-page-table")).toBeVisible();
    await expect(authedPage.getByText("Coca-Cola 330ml Can")).toBeVisible();
    await authedPage.screenshot({
      path: "browser-tests/.report/items.png",
      fullPage: true,
    });

    // Open the create modal to confirm the form renders. AntD Modal renders in
    // a portal and doesn't forward data-testid to the dialog, so assert by role.
    await authedPage.getByTestId("items-page-create").click();
    const dialog = authedPage.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Create Item")).toBeVisible();
  });
});
