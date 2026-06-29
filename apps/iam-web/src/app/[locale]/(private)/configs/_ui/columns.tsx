"use client";

import { EyeOutlined } from "@ant-design/icons";
import { Button, Typography, Tag } from "antd";
import type { TableProps } from "antd";
import type { ConfigKeyMessage } from "@vtuanjsorg/api-client";

import { Link } from "@/navigation";
import type { AppTranslations } from "@/lib/i18n-types";
import { testIds } from "@/testIds";

interface BuildColumnsArgs {
  t: AppTranslations;
}

export function buildConfigColumns({
  t,
}: BuildColumnsArgs): TableProps<ConfigKeyMessage>["columns"] {
  return [
    {
      title: t("OrgConfigs.Key"),
      dataIndex: "id",
      key: "id",
      render: (id: string, config) => (
        <Link href={`/configs/${config.id}`}>
          <Typography.Text code>{id}</Typography.Text>
        </Link>
      ),
    },
    {
      title: t("OrgConfigs.Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string, config) => (
        <Link href={`/configs/${config.id}`}> {name}</Link>
      ),
    },
    {
      title: t("OrgConfigs.Description"),
      dataIndex: "description",
      key: "description",
      ellipsis: true,
      render: (desc: string | undefined) => (
        <Typography.Text>{desc || "-"}</Typography.Text>
      ),
    },
    {
      title: t("OrgConfigs.TotalOrgs"),
      dataIndex: "totalOrgConfigs",
      key: "totalOrgConfigs",
      align: "center",
      render: (_, config) => <Tag>{config.totalOrgConfigs || "-"}</Tag>,
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 100,
      render: (_, config) => (
        <Link href={`/configs/${config.id}`}>
          <Button
            size="small"
            icon={<EyeOutlined />}
            data-testid={testIds.configViewBtn}
          >
            {t("Common.View")}
          </Button>
        </Link>
      ),
    },
  ];
}
