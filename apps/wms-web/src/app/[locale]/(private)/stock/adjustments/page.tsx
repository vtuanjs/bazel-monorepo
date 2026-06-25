"use client";

import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { adjustRequests, mockId, useEntityCrud } from "@/lib/mock";
import type { AdjustRequest } from "@/lib/mock";

interface AdjustForm {
  code: string;
  reason: AdjustRequest["reason"];
  itemCount?: number;
  remark?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "reason", label: "Reason", type: "select", required: true, options: [
    { label: "Goods Not Found", value: "GOODS_NOT_FOUND" },
    { label: "Serious Damage", value: "SERIOUS_DAMAGE" },
    { label: "Data Entry Error", value: "DATA_ENTRY_ERROR" },
    { label: "Liquidation", value: "LIQUIDATION" },
    { label: "Other", value: "OTHER" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
  { name: "remark", label: "Remark", type: "textarea" },
];

export default function StockAdjustmentsPage() {
  const t = useTranslations("Nav");
  usePageMeta("stock-adjustments", [{ title: t("StockControl") }, { title: t("StockAdjustments") }]);

  const crud = useEntityCrud<AdjustRequest, AdjustForm>({
    seed: adjustRequests,
    fields,
    matches: (row, q) => [row.code, row.remark].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("aj"),
      code: values.code,
      reason: values.reason ?? "OTHER",
      itemCount: Number(values.itemCount ?? 0),
      remark: values.remark ?? "",
    }),
  });

  const columns: ColumnsType<AdjustRequest> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Reason", dataIndex: "reason", key: "reason", render: (v: string) => <Tag>{v.replace(/_/g, " ")}</Tag> },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Remark", dataIndex: "remark", key: "remark" },
  ];

  return (
    <EntityListPage<AdjustRequest>
      testId="stock-adjustments-page"
      title={t("StockAdjustments")}
      entityName="Adjustment"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, remark"
    />
  );
}
