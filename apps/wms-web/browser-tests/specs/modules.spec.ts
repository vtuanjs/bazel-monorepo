import { create, toJsonString } from "@bufbuild/protobuf";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";

import { mockGenerateTokenResponse, mockGetCurrentUserResponse } from "../mocks";
import { expect, mintToken, stubConnect, test } from "../fixtures";

const userInfoJson = toJsonString(
  GetCurrentUserResponseSchema,
  create(GetCurrentUserResponseSchema, mockGetCurrentUserResponse),
);

// Every private-route test needs a live session: a real minted token from the
// GenerateToken stub (so the on-load refresh passes) + persisted user info.
test.beforeEach(async ({ authedPage }) => {
  await stubConnect(
    authedPage,
    "iam.v1.AuthService/GenerateToken",
    mockGenerateTokenResponse(mintToken()),
  );
  await authedPage.addInitScript((info) => {
    window.localStorage.setItem("wms_user_info", info as string);
  }, userInfoJson);
});

// Each list page renders its seed mock data. One representative value per page
// proves the route, layout shell, and table all wire up.
const listPages = [
  { path: "/en/inbound/orders", testId: "inbound-orders-page", sample: "IB-2406-001" },
  { path: "/en/inbound/receipts", testId: "receipt-notes-page", sample: "RN-2406-001" },
  { path: "/en/inbound/put-away", testId: "put-away-page", sample: "PA-2406-001" },
  { path: "/en/outbound/orders", testId: "outbound-orders-page", sample: "OB-2406-001" },
  { path: "/en/outbound/picklist", testId: "picklist-page", sample: "PL-2406-001" },
  { path: "/en/outbound/packing", testId: "packing-page", sample: "PK-2406-001" },
  { path: "/en/outbound/delivery-notes", testId: "delivery-notes-page", sample: "DN-2406-001" },
  { path: "/en/stock/inventory", testId: "inventory-page", sample: "ITM-1001" },
  { path: "/en/stock/adjustments", testId: "stock-adjustments-page", sample: "ADJ-2406-001" },
  { path: "/en/stock/transfers", testId: "stock-transfers-page", sample: "TRF-2406-001" },
];

test.describe("module list pages", () => {
  for (const { path, testId, sample } of listPages) {
    test(`${testId} renders seed data`, async ({ authedPage }) => {
      await authedPage.goto(path);
      await expect(authedPage.getByTestId(testId)).toBeVisible({ timeout: 30_000 });
      await expect(authedPage.getByTestId(`${testId}-table`)).toBeVisible();
      await expect(authedPage.getByText(sample).first()).toBeVisible();
    });
  }

  test("inventory is read-only (no create button)", async ({ authedPage }) => {
    await authedPage.goto("/en/stock/inventory");
    await expect(authedPage.getByTestId("inventory-page")).toBeVisible({ timeout: 30_000 });
    await expect(authedPage.getByTestId("inventory-page-create")).toHaveCount(0);
  });
});

test.describe("create flow (in-memory CRUD)", () => {
  test("creating an item adds a row to the table", async ({ authedPage }) => {
    await authedPage.goto("/en/master-data/items");
    await expect(authedPage.getByTestId("items-page")).toBeVisible({ timeout: 30_000 });

    // New code is absent before creating.
    await expect(authedPage.getByText("ITM-9001")).toHaveCount(0);

    await authedPage.getByTestId("items-page-create").click();
    const dialog = authedPage.getByRole("dialog");
    await expect(dialog).toBeVisible();

    // AntD Form (no `name` prop) sets each field's id to the field name.
    await dialog.locator("#code").fill("ITM-9001");
    await dialog.locator("#name").fill("Test Widget");
    await dialog.locator("#sku").fill("TW-9001");
    // Select "Single" (first option) via keyboard — clicking the portalled
    // option is flaky (AntD animates it and may render it off-viewport).
    await dialog.locator("#type").click();
    await authedPage.keyboard.press("ArrowDown");
    await authedPage.keyboard.press("Enter");

    await dialog.getByRole("button", { name: "Save" }).click();
    await expect(dialog).toBeHidden();

    // The new record is prepended, so it shows on page 1.
    const row = authedPage.getByTestId("items-page-table").getByText("ITM-9001");
    await expect(row).toBeVisible();
    await expect(authedPage.getByText("Test Widget")).toBeVisible();
  });
});
