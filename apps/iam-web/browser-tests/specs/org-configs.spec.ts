import { expect, stubConnect, test } from "../fixtures";
import { mockListConfigsResponse } from "../mocks";
import { testIds } from "../../src/testIds";

test.describe("org-configs", () => {
  test("renders the org-configs page in its empty state", async ({
    authedPage,
  }) => {
    await stubConnect(authedPage, "iam.v1.OrgConfigService/ListConfigs", mockListConfigsResponse);

    await authedPage.goto("/en/configs");

    await expect(authedPage.getByTestId(testIds.configsPage)).toBeVisible();
    await expect(authedPage.getByTestId(testIds.configsTable)).toBeVisible();
  });
});
