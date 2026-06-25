"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, picklists, statusTone, useEntityCrud } from "@/lib/mock";
import type { Picklist } from "@/lib/mock";

interface PicklistForm {
  code: string;
  status: Picklist["status"];
  itemCount?: number;
  assignee?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "assignee", label: "Assignee" },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "New", value: "NEW" },
    { label: "In Progress", value: "IN_PROGRESS" },
    { label: "Completed", value: "COMPLETED" },
    { label: "Cancelled", value: "CANCELLED" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
];

export default function PicklistPage() {
  const t = useTranslations("Nav");
  usePageMeta("picklist", [{ title: t("Outbound") }, { title: t("Picklist") }]);

  const crud = useEntityCrud<Picklist, PicklistForm>({
    seed: picklists,
    fields,
    matches: (row, q) => [row.code, row.assignee].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("pl"),
      code: values.code,
      status: values.status ?? "NEW",
      itemCount: Number(values.itemCount ?? 0),
      assignee: values.assignee ?? "",
    }),
  });

  const columns: ColumnsType<Picklist> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Assignee", dataIndex: "assignee", key: "assignee" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<Picklist>
      testId="picklist-page"
      title={t("Picklist")}
      entityName="Picklist"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, assignee"
    />
  );
}
