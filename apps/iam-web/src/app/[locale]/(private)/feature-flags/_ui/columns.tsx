"use client";

import { EditOutlined } from "@ant-design/icons";
import { Button, Switch, Tag, Typography } from "antd";
import type { TableProps } from "antd";
import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";

interface BuildColumnsArgs {
  // Method-signature form so a narrower-keyed next-intl translator is assignable.
  t(key: string): string;
  togglePending: boolean;
  onToggle: (flag: FeatureFlagMessage, enabled: boolean) => void;
  onEdit: (flag: FeatureFlagMessage) => void;
}

/**
 * buildFeatureFlagColumns produces the AntD Table columns for the feature-flag
 * list. The Mode column surfaces the allowlist/denylist semantics of `inverse`,
 * and the Orgs column shows how many orgs are on the flag.
 */
export function buildFeatureFlagColumns({
  t,
  togglePending,
  onToggle,
  onEdit,
}: BuildColumnsArgs): TableProps<FeatureFlagMessage>["columns"] {
  return [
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
        <Switch
          checked={flag.enabled}
          loading={togglePending}
          onChange={(checked) => onToggle(flag, checked)}
        />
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
      render: (_, flag) => <Tag>{flag.orgIds.length}</Tag>,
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
          data-testid="feature-flag-edit-button"
        >
          {t("Common.Edit")}
        </Button>
      ),
    },
  ];
}
