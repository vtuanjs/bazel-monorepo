"use client";

import type { RuleLabelMessage } from "@vtuanjsorg/api-client";
import { Button, Space, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton } from "@vtuanjsorg/ui";

import { Link } from "@/navigation";
import { testIds } from "@/testIds";
import type { AppTranslations } from "@/lib/i18n-types";
import { formatTimestamp } from "@/utils/format";

import { valueToText } from "../_logic/value";

interface BuildLabelColumnsArgs {
  t: AppTranslations;
  onEdit: (label: RuleLabelMessage) => void;
  onDelete: (id: string) => void;
  isDeleting: boolean;
}

export function buildLabelColumns({
  t,
  onEdit,
  onDelete,
  isDeleting,
}: BuildLabelColumnsArgs): ColumnsType<RuleLabelMessage> {
  return [
    {
      title: t("Rules.Key"),
      dataIndex: "key",
      key: "key",
      render: (key: string, record) => (
        <Link href={`/rules/${record.id}`}>
          <Typography.Text code>{key}</Typography.Text>
        </Link>
      ),
    },
    {
      title: t("Rules.Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string, record) => (
        <Link href={`/rules/${record.id}`}>{name}</Link>
      ),
    },
    {
      title: t("Rules.ResultStrategy"),
      dataIndex: "resultStrategy",
      key: "resultStrategy",
      render: (strategy: string) => <Tag>{strategy || "FIRST_MATCH"}</Tag>,
    },
    {
      title: t("Rules.DefaultOutput"),
      key: "defaultOutput",
      ellipsis: true,
      render: (_, record) => {
        const text = valueToText(record.defaultOutput);
        return text ? <Typography.Text code>{text}</Typography.Text> : "-";
      },
    },
    {
      title: t("Rules.UpdatedAt"),
      key: "updatedAt",
      width: 200,
      render: (_, record) => formatTimestamp(record.updatedAt),
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 200,
      render: (_, record) => (
        <Space size="small">
          <Link href={`/rules/${record.id}`}>
            <Button type="link" size="small" data-testid={testIds.ruleLabelViewBtn}>
              {t("Common.View")}
            </Button>
          </Link>
          <Button type="link" size="small" onClick={() => onEdit(record)}>
            {t("Common.Edit")}
          </Button>
          <ConfirmButton
            type="link"
            size="small"
            danger
            confirmTitle={t("Rules.DeleteLabelConfirm")}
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
