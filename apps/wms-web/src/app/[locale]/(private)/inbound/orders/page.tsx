"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { inboundOrders, mockId, statusTone, useEntityCrud } from "@/lib/mock";
import type { InboundOrder } from "@/lib/mock";

interface InboundOrderForm {
  code: string;
  warehouseCode: string;
  transporter?: string;
  status: InboundOrder["status"];
  source: InboundOrder["source"];
  totalValue?: number;
  eta?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "warehouseCode", label: "Warehouse", required: true },
  { name: "transporter", label: "Transporter" },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Draft", value: "DRAFT" },
    { label: "New", value: "NEW" },
    { label: "Receiving", value: "RECEIVING" },
    { label: "Received", value: "RECEIVED" },
    { label: "Completed", value: "COMPLETED" },
    { label: "Cancelled", value: "CANCELLED" },
  ] },
  { name: "source", label: "Source", type: "select", options: [
    { label: "WMS", value: "WMS" },
    { label: "OMS", value: "OMS" },
  ] },
  { name: "totalValue", label: "Total Value", type: "number" },
  { name: "eta", label: "ETA (YYYY-MM-DD)" },
];

const currency = new Intl.NumberFormat("vi-VN");

export default function InboundOrdersPage() {
  const t = useTranslations("Nav");
  usePageMeta("inbound-orders", [{ title: t("Inbound") }, { title: t("InboundOrders") }]);

  const crud = useEntityCrud<InboundOrder, InboundOrderForm>({
    seed: inboundOrders,
    fields,
    matches: (row, q) => [row.code, row.warehouseCode, row.transporter].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("ib"),
      code: values.code,
      warehouseCode: values.warehouseCode,
      transporter: values.transporter ?? "",
      status: values.status ?? "DRAFT",
      source: values.source ?? "WMS",
      totalValue: Number(values.totalValue ?? 0),
      eta: values.eta ?? "",
    }),
  });

  const columns: ColumnsType<InboundOrder> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Warehouse", dataIndex: "warehouseCode", key: "warehouseCode" },
    { title: "Transporter", dataIndex: "transporter", key: "transporter" },
    { title: "Source", dataIndex: "source", key: "source", render: (v: string) => <Tag>{v}</Tag> },
    { title: "Total Value", dataIndex: "totalValue", key: "totalValue", align: "right", render: (v: number) => currency.format(v) },
    { title: "ETA", dataIndex: "eta", key: "eta" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<InboundOrder>
      testId="inbound-orders-page"
      title={t("InboundOrders")}
      entityName="Inbound Order"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, warehouse, transporter"
    />
  );
}
