import { expect, stubConnect, test } from "../fixtures";
import { mockListFeatureFlagsResponse } from "../mocks";

test.describe("feature-flags", () => {
  test("renders the feature-flags list page", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.FeatureFlagService/ListFeatureFlags",
      mockListFeatureFlagsResponse,
    );

    await authedPage.goto("/en/feature-flags");

    await expect(authedPage.getByTestId("feature-flags-page")).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });
});
