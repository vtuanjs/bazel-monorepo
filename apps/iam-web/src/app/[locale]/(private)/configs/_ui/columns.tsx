"use client";

import { EyeOutlined } from "@ant-design/icons";
import { Button, Tag, Typography } from "antd";
import type { TableProps } from "antd";
import type { ConfigKeyMessage } from "@vtuanjsorg/api-client";

import { Link } from "@/navigation";

interface BuildColumnsArgs {
  t(key: string): string;
}

export function buildConfigColumns({
  t,
}: BuildColumnsArgs): TableProps<ConfigKeyMessage>["columns"] {
  return [
    {
      title: t("OrgConfigs.Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string) => <Typography.Text code>{name}</Typography.Text>,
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
      title: t("OrgConfigs.ValueType"),
      dataIndex: "valueType",
      key: "valueType",
      width: 120,
      render: (type: string) => <Tag>{type}</Tag>,
    },
    {
      title: t("OrgConfigs.TotalOrgs"),
      dataIndex: "totalOrgConfigs",
      key: "totalOrgConfigs",
      width: 120,
      align: "center",
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 100,
      render: (_, config) => (
        <Link href={`/configs/${config.name}`}>
          <Button
            size="small"
            icon={<EyeOutlined />}
            data-testid="config-view-btn"
          >
            {t("Common.View")}
          </Button>
        </Link>
      ),
    },
  ];
}
