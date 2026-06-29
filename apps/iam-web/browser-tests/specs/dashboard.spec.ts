import { expect, stubConnect, test } from "../fixtures";
import { mockListOrganizationsResponse, mockListUsersResponse } from "../mocks";
import { testIds } from "../../src/testIds";

/**
 * Private-page test template: start already authenticated (`authedPage`), stub
 * the RPCs the page fires, then assert it renders past the guard.
 *
 * Copy this shape for users / organizations / roles / feature-flags / org-configs:
 * stub that page's list RPC, navigate, assert its content.
 */
test("renders the dashboard for an authenticated session", async ({
  authedPage,
}) => {
  await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);
  await stubConnect(authedPage, "iam.v1.OrganizationService/ListOrganizations", mockListOrganizationsResponse);

  await authedPage.goto("/en/dashboard");

  // Past the guard: on the dashboard URL with no login form in sight.
  await expect(authedPage).toHaveURL(/\/dashboard/);
  await expect(authedPage.getByTestId(testIds.usernameField)).toHaveCount(0);
  // The page shell rendered (its <h1> title); locale-agnostic via role.
  await expect(
    authedPage.getByRole("heading", { level: 1 }).first(),
  ).toBeVisible();
});
