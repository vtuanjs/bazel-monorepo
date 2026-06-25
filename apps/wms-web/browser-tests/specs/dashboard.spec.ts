import { create, toJsonString } from "@bufbuild/protobuf";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";

import { mockGenerateTokenResponse, mockGetCurrentUserResponse } from "../mocks";
import { expect, mintToken, stubConnect, test } from "../fixtures";

// The persisted user-info is the protobuf-JSON of GetCurrentUserResponse — the
// same shape @/lib/context re-hydrates from localStorage on load. (Building it
// from the typed mock keeps it valid against the proto schema; a hand-written
// literal with string roles would fail to parse and render blank.)
const userInfoJson = toJsonString(
  GetCurrentUserResponseSchema,
  create(GetCurrentUserResponseSchema, mockGetCurrentUserResponse),
);

test.describe("dashboard", () => {
  test("renders user session info from stored context", async ({
    authedPage,
  }) => {
    // Real minted token so the route guard passes whether or not access-token
    // persistence is enabled (with persistence off, the guard refreshes on load
    // and needs a non-empty token).
    await stubConnect(
      authedPage,
      "iam.v1.AuthService/GenerateToken",
      mockGenerateTokenResponse(mintToken()),
    );

    await authedPage.addInitScript((info) => {
      window.localStorage.setItem("wms_user_info", info as string);
    }, userInfoJson);

    await authedPage.goto("/en/dashboard");

    const dashboard = authedPage.getByTestId("dashboard-page");
    await expect(dashboard).toBeVisible({ timeout: 30_000 });
    await expect(dashboard.getByText("E2E User", { exact: true })).toBeVisible();
    await expect(dashboard.getByText("E2E Organization")).toBeVisible();
    await expect(dashboard.getByText("Developer")).toBeVisible();
  });
});
