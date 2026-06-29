"use client";

import { ArrowLeftOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Descriptions,
  Flex,
  Skeleton,
  Space,
  Table,
  Typography,
} from "antd";
import type { TableProps } from "antd";
import type { OrgConfigMessage } from "@vtuanjsorg/api-client";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";
import { use } from "react";

import { usePageMeta } from "@/hooks";
import { Link } from "@/navigation";
import { dynamicTestIds, testIds } from "@/testIds";
import { formatTimestamp } from "@/utils/format";

import { useConfigDetail } from "../_logic/useConfigDetail";

interface ConfigDetailPageProps {
  params: Promise<{ id: string }>;
}

export default function ConfigDetailPage({ params }: ConfigDetailPageProps) {
  const { id } = use(params);
  const t = useTranslations();

  const {
    config,
    isLoading,
    error,
    orgConfigs,
    orgConfigsTotal,
    orgConfigsPage,
    orgConfigsPageSize,
    onOrgConfigsPaginationChange,
    isOrgConfigsLoading,
    saveEdit,
  } = useConfigDetail(id);

  usePageMeta("configs", [
    { title: t("Nav.OrgConfigs"), href: "/configs" },
    { title: config?.name ?? id },
  ]);

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  const orgColumns: TableProps<OrgConfigMessage>["columns"] = [
    {
      title: t("OrgConfigs.OrgId"),
      dataIndex: "orgId",
      key: "orgId",
      render: (orgId: string) => (
        <Typography.Text copyable={{ text: orgId }}>
          {orgId}
        </Typography.Text>
      ),
    },
    {
      title: t("OrgConfigs.Value"),
      dataIndex: "value",
      key: "value",
      width: 200,
      render: (value: string, record: OrgConfigMessage) => (
        <Typography.Text
          editable={{
            onChange: (newValue) => saveEdit(record.orgId, newValue),
          }}
          data-testid={dynamicTestIds.orgConfigEditBtn(record.orgId)}
        >
          {value || "-"}
        </Typography.Text>
      ),
    },
    {
      title: t("OrgConfigs.UpdatedAt"),
      key: "updatedAt",
      width: 200,
      render: (_, cfg) => formatTimestamp(cfg.updatedAt),
    },
  ];

  return (
    <Card>
      <Flex justify="space-between" align="center" style={{ marginBottom: 16 }}>
        <Space>
          <Link href="/configs">
            <Button icon={<ArrowLeftOutlined />}>{t("Common.Back")}</Button>
          </Link>
          <Typography.Title level={3} style={{ margin: 0 }}>
            {config?.name ?? t("Nav.OrgConfigs")}
          </Typography.Title>
        </Space>
      </Flex>

      {isLoading || !config ? (
        <Skeleton active paragraph={{ rows: 6 }} />
      ) : (
        <>
          <Descriptions
            bordered
            column={1}
            size="small"
            style={{ marginBottom: 24 }}
          >
            <Descriptions.Item label={t("OrgConfigs.Name")}>
              <Typography.Text code>{config.name}</Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label={t("OrgConfigs.Description")}>
              {config.description || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("OrgConfigs.TotalOrgs")}>
              {config.totalOrgConfigs || "-"}
            </Descriptions.Item>
          </Descriptions>

          <Typography.Title level={5}>
            {t("OrgConfigs.OrgsUsingKey")}
          </Typography.Title>
          <Table<OrgConfigMessage>
            rowKey="id"
            loading={isOrgConfigsLoading}
            columns={orgColumns}
            dataSource={orgConfigs}
            data-testid={testIds.orgConfigOrgsTable}
            pagination={{
              current: orgConfigsPage,
              pageSize: orgConfigsPageSize,
              total: orgConfigsTotal,
              showSizeChanger: false,
              onChange: onOrgConfigsPaginationChange,
            }}
          />
        </>
      )}
    </Card>
  );
}
