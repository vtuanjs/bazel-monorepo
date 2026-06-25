"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, putAwayNotes, statusTone, useEntityCrud } from "@/lib/mock";
import type { PutAwayNote } from "@/lib/mock";

interface PutAwayForm {
  code: string;
  inboundLocation: string;
  status: PutAwayNote["status"];
  itemCount?: number;
  isDispatch?: boolean;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "inboundLocation", label: "Inbound Location", required: true },
  { name: "status", label: "Status", type: "select", required: true, options: [
    { label: "New", value: "NEW" },
    { label: "In Progress", value: "IN_PROGRESS" },
    { label: "Completed", value: "COMPLETED" },
  ] },
  { name: "itemCount", label: "Item Count", type: "number" },
  { name: "isDispatch", label: "Dispatch", type: "switch" },
];

export default function PutAwayPage() {
  const t = useTranslations("Nav");
  usePageMeta("put-away", [{ title: t("Inbound") }, { title: t("PutAway") }]);

  const crud = useEntityCrud<PutAwayNote, PutAwayForm>({
    seed: putAwayNotes,
    fields,
    matches: (row, q) => [row.code, row.inboundLocation].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("pa"),
      code: values.code,
      inboundLocation: values.inboundLocation,
      status: values.status ?? "NEW",
      itemCount: Number(values.itemCount ?? 0),
      isDispatch: values.isDispatch ?? false,
    }),
  });

  const columns: ColumnsType<PutAwayNote> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Inbound Location", dataIndex: "inboundLocation", key: "inboundLocation" },
    { title: "Items", dataIndex: "itemCount", key: "itemCount" },
    { title: "Dispatch", dataIndex: "isDispatch", key: "isDispatch", render: (v: boolean) => <StatusTag tone={v ? "processing" : "default"}>{v ? "Yes" : "No"}</StatusTag> },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <EntityListPage<PutAwayNote>
      testId="put-away-page"
      title={t("PutAway")}
      entityName="Put-Away Note"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, location"
    />
  );
}
