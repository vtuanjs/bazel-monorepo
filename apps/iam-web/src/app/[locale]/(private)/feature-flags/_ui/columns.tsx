"use client";

import { EditOutlined } from "@ant-design/icons";
import { Button, Switch, Tag, Typography } from "antd";
import type { TableProps } from "antd";
import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";

import type { AppTranslations } from "@/lib/i18n-types";
import { testIds } from "@/testIds";

interface BuildColumnsArgs {
  t: AppTranslations;
  onEdit: (flag: FeatureFlagMessage) => void;
}

export function buildFeatureFlagColumns({
  t,
  onEdit,
}: BuildColumnsArgs): TableProps<FeatureFlagMessage>["columns"] {
  return [
    {
      title: t("Common.Key"),
      dataIndex: "id",
      key: "id",
      render: (id: string) => <Typography.Text strong>{id}</Typography.Text>,
    },
    {
      title: t("Common.Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string) => <Typography.Text strong>{name}</Typography.Text>,
    },
    {
      title: t("Common.Description"),
      dataIndex: "description",
      key: "description",
      render: (description: string) => description || "-",
    },
    {
      title: t("Common.Status"),
      key: "enabled",
      width: 110,
      render: (_, flag) => (
        <Switch checked={flag.enabled} disabled />
      ),
    },
    {
      title: t("FeatureFlags.Mode"),
      key: "inverse",
      width: 130,
      render: (_, flag) => (
        <Tag color={flag.inverse ? "volcano" : "green"}>
          {flag.inverse ? t("FeatureFlags.Denylist") : t("FeatureFlags.Allowlist")}
        </Tag>
      ),
    },
    {
      title: t("FeatureFlags.Orgs"),
      key: "orgIds",
      width: 100,
      render: (_, flag) => <Tag>{flag.orgIds.length || "-"}</Tag>,
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 140,
      render: (_, flag) => (
        <Button
          size="small"
          icon={<EditOutlined />}
          onClick={() => onEdit(flag)}
          data-testid={testIds.featureFlagEditButton}
        >
          {t("Common.Manage")}
        </Button>
      ),
    },
  ];
}
