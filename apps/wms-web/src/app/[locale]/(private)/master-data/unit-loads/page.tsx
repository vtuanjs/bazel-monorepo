"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, statusTone, unitLoads, useEntityCrud } from "@/lib/mock";
import type { UnitLoad } from "@/lib/mock";

interface UnitLoadForm {
  code: string;
  name: string;
  status: UnitLoad["status"];
  itemCount?: number;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "name", label: "Name", required: true },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Loaded", value: "LOADED" },
    { label: "Empty", value: "EMPTY" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
];

export default function UnitLoadsPage() {
  const t = useTranslations("Nav");
  usePageMeta("unit-loads", [{ title: t("MasterData") }, { title: t("UnitLoads") }]);

  const crud = useEntityCrud<UnitLoad, UnitLoadForm>({
    seed: unitLoads,
    fields,
    matches: (row, q) => [row.code, row.name].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("ul"),
      code: values.code,
      name: values.name,
      status: values.status ?? "EMPTY",
      itemCount: Number(values.itemCount ?? 0),
    }),
  });

  const columns: ColumnsType<UnitLoad> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<UnitLoad>
      testId="unit-loads-page"
      title={t("UnitLoads")}
      entityName="Unit Load"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, name"
    />
  );
}
