import { expect, test } from "../fixtures";

test.describe("org-configs", () => {
  // The list query is disabled until an org id is entered (see the page's
  // `enabled: hasOrg`), so the initial render needs no stub — it shows an empty
  // prompt and no table. Entering an org id + stubbing ListOrgConfigs is the
  // next step when this page gets deeper coverage.
  test("renders the org-configs page in its empty state", async ({
    authedPage,
  }) => {
    await authedPage.goto("/en/org-configs");

    await expect(authedPage.getByTestId("org-configs-page")).toBeVisible();
    await expect(authedPage.getByRole("table")).toHaveCount(0);
  });
});
