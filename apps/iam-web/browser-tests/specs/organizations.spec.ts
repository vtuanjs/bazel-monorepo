import { expect, stubConnect, test } from "../fixtures";
import { mockListAppsResponse, mockListOrganizationsResponse } from "../mocks";
import { testIds } from "../../src/testIds";

test.describe("organizations", () => {
  test("renders the organizations list page", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.OrganizationService/ListOrganizations",
      mockListOrganizationsResponse,
    );
    await stubConnect(authedPage, "iam.v1.OrganizationService/ListApps", mockListAppsResponse);

    await authedPage.goto("/en/organizations");

    await expect(authedPage.getByTestId(testIds.organizationsPage)).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });

  test("opens the create-organization modal", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "iam.v1.OrganizationService/ListOrganizations",
      mockListOrganizationsResponse,
    );
    await stubConnect(authedPage, "iam.v1.OrganizationService/ListApps", mockListAppsResponse);

    await authedPage.goto("/en/organizations");
    await authedPage.getByTestId(testIds.organizationsCreateButton).click();

    await expect(authedPage.getByRole("dialog")).toBeVisible();
  });
});
