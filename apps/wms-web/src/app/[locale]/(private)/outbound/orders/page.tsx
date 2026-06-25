"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, outboundOrders, statusTone, useEntityCrud } from "@/lib/mock";
import type { OutboundOrder } from "@/lib/mock";

interface OutboundOrderForm {
  code: string;
  type: OutboundOrder["type"];
  priority: OutboundOrder["priority"];
  status: OutboundOrder["status"];
  customer?: string;
  totalValue?: number;
  etd?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "type", label: "Type", type: "select", required: true, options: [
    { label: "B2B", value: "B2B" },
    { label: "B2C", value: "B2C" },
    { label: "B2B Batch", value: "B2B_BATCH" },
  ] },
  { name: "priority", label: "Priority", type: "select", required: true, options: [
    { label: "Urgent", value: "URGENT" },
    { label: "High", value: "HIGH" },
    { label: "Normal", value: "NORMAL" },
  ] },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Draft", value: "DRAFT" },
    { label: "New", value: "NEW" },
    { label: "Accepted", value: "ACCEPTED" },
    { label: "Picking", value: "PICKING" },
    { label: "Picked", value: "PICKED" },
    { label: "Packing", value: "PACKING" },
    { label: "Packed", value: "PACKED" },
    { label: "Completed", value: "COMPLETED" },
    { label: "Cancelled", value: "CANCELLED" },
  ] },
  { name: "customer", label: "Customer" },
  { name: "totalValue", label: "Total Value", type: "number" },
  { name: "etd", label: "ETD (YYYY-MM-DD)" },
];

const currency = new Intl.NumberFormat("vi-VN");

export default function OutboundOrdersPage() {
  const t = useTranslations("Nav");
  usePageMeta("outbound-orders", [{ title: t("Outbound") }, { title: t("OutboundOrders") }]);

  const crud = useEntityCrud<OutboundOrder, OutboundOrderForm>({
    seed: outboundOrders,
    fields,
    matches: (row, q) => [row.code, row.customer].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("ob"),
      code: values.code,
      type: values.type ?? "B2C",
      priority: values.priority ?? "NORMAL",
      status: values.status ?? "DRAFT",
      customer: values.customer ?? "",
      totalValue: Number(values.totalValue ?? 0),
      etd: values.etd ?? "",
    }),
  });

  const columns: ColumnsType<OutboundOrder> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Type", dataIndex: "type", key: "type", render: (v: string) => <Tag color="blue">{v}</Tag> },
    { title: "Priority", dataIndex: "priority", key: "priority", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
    { title: "Customer", dataIndex: "customer", key: "customer" },
    { title: "Total Value", dataIndex: "totalValue", key: "totalValue", align: "right", render: (v: number) => currency.format(v) },
    { title: "ETD", dataIndex: "etd", key: "etd" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<OutboundOrder>
      testId="outbound-orders-page"
      title={t("OutboundOrders")}
      entityName="Outbound Order"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, customer"
    />
  );
}
