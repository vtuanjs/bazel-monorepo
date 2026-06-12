"use client";

import { DeleteOutlined, EyeOutlined, PlusOutlined } from "@ant-design/icons";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import {
  RoleQuery,
  type SystemRoleMessage,
} from "@vtuanjsorg/api-client";
import {
  App,
  Button,
  Card,
  Descriptions,
  Form,
  Input,
  Modal,
  Popconfirm,
  Result,
  Space,
  Spin,
  Table,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";

import { useConnectError } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";

interface CreateRoleFormValues {
  name: string;
  description: string;
}

function formatTimestamp(seconds?: bigint): string {
  if (seconds === undefined) {
    return "-";
  }
  return new Date(Number(seconds) * 1000).toLocaleString();
}

export default function RolesPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();
  const { setBreadcrumbs, setSelectedMenu } = useCommon();

  const [createOpen, setCreateOpen] = useState(false);
  const [viewId, setViewId] = useState<string | null>(null);
  const [form] = Form.useForm<CreateRoleFormValues>();

  useEffect(() => {
    setSelectedMenu("/roles");
    setBreadcrumbs([{ title: t("Nav.Roles") }]);
  }, [setBreadcrumbs, setSelectedMenu, t]);

  const { data, isLoading, error } = useQuery(RoleQuery.listRoles, {});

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

  const deleteRole = useMutation(RoleQuery.deleteRole, {
    onSuccess: async () => {
      message.success(t("Roles.DeletedSuccess"));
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
    });
  };

  const columns: ColumnsType<SystemRoleMessage> = [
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
      title: t("Roles.CreatedAt"),
      key: "createdAt",
      render: (_, role) => formatTimestamp(role.createdAt?.seconds),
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
          <Popconfirm
            title={t("Roles.DeleteConfirm")}
            okText={t("Common.Yes")}
            cancelText={t("Common.No")}
            onConfirm={() => deleteRole.mutate({ id: role.id })}
          >
            <Button
              size="small"
              danger
              icon={<DeleteOutlined />}
              loading={deleteRole.isPending}
            >
              {t("Common.Delete")}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  if (error) {
    return (
      <Result
        status="error"
        title={t("Common.Error")}
        subTitle={error.message}
      />
    );
  }

  const viewRole = viewQuery.data?.role;

  return (
    <Card
      data-testid="roles-page"
      title={t("Nav.Roles")}
      extra={
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => setCreateOpen(true)}
          data-testid="roles-create-button"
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
        destroyOnClose
      >
        <Form form={form} layout="vertical" requiredMark>
          <Form.Item
            name="name"
            label={t("Common.Name")}
            rules={[{ required: true, message: t("Roles.NameRequired") }]}
          >
            <Input placeholder={t("Roles.NamePlaceholder")} />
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
        destroyOnClose
      >
        <Spin spinning={viewQuery.isLoading}>
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label={t("Common.Name")}>
              {viewRole?.name ?? "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("Common.Description")}>
              {viewRole?.description || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("Roles.CreatedAt")}>
              {formatTimestamp(viewRole?.createdAt?.seconds)}
            </Descriptions.Item>
          </Descriptions>
        </Spin>
      </Modal>
    </Card>
  );
}
