import { expect, test } from "../fixtures";

test("unauthenticated visitor is redirected to iam-web login", async ({
  page,
}) => {
  await page.goto("/en/callback");
  await expect(page).toHaveURL(/\/login/, { timeout: 30_000 });
});
