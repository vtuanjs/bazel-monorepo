"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, packings, statusTone, useEntityCrud } from "@/lib/mock";
import type { Packing } from "@/lib/mock";

interface PackingForm {
  code: string;
  status: Packing["status"];
  itemCount?: number;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "New", value: "NEW" },
    { label: "In Progress", value: "IN_PROGRESS" },
    { label: "Completed", value: "COMPLETED" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
];

export default function PackingPage() {
  const t = useTranslations("Nav");
  usePageMeta("packing", [{ title: t("Outbound") }, { title: t("Packing") }]);

  const crud = useEntityCrud<Packing, PackingForm>({
    seed: packings,
    fields,
    matches: (row, q) => row.code.toLowerCase().includes(q),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("pk"),
      code: values.code,
      status: values.status ?? "NEW",
      itemCount: Number(values.itemCount ?? 0),
    }),
  });

  const columns: ColumnsType<Packing> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<Packing>
      testId="packing-page"
      title={t("Packing")}
      entityName="Packing"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code"
    />
  );
}
