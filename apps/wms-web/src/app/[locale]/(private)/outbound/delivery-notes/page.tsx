"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { deliveryNotes, mockId, statusTone, useEntityCrud } from "@/lib/mock";
import type { DeliveryNote } from "@/lib/mock";

interface DeliveryNoteForm {
  code: string;
  type: DeliveryNote["type"];
  status: DeliveryNote["status"];
  customer?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "type", label: "Type", type: "select", required: true, options: [
    { label: "B2B", value: "B2B" },
    { label: "B2C", value: "B2C" },
  ] },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Waiting for Deliver", value: "WAITING_FOR_DELIVER" },
    { label: "Delivered", value: "DELIVERED" },
  ] },
  { name: "customer", label: "Customer" },
];

export default function DeliveryNotesPage() {
  const t = useTranslations("Nav");
  usePageMeta("delivery-notes", [{ title: t("Outbound") }, { title: t("DeliveryNotes") }]);

  const crud = useEntityCrud<DeliveryNote, DeliveryNoteForm>({
    seed: deliveryNotes,
    fields,
    matches: (row, q) => [row.code, row.customer].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("dn"),
      code: values.code,
      type: values.type ?? "B2C",
      status: values.status ?? "WAITING_FOR_DELIVER",
      customer: values.customer ?? "",
    }),
  });

  const columns: ColumnsType<DeliveryNote> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Type", dataIndex: "type", key: "type", render: (v: string) => <Tag color="blue">{v}</Tag> },
    { title: "Customer", dataIndex: "customer", key: "customer" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<DeliveryNote>
      testId="delivery-notes-page"
      title={t("DeliveryNotes")}
      entityName="Delivery Note"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, customer"
    />
  );
}
