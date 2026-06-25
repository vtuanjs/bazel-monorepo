"use client";

import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { inventories, mockId, useEntityCrud } from "@/lib/mock";
import type { InventoryRow } from "@/lib/mock";

// Inventory is a read-only on-hand view (no create/edit) — the balance is
// derived from the ledger by wms-service later.
export default function InventoryPage() {
  const t = useTranslations("Nav");
  usePageMeta("inventory", [{ title: t("StockControl") }, { title: t("Inventory") }]);

  const crud = useEntityCrud<InventoryRow, Record<string, never>>({
    seed: inventories,
    fields: [],
    matches: (row, q) => [row.itemCode, row.itemName, row.batchNo, row.locationCode].some((v) => v.toLowerCase().includes(q)),
    toValues: () => ({}),
    fromValues: (_values, editing) => editing ?? { id: mockId("iv"), itemCode: "", itemName: "", batchNo: "", locationCode: "", quantity: 0, uom: "", expiryDate: "" },
  });

  const columns: ColumnsType<InventoryRow> = [
    { title: "Item Code", dataIndex: "itemCode", key: "itemCode" },
    { title: "Item Name", dataIndex: "itemName", key: "itemName" },
    { title: "Batch No", dataIndex: "batchNo", key: "batchNo" },
    { title: "Location", dataIndex: "locationCode", key: "locationCode" },
    { title: "Quantity", dataIndex: "quantity", key: "quantity", align: "right" },
    { title: "UoM", dataIndex: "uom", key: "uom" },
    { title: "Expiry Date", dataIndex: "expiryDate", key: "expiryDate" },
  ];

  return (
    <EntityListPage<InventoryRow>
      testId="inventory-page"
      title={t("Inventory")}
      entityName="Inventory"
      columns={columns}
      crud={crud}
      editable={false}
      searchPlaceholder="Search by item, batch, location"
    />
  );
}
