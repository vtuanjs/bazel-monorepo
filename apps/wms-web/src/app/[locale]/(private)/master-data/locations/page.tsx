"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { locations, mockId, statusTone, useEntityCrud } from "@/lib/mock";
import type { WarehouseLocation } from "@/lib/mock";

interface LocationForm {
  code: string;
  zoneCode: string;
  function: WarehouseLocation["function"];
  status: WarehouseLocation["status"];
  capacityByTon?: number;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "zoneCode", label: "Zone", required: true },
  { name: "function", label: "Function", type: "select", required: true, options: [
    { label: "Inbound", value: "INBOUND" },
    { label: "Outbound", value: "OUTBOUND" },
    { label: "Storage", value: "STORAGE" },
    { label: "Damaged", value: "DAMAGED" },
    { label: "Packing", value: "PACKING" },
  ] },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Available", value: "AVAILABLE" },
    { label: "Occupied", value: "OCCUPIED" },
    { label: "Unavailable", value: "UNAVAILABLE" },
  ] },
  { name: "capacityByTon", label: "Capacity", type: "number", suffix: "ton" },
];

export default function LocationsPage() {
  const t = useTranslations("Nav");
  usePageMeta("locations", [{ title: t("MasterData") }, { title: t("Locations") }]);

  const crud = useEntityCrud<WarehouseLocation, LocationForm>({
    seed: locations,
    fields,
    matches: (row, q) => [row.code, row.zoneCode].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("l"),
      code: values.code,
      zoneCode: values.zoneCode,
      function: values.function ?? "STORAGE",
      status: values.status ?? "AVAILABLE",
      capacityByTon: Number(values.capacityByTon ?? 0),
      itemCount: editing?.itemCount ?? 0,
    }),
  });

  const columns: ColumnsType<WarehouseLocation> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Zone", dataIndex: "zoneCode", key: "zoneCode" },
    { title: "Function", dataIndex: "function", key: "function", render: (v: string) => <Tag>{v}</Tag> },
    { title: "Capacity (ton)", dataIndex: "capacityByTon", key: "capacityByTon" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<WarehouseLocation>
      testId="locations-page"
      title={t("Locations")}
      entityName="Location"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, zone"
    />
  );
}
