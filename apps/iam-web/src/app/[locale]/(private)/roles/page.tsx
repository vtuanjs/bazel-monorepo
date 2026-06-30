"use client";

import { EyeOutlined, PlusOutlined } from "@ant-design/icons";
import {
  createConnectQueryKey,
  useMutation,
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
  Form,
  Input,
  Modal,
  Select,
  Space,
  Spin,
  Table,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton, ErrorResult } from "@vtuanjsorg/ui";
import { useState } from "react";
import { useTranslations } from "next-intl";

import { PageCard } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";
import { testIds } from "@/testIds";
import { formatUnixSeconds } from "@/utils/format";

interface CreateRoleFormValues {
  name: string;
  description: string;
  appId: string;
}

export default function RolesPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();

  const [createOpen, setCreateOpen] = useState(false);
  const [viewId, setViewId] = useState<string | null>(null);
  const [form] = Form.useForm<CreateRoleFormValues>();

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

  const createRole = useMutation(RoleQuery.createRole, {
    onSuccess: async () => {
      message.success(t("Roles.CreatedSuccess"));
      setCreateOpen(false);
      form.resetFields();
      await invalidateList();
    },
    onError: (err) => {
      handleError(err, t("Common.Error"));
    },
  });

  const handleCreate = async () => {
    const values = await form.validateFields();
    createRole.mutate({
      name: values.name,
      description: values.description,
      appId: values.appId ?? "",
    });
  };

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
      action={
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => setCreateOpen(true)}
          data-testid={testIds.rolesCreateButton}
        >
          {t("Roles.CreateRole")}
        </Button>
      }
    >
      <Table<SystemRoleMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={data?.roles ?? []}
        pagination={{ pageSize: 20, showSizeChanger: true }}
      />

      <Modal
        title={t("Roles.CreateRole")}
        open={createOpen}
        okText={t("Common.Create")}
        cancelText={t("Common.Cancel")}
        confirmLoading={createRole.isPending}
        onOk={handleCreate}
        onCancel={() => {
          setCreateOpen(false);
          form.resetFields();
        }}
        destroyOnHidden
      >
        <Form form={form} layout="vertical" requiredMark>
          <Form.Item
            name="name"
            label={t("Common.Name")}
            rules={[{ required: true, message: t("Roles.NameRequired") }]}
          >
            <Input placeholder={t("Roles.NamePlaceholder")} />
          </Form.Item>
          <Form.Item name="appId" label={t("Roles.AppId")}>
            <Select
              allowClear
              placeholder={t("Roles.AppIdPlaceholder")}
              options={appOptions}
            />
          </Form.Item>
          <Form.Item name="description" label={t("Common.Description")}>
            <Input.TextArea
              rows={3}
              placeholder={t("Roles.DescriptionPlaceholder")}
            />
          </Form.Item>
        </Form>
      </Modal>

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
