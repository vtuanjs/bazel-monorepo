"use client";

import { EyeOutlined } from "@ant-design/icons";
import {
  createConnectQueryKey,
  useQuery,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import {
  OrganizationQuery,
  RoleQuery,
  type SystemRoleMessage,
} from "@vtuanjsorg/api-client";
import {
  App,
  Button,
  Descriptions,
  Modal,
  Space,
  Spin,
  Table,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useState } from "react";
import { useTranslations } from "next-intl";

import { PageCard } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";
import { formatUnixSeconds } from "@/utils/format";

export default function RolesPage() {
  const t = useTranslations();
  const queryClient = useQueryClient();

  const [viewId, setViewId] = useState<string | null>(null);

  usePageMeta("roles", [{ title: t("Nav.Roles") }]);

  const { data, isLoading, error } = useQuery(RoleQuery.listRoles, {});
  const { data: appsData } = useQuery(OrganizationQuery.listApps, {});

  const viewQuery = useQuery(
    RoleQuery.getRole,
    { id: viewId ?? "" },
    { enabled: viewId !== null },
  );

  const invalidateList = () =>
    queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: RoleQuery.listRoles,
        cardinality: "finite",
      }),
    });

  const appOptions = (appsData?.apps ?? []).map((app) => ({
    label: app.id,
    value: app.id,
  }));

  const columns: ColumnsType<SystemRoleMessage> = [
    {
      title: t("Common.Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string) => <Typography.Text strong>{name}</Typography.Text>,
    },
    {
      title: t("Roles.AppId"),
      dataIndex: "appId",
      key: "appId",
      render: (appId: string) => appId || "-",
    },
    {
      title: t("Common.Description"),
      dataIndex: "description",
      key: "description",
      render: (description: string) => description || "-",
    },
    {
      title: t("Roles.CreatedAt"),
      key: "createdAt",
      render: (_, role) => formatUnixSeconds(role.createdAt?.seconds),
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 160,
      render: (_, role) => (
        <Space>
          <Button
            size="small"
            icon={<EyeOutlined />}
            onClick={() => setViewId(role.id)}
          >
            {t("Common.View")}
          </Button>
        </Space>
      ),
    },
  ];

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  const viewRole = viewQuery.data?.role;

  return (
    <PageCard
      data-testid={testIds.rolesPage}
      title={t("Nav.Roles")}
    >
      <Table<SystemRoleMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={data?.roles ?? []}
        pagination={{ pageSize: 20, showSizeChanger: true }}
      />

      <Modal
        title={t("Roles.RoleDetails")}
        open={viewId !== null}
        footer={
          <Button onClick={() => setViewId(null)}>{t("Common.Back")}</Button>
        }
        onCancel={() => setViewId(null)}
        destroyOnHidden
      >
        <Spin spinning={viewQuery.isLoading}>
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label={t("Common.Name")}>
              {viewRole?.name ?? "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("Roles.AppId")}>
              {viewRole?.appId || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("Common.Description")}>
              {viewRole?.description || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("Roles.CreatedAt")}>
              {formatUnixSeconds(viewRole?.createdAt?.seconds)}
            </Descriptions.Item>
          </Descriptions>
        </Spin>
      </Modal>
    </PageCard>
  );
}
