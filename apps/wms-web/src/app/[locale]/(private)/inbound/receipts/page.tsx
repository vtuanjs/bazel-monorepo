"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, receiptNotes, statusTone, useEntityCrud } from "@/lib/mock";
import type { ReceiptNote } from "@/lib/mock";

interface ReceiptForm {
  code: string;
  inboundCode: string;
  lotNo?: string;
  status: ReceiptNote["status"];
  itemCount?: number;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "inboundCode", label: "Inbound Order", required: true },
  { name: "lotNo", label: "Lot No" },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "New", value: "NEW" },
    { label: "In Progress", value: "IN_PROGRESS" },
    { label: "Completed", value: "COMPLETED" },
    { label: "Cancelled", value: "CANCELLED" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
];

export default function ReceiptNotesPage() {
  const t = useTranslations("Nav");
  usePageMeta("receipt-notes", [{ title: t("Inbound") }, { title: t("ReceiptNotes") }]);

  const crud = useEntityCrud<ReceiptNote, ReceiptForm>({
    seed: receiptNotes,
    fields,
    matches: (row, q) => [row.code, row.inboundCode, row.lotNo].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("rn"),
      code: values.code,
      inboundCode: values.inboundCode,
      lotNo: values.lotNo ?? "",
      status: values.status ?? "NEW",
      itemCount: Number(values.itemCount ?? 0),
    }),
  });

  const columns: ColumnsType<ReceiptNote> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Inbound Order", dataIndex: "inboundCode", key: "inboundCode" },
    { title: "Lot No", dataIndex: "lotNo", key: "lotNo" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<ReceiptNote>
      testId="receipt-notes-page"
      title={t("ReceiptNotes")}
      entityName="Receipt Note"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, inbound order, lot"
    />
  );
}
