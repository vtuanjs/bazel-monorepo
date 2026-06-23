"use client";

import type { RuleMessage } from "@vtuanjsorg/api-client";
import { LeftOutlined, RightOutlined } from "@ant-design/icons";
import { Button, Space, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton, StatusTag } from "@vtuanjsorg/ui";

import type { AppTranslations } from "@/lib/i18n-types";

interface BuildRuleColumnsArgs {
  t: AppTranslations;
  onEdit: (rule: RuleMessage) => void;
  onDelete: (id: string) => void;
  isDeleting: boolean;
  idExpanded: boolean;
  onToggleId: () => void;
}

export function buildRuleColumns({
  t,
  onEdit,
  onDelete,
  isDeleting,
  idExpanded,
  onToggleId,
}: BuildRuleColumnsArgs): ColumnsType<RuleMessage> {
  return [
    {
      title: t("Rules.Priority"),
      dataIndex: "priority",
      key: "priority",
      width: 90,
      align: "center",
      render: (priority: number) => <Tag>{priority}</Tag>,
    },
    {
      title: (
        <Space size={4}>
          {t("Common.Id")}
          <Button
            type="text"
            size="small"
            icon={idExpanded ? <LeftOutlined /> : <RightOutlined />}
            onClick={onToggleId}
            style={{ fontSize: 10 }}
          />
        </Space>
      ),
      dataIndex: "id",
      key: "id",
      width: idExpanded ? 320 : 120,
      render: idExpanded
        ? (id: string) => <Typography.Text>{id}</Typography.Text>
        : (id: string) => (
            <Typography.Text ellipsis={{ tooltip: id }} style={{ maxWidth: 100 }}>
              {id}
            </Typography.Text>
          ),
    },
    {
      title: t("Rules.Org"),
      dataIndex: "orgName",
      key: "orgName",
      width: 140,
      render: (orgName: string) =>
        orgName ? (
          <Typography.Text code ellipsis={{ tooltip: orgName }} style={{ maxWidth: 140 }}>
            {orgName}
          </Typography.Text>
        ) : (
          <Tag color="blue">{t("Rules.Global")}</Tag>
        ),
    },
    {
      title: t("Rules.ConditionExpr"),
      dataIndex: "conditionExpr",
      key: "conditionExpr",
      width: 300,
      render: (expr: string) => (
        <Typography.Text code ellipsis={{ tooltip: expr }} style={{ maxWidth: 300 }}>
          {expr}
        </Typography.Text>
      ),
    },
    {
      title: t("Rules.OutputExpr"),
      dataIndex: "outputExpr",
      key: "outputExpr",
      width: 130,
      render: (expr: string) => (
        <Typography.Text code ellipsis={{ tooltip: expr }} style={{ maxWidth: 130 }}>
          {expr}
        </Typography.Text>
      ),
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
