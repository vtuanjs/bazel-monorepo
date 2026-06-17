import { expect, stubConnect, test } from "../fixtures";
import { mockListFeatureFlagsResponse, mockListOrgsResponse } from "../mocks";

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

  test("opens the edit modal with the org picker", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.FeatureFlagService/ListFeatureFlags",
      mockListFeatureFlagsResponse,
    );
    await stubConnect(
      authedPage,
      "iam.v1.FeatureFlagService/ListOrgs",
      mockListOrgsResponse,
    );

    await authedPage.goto("/en/feature-flags");

    await authedPage.getByTestId("feature-flag-edit-button").first().click();

    await expect(authedPage.getByTestId("feature-flag-edit-modal")).toBeVisible();
    await expect(authedPage.getByTestId("feature-flag-org-picker")).toBeVisible();
  });
});
