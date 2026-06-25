"use client";

import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, useEntityCrud, zones } from "@/lib/mock";
import type { Zone } from "@/lib/mock";

interface ZoneForm {
  code: string;
  name: string;
  prefix: string;
  type: Zone["type"];
  function: Zone["function"];
  capacityByTon?: number;
  remark?: string;
}

const FUNCTION_OPTIONS = [
  { label: "Inbound", value: "INBOUND" },
  { label: "Outbound", value: "OUTBOUND" },
  { label: "Storage", value: "STORAGE" },
  { label: "Damaged", value: "DAMAGED" },
  { label: "Packing", value: "PACKING" },
];

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "name", label: "Name", required: true },
  { name: "prefix", label: "Prefix", required: true },
  { name: "type", label: "Type", type: "select", required: true, options: [
    { label: "Floor", value: "FLOOR" },
    { label: "Rack", value: "RACK" },
  ] },
  { name: "function", label: "Function", type: "select", required: true, options: FUNCTION_OPTIONS },
  { name: "capacityByTon", label: "Capacity", type: "number", suffix: "ton" },
  { name: "remark", label: "Remark", type: "textarea" },
];

export default function ZonesPage() {
  const t = useTranslations("Nav");
  usePageMeta("zones", [{ title: t("MasterData") }, { title: t("Zones") }]);

  const crud = useEntityCrud<Zone, ZoneForm>({
    seed: zones,
    fields,
    matches: (row, q) => [row.code, row.name, row.prefix].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("z"),
      code: values.code,
      name: values.name,
      prefix: values.prefix,
      type: values.type ?? "FLOOR",
      function: values.function ?? "STORAGE",
      capacityByTon: Number(values.capacityByTon ?? 0),
      remark: values.remark ?? "",
    }),
  });

  const columns: ColumnsType<Zone> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Prefix", dataIndex: "prefix", key: "prefix" },
    { title: "Type", dataIndex: "type", key: "type", render: (v: string) => <Tag color={v === "RACK" ? "geekblue" : "default"}>{v}</Tag> },
    { title: "Function", dataIndex: "function", key: "function", render: (v: string) => <Tag>{v}</Tag> },
    { title: "Capacity (ton)", dataIndex: "capacityByTon", key: "capacityByTon" },
    { title: "Remark", dataIndex: "remark", key: "remark" },
  ];

  return (
    <EntityListPage<Zone>
      testId="zones-page"
      title={t("Zones")}
      entityName="Zone"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, name, prefix"
    />
  );
}
