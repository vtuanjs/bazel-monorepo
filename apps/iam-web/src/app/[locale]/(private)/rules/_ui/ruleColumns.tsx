"use client";

import type { RuleMessage } from "@vtuanjsorg/api-client";
import { Button, Space, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton, StatusTag } from "@vtuanjsorg/ui";

import type { AppTranslations } from "@/lib/i18n-types";

interface BuildRuleColumnsArgs {
  t: AppTranslations;
  onEdit: (rule: RuleMessage) => void;
  onDelete: (id: string) => void;
  isDeleting: boolean;
}

export function buildRuleColumns({
  t,
  onEdit,
  onDelete,
  isDeleting,
}: BuildRuleColumnsArgs): ColumnsType<RuleMessage> {
  return [
    {
      title: t("Rules.Priority"),
      dataIndex: "priority",
      key: "priority",
      width: 90,
      align: "center",
      sorter: (a, b) => a.priority - b.priority,
      defaultSortOrder: "ascend",
      render: (priority: number) => <Tag>{priority}</Tag>,
    },
    {
      title: t("Rules.TenantId"),
      dataIndex: "tenantId",
      key: "tenantId",
      width: 140,
      render: (tenantId: string) =>
        tenantId ? (
          <Typography.Text copyable={{ text: tenantId }} ellipsis>
            {tenantId}
          </Typography.Text>
        ) : (
          <Tag color="blue">{t("Rules.Global")}</Tag>
        ),
    },
    {
      title: t("Rules.ConditionExpr"),
      dataIndex: "conditionExpr",
      key: "conditionExpr",
      ellipsis: true,
      render: (expr: string) => <Typography.Text code>{expr}</Typography.Text>,
    },
    {
      title: t("Rules.OutputExpr"),
      dataIndex: "outputExpr",
      key: "outputExpr",
      ellipsis: true,
      render: (expr: string) => <Typography.Text code>{expr}</Typography.Text>,
    },
    {
      title: t("Common.Status"),
      dataIndex: "enabled",
      key: "enabled",
      width: 110,
      render: (enabled: boolean) => (
        <StatusTag tone={enabled ? "success" : "default"}>
          {enabled ? t("Rules.Enabled") : t("Rules.Disabled")}
        </StatusTag>
      ),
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
            confirmTitle={t("Rules.DeleteRuleConfirm")}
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
