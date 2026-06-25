"use client";

import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, transferRequests, useEntityCrud } from "@/lib/mock";
import type { TransferRequest } from "@/lib/mock";

interface TransferForm {
  code: string;
  fromLocation: string;
  toLocation: string;
  itemCount?: number;
  remark?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "fromLocation", label: "From Location", required: true },
  { name: "toLocation", label: "To Location", required: true },
  { name: "itemCount", label: "Item Count", type: "number" },
  { name: "remark", label: "Remark", type: "textarea" },
];

export default function StockTransfersPage() {
  const t = useTranslations("Nav");
  usePageMeta("stock-transfers", [{ title: t("StockControl") }, { title: t("StockTransfers") }]);

  const crud = useEntityCrud<TransferRequest, TransferForm>({
    seed: transferRequests,
    fields,
    matches: (row, q) => [row.code, row.fromLocation, row.toLocation, row.remark].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("tf"),
      code: values.code,
      fromLocation: values.fromLocation,
      toLocation: values.toLocation,
      itemCount: Number(values.itemCount ?? 0),
      remark: values.remark ?? "",
    }),
  });

  const columns: ColumnsType<TransferRequest> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "From", dataIndex: "fromLocation", key: "fromLocation" },
    { title: "To", dataIndex: "toLocation", key: "toLocation" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Remark", dataIndex: "remark", key: "remark" },
  ];

  return (
    <EntityListPage<TransferRequest>
      testId="stock-transfers-page"
      title={t("StockTransfers")}
      entityName="Transfer"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, location, remark"
    />
  );
}
