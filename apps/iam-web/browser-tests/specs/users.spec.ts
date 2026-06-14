import { expect, stubConnect, test } from "../fixtures";
import { mockListUsersResponse } from "../mocks";

test.describe("users", () => {
  test("renders the users list page", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);

    await authedPage.goto("/en/users");

    await expect(authedPage.getByTestId("users-page")).toBeVisible();
    await expect(authedPage.getByRole("table")).toBeVisible();
  });

  test("opens the register-user modal", async ({ authedPage }) => {
    await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);

    await authedPage.goto("/en/users");
    await authedPage.getByTestId("users-register-button").click();

    await expect(authedPage.getByRole("dialog")).toBeVisible();
  });
});
