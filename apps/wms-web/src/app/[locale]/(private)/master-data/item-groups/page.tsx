"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, productGroups, statusTone, useEntityCrud } from "@/lib/mock";
import type { ProductGroup } from "@/lib/mock";

interface GroupForm {
  code: string;
  name: string;
  status: ProductGroup["status"];
  customer?: string;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "name", label: "Name", required: true },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Active", value: "ACTIVE" },
    { label: "Inactive", value: "INACTIVE" },
  ] },
  { name: "customer", label: "Customer" },
];

export default function ItemGroupsPage() {
  const t = useTranslations("Nav");
  usePageMeta("item-groups", [{ title: t("MasterData") }, { title: t("ItemGroups") }]);

  const crud = useEntityCrud<ProductGroup, GroupForm>({
    seed: productGroups,
    fields,
    matches: (row, q) => [row.code, row.name, row.customer].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("pg"),
      code: values.code,
      name: values.name,
      status: values.status ?? "ACTIVE",
      customer: values.customer ?? "",
    }),
  });

  const columns: ColumnsType<ProductGroup> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Customer", dataIndex: "customer", key: "customer" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<ProductGroup>
      testId="item-groups-page"
      title={t("ItemGroups")}
      entityName="Item Group"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, name, customer"
    />
  );
}
