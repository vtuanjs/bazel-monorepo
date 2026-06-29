import { expect, stubConnect, test } from "../fixtures";
import { mockListUsersResponse } from "../mocks";
import { testIds } from "../../src/testIds";

test.describe("users", () => {
  test("renders the users list page", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);

    await authedPage.goto("/en/users");

    await expect(authedPage.getByTestId(testIds.usersPage)).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });

  test("opens the register-user modal", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);

    await authedPage.goto("/en/users");
    await authedPage.getByTestId(testIds.usersRegisterButton).click();

    await expect(authedPage.getByRole("dialog")).toBeVisible();
  });
});
