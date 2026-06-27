import { create, toJsonString } from "@bufbuild/protobuf";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";

import {
  mockGenerateTokenResponse,
  mockGetCurrentUserResponse,
  mockListWarehouseZonesResponse,
  mockCreateWarehouseZoneResponse,
  mockDeleteWarehouseZoneResponse,
  mockListProductGroupsResponse,
  mockCreateProductGroupResponse,
  mockDeleteProductGroupResponse,
} from "../mocks";
import { expect, mintToken, stubConnect, test } from "../fixtures";

// ── Shared session setup ────────────────────────────────────────────────────

const userInfoJson = toJsonString(
  GetCurrentUserResponseSchema,
  create(GetCurrentUserResponseSchema, mockGetCurrentUserResponse),
);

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

// ── Warehouse Zones ─────────────────────────────────────────────────────────

test.describe("warehouse zones page", () => {
  test("renders zone list from wms-service", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.WarehouseZoneService/ListWarehouseZones",
      mockListWarehouseZonesResponse,
    );

    await authedPage.goto("/en/master-data/zones");
    await expect(authedPage.getByTestId("zones-page")).toBeVisible({ timeout: 30_000 });
    await expect(authedPage.getByTestId("zones-page-table")).toBeVisible();
    await expect(authedPage.getByText("Main Storage")).toBeVisible();
    await expect(authedPage.getByText("Cold Storage")).toBeVisible();
    await expect(authedPage.getByText("Z-001")).toBeVisible();
  });

  test("create zone — modal submits and closes on success", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.WarehouseZoneService/ListWarehouseZones",
      mockListWarehouseZonesResponse,
    );
    await stubConnect(
      authedPage,
      "wms.v1.WarehouseZoneService/CreateWarehouseZone",
      mockCreateWarehouseZoneResponse,
    );

    await authedPage.goto("/en/master-data/zones");
    await expect(authedPage.getByTestId("zones-page")).toBeVisible({ timeout: 30_000 });

    await authedPage.getByTestId("zones-page-create").click();
    const dialog = authedPage.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Create Zone")).toBeVisible();

    await dialog.locator("#name").fill("New Zone");
    await dialog.locator("#totalRows").fill("2");
    await dialog.locator("#totalColumns").fill("4");
    await dialog.locator("#totalLevels").fill("1");
    await dialog.getByRole("button", { name: "Save" }).click();

    // Dialog closes only when the mutation succeeds.
    await expect(dialog).toBeHidden();
  });

  test("delete zone — success toast after confirm", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.WarehouseZoneService/ListWarehouseZones",
      mockListWarehouseZonesResponse,
    );
    await stubConnect(
      authedPage,
      "wms.v1.WarehouseZoneService/DeleteWarehouseZone",
      mockDeleteWarehouseZoneResponse,
    );

    await authedPage.goto("/en/master-data/zones");
    await expect(authedPage.getByTestId("zones-page")).toBeVisible({ timeout: 30_000 });

    // Click the delete button in the first row's action column.
    const deleteBtn = authedPage
      .getByTestId("zones-page-table")
      .getByRole("button", { name: "Delete" })
      .first();
    await deleteBtn.click();

    // Confirm the AntD Popconfirm.
    await authedPage.getByRole("button", { name: "Delete" }).last().click();

    // AntD message toast appears on success.
    await expect(authedPage.getByText("Zone deleted")).toBeVisible({ timeout: 5_000 });
  });
});

// ── Item Groups (ProductGroups) ─────────────────────────────────────────────

test.describe("item groups page", () => {
  test("renders item group list from wms-service", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.ProductGroupService/ListProductGroups",
      mockListProductGroupsResponse,
    );

    await authedPage.goto("/en/master-data/item-groups");
    await expect(authedPage.getByTestId("item-groups-page")).toBeVisible({ timeout: 30_000 });
    await expect(authedPage.getByTestId("item-groups-page-table")).toBeVisible();
    await expect(authedPage.getByText("Beverages")).toBeVisible();
    await expect(authedPage.getByText("Frozen")).toBeVisible();
    await expect(authedPage.getByText("GRP-01")).toBeVisible();
  });

  test("create item group — modal submits and closes on success", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.ProductGroupService/ListProductGroups",
      mockListProductGroupsResponse,
    );
    await stubConnect(
      authedPage,
      "wms.v1.ProductGroupService/CreateProductGroup",
      mockCreateProductGroupResponse,
    );

    await authedPage.goto("/en/master-data/item-groups");
    await expect(authedPage.getByTestId("item-groups-page")).toBeVisible({ timeout: 30_000 });

    await authedPage.getByTestId("item-groups-page-create").click();
    const dialog = authedPage.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Create Item Group")).toBeVisible();

    await dialog.locator("#name").fill("Snacks");
    await dialog.getByRole("button", { name: "Save" }).click();

    await expect(dialog).toBeHidden();
  });

  test("delete item group — success toast after confirm", async ({ authedPage }) => {
    await stubConnect(
      authedPage,
      "wms.v1.ProductGroupService/ListProductGroups",
      mockListProductGroupsResponse,
    );
    await stubConnect(
      authedPage,
      "wms.v1.ProductGroupService/DeleteProductGroup",
      mockDeleteProductGroupResponse,
    );

    await authedPage.goto("/en/master-data/item-groups");
    await expect(authedPage.getByTestId("item-groups-page")).toBeVisible({ timeout: 30_000 });

    const deleteBtn = authedPage
      .getByTestId("item-groups-page-table")
      .getByRole("button", { name: "Delete" })
      .first();
    await deleteBtn.click();
    await authedPage.getByRole("button", { name: "Delete" }).last().click();

    await expect(authedPage.getByText("Item group deleted")).toBeVisible({ timeout: 5_000 });
  });
});
