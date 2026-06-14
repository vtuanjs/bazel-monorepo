import { expect, stubConnect, test } from "../fixtures";
import { mockListOrganizationsResponse } from "../mocks";

test.describe("organizations", () => {
  test("renders the organizations list page", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.OrganizationService/ListOrganizations",
      mockListOrganizationsResponse,
    );

    await authedPage.goto("/en/organizations");

    await expect(authedPage.getByTestId("organizations-page")).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });

  test("opens the create-organization modal", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.OrganizationService/ListOrganizations",
      mockListOrganizationsResponse,
    );

    await authedPage.goto("/en/organizations");
    await authedPage.getByTestId("organizations-create-button").click();

    await expect(authedPage.getByRole("dialog")).toBeVisible();
  });
});
