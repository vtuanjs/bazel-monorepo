"use client";

import type { RuleLabelFieldMessage } from "@vtuanjsorg/api-client";
import { Button, Space, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton } from "@vtuanjsorg/ui";

import type { AppTranslations } from "@/lib/i18n-types";

import { type SelectOption } from "../_logic/fieldTypes";
import { valueToJs } from "../_logic/value";

interface BuildFieldColumnsArgs {
  t: AppTranslations;
  onEdit: (field: RuleLabelFieldMessage) => void;
  onDelete: (id: string) => void;
  isDeleting: boolean;
}

/** Translated display label for a field type (literal keys for typed t). */
function typeLabel(t: AppTranslations, ft: string): string {
  switch (ft) {
    case "ORG":
      return t("Rules.TypeOrg");
    case "NUMBER":
      return t("Rules.TypeNumber");
    case "STRING":
      return t("Rules.TypeString");
    case "BOOL":
      return t("Rules.TypeBool");
    case "SELECT":
      return t("Rules.TypeSelect");
    default:
      return ft;
  }
}

export function buildFieldColumns({
  t,
  onEdit,
  onDelete,
  isDeleting,
}: BuildFieldColumnsArgs): ColumnsType<RuleLabelFieldMessage> {
  return [
    {
      title: t("Rules.FieldKey"),
      dataIndex: "key",
      key: "key",
      render: (key: string) => <Typography.Text code>{key}</Typography.Text>,
    },
    {
      title: t("Rules.FieldName"),
      dataIndex: "name",
      key: "name",
    },
    {
      title: t("Rules.FieldType"),
      dataIndex: "fieldType",
      key: "fieldType",
      width: 130,
      render: (ft: string) => <Tag>{typeLabel(t, ft)}</Tag>,
    },
    {
      title: t("Rules.FieldOptions"),
      key: "options",
      render: (_, record) => {
        if (record.fieldType !== "SELECT") return "-";
        const opts = (valueToJs(record.options) as SelectOption[] | undefined) ?? [];
        if (opts.length === 0) return "-";
        return (
          <Space size={[0, 4]} wrap>
            {opts.map((o) => (
              <Tag key={o.value}>{o.label || o.value}</Tag>
            ))}
          </Space>
        );
      },
    },
    {
      title: t("Rules.FieldRequired"),
      dataIndex: "required",
      key: "required",
      width: 100,
      align: "center",
      render: (required: boolean) => (required ? <Tag color="blue">✓</Tag> : "-"),
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 160,
      render: (_, record) => (
        <Space size="small">
          <Button type="link" size="small" onClick={() => onEdit(record)}>
            {t("Common.Edit")}
          </Button>
          <ConfirmButton
            type="link"
            size="small"
            danger
            confirmTitle={t("Rules.DeleteFieldConfirm")}
            okText={t("Common.Yes")}
            cancelText={t("Common.No")}
            popconfirmProps={{ okButtonProps: { danger: true, loading: isDeleting } }}
            onConfirm={() => onDelete(record.id)}
          >
            {t("Common.Delete")}
          </ConfirmButton>
        </Space>
      ),
    },
  ];
}
