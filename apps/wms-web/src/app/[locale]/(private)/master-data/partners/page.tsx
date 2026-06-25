"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, partners, statusTone, useEntityCrud } from "@/lib/mock";
import type { Partner } from "@/lib/mock";

interface PartnerForm {
  code: string;
  name: string;
  companyName?: string;
  phone?: string;
  email?: string;
  status: Partner["status"];
  source: Partner["source"];
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "name", label: "Name", required: true },
  { name: "companyName", label: "Company Name" },
  { name: "phone", label: "Phone" },
  { name: "email", label: "Email" },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "Activated", value: "ACTIVATED" },
    { label: "Deactivated", value: "DEACTIVATE" },
  ] },
  { name: "source", label: "Source", type: "select", options: [
    { label: "Wareflex", value: "WAREFLEX" },
    { label: "Non-Wareflex", value: "NON_WAREFLEX" },
  ] },
];

export default function PartnersPage() {
  const t = useTranslations("Nav");
  usePageMeta("partners", [{ title: t("MasterData") }, { title: t("Partners") }]);

  const crud = useEntityCrud<Partner, PartnerForm>({
    seed: partners,
    fields,
    matches: (row, q) => [row.code, row.name, row.companyName, row.email].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("pt"),
      code: values.code,
      name: values.name,
      companyName: values.companyName ?? "",
      phone: values.phone ?? "",
      email: values.email ?? "",
      status: values.status ?? "ACTIVATED",
      source: values.source ?? "NON_WAREFLEX",
    }),
  });

  const columns: ColumnsType<Partner> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Company", dataIndex: "companyName", key: "companyName" },
    { title: "Phone", dataIndex: "phone", key: "phone" },
    { title: "Email", dataIndex: "email", key: "email" },
    { title: "Source", dataIndex: "source", key: "source", render: (v: string) => <Tag>{v}</Tag> },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<Partner>
      testId="partners-page"
      title={t("Partners")}
      entityName="Partner"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, name, company, email"
    />
  );
}
