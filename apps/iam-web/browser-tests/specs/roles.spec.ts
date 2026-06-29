import { expect, stubConnect, test } from "../fixtures";
import { mockListRolesResponse } from "../mocks";
import { testIds } from "../../src/testIds";

test.describe("roles", () => {
  test("renders the roles list page", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.RoleService/ListRoles", mockListRolesResponse);

    await authedPage.goto("/en/roles");

    await expect(authedPage.getByTestId(testIds.rolesPage)).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });

  test("opens the create-role modal", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.RoleService/ListRoles", mockListRolesResponse);

    await authedPage.goto("/en/roles");
    await authedPage.getByTestId(testIds.rolesCreateButton).click();

    await expect(authedPage.getByRole("dialog")).toBeVisible();
  });
});
