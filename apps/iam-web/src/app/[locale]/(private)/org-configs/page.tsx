"use client";

import { DeleteOutlined, EditOutlined, PlusOutlined } from "@ant-design/icons";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import {
  OrgConfigQuery,
  type OrgConfigMessage,
} from "@vtuanjsorg/api-client";
import {
  App,
  Button,
  Card,
  Empty,
  Form,
  Input,
  Modal,
  Popconfirm,
  Result,
  Space,
  Table,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";

import { useConnectError } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";

const PAGE_SIZE = 20;

interface ConfigFormValues {
  key: string;
  value: string;
}

export default function OrgConfigsPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();
  const { setBreadcrumbs, setSelectedMenu } = useCommon();

  const [orgId, setOrgId] = useState("");
  const [page, setPage] = useState(1);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingKey, setEditingKey] = useState<string | null>(null);
  const [form] = Form.useForm<ConfigFormValues>();

  useEffect(() => {
    setSelectedMenu("/org-configs");
    setBreadcrumbs([{ title: t("Nav.OrgConfigs") }]);
  }, [setBreadcrumbs, setSelectedMenu, t]);

  const hasOrg = orgId.trim().length > 0;

  const { data, isLoading, error } = useQuery(
    OrgConfigQuery.listOrgConfigs,
    {
      orgId: orgId.trim(),
      pagination: { page, limit: PAGE_SIZE, skip: 0, offset: "" },
    },
    { enabled: hasOrg },
  );

  const invalidateList = () =>
    queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: OrgConfigQuery.listOrgConfigs,
        cardinality: "finite",
      }),
    });

  const setConfig = useMutation(OrgConfigQuery.setOrgConfig, {
    onSuccess: async () => {
      message.success(t("OrgConfigs.SavedSuccess"));
      setModalOpen(false);
      setEditingKey(null);
      form.resetFields();
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const deleteConfig = useMutation(OrgConfigQuery.deleteOrgConfig, {
    onSuccess: async () => {
      message.success(t("OrgConfigs.DeletedSuccess"));
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const openCreate = () => {
    setEditingKey(null);
    form.resetFields();
    setModalOpen(true);
  };

  const openEdit = (config: OrgConfigMessage) => {
    setEditingKey(config.key);
    form.setFieldsValue({ key: config.key, value: config.value });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setConfig.mutate({
      orgId: orgId.trim(),
      key: values.key,
      value: values.value,
    });
  };

  const columns: ColumnsType<OrgConfigMessage> = [
    {
      title: t("Common.Code"),
      dataIndex: "key",
      key: "key",
      render: (key: string) => <Typography.Text code>{key}</Typography.Text>,
    },
    {
      title: t("OrgConfigs.Value"),
      dataIndex: "value",
      key: "value",
      render: (value: string) => (
        <Typography.Text>{value || "-"}</Typography.Text>
      ),
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      width: 160,
      render: (_, config) => (
        <Space>
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={() => openEdit(config)}
          >
            {t("Common.Edit")}
          </Button>
          <Popconfirm
            title={t("OrgConfigs.DeleteConfirm")}
            okText={t("Common.Yes")}
            cancelText={t("Common.No")}
            onConfirm={() =>
              deleteConfig.mutate({ orgId: orgId.trim(), key: config.key })
            }
          >
            <Button
              size="small"
              danger
              icon={<DeleteOutlined />}
              loading={deleteConfig.isPending}
            >
              {t("Common.Delete")}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Card
      data-testid="org-configs-page"
      title={t("Nav.OrgConfigs")}
      extra={
        hasOrg ? (
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t("OrgConfigs.SetConfig")}
          </Button>
        ) : null
      }
    >
      <Input.Search
        allowClear
        enterButton={t("Common.Search")}
        placeholder={t("OrgConfigs.OrgIdPlaceholder")}
        style={{ maxWidth: 480, marginBottom: 16 }}
        onSearch={(value) => {
          setOrgId(value.trim());
          setPage(1);
        }}
      />

      {!hasOrg ? (
        <Empty description={t("OrgConfigs.EnterOrgId")} />
      ) : error ? (
        <Result
          status="error"
          title={t("Common.Error")}
          subTitle={error.message}
        />
      ) : (
        <Table<OrgConfigMessage>
          rowKey="key"
          loading={isLoading}
          columns={columns}
          dataSource={data?.configs ?? []}
          pagination={{
            current: page,
            pageSize: PAGE_SIZE,
            total: data?.pagination?.total ?? 0,
            showSizeChanger: false,
            onChange: (next) => setPage(next),
          }}
        />
      )}

      <Modal
        title={editingKey ? t("OrgConfigs.EditConfig") : t("OrgConfigs.SetConfig")}
        open={modalOpen}
        okText={t("Common.Save")}
        cancelText={t("Common.Cancel")}
        confirmLoading={setConfig.isPending}
        onOk={handleSubmit}
        onCancel={() => {
          setModalOpen(false);
          setEditingKey(null);
          form.resetFields();
        }}
        destroyOnClose
      >
        <Form form={form} layout="vertical" requiredMark>
          <Form.Item label={t("OrgConfigs.OrgId")}>
            <Input value={orgId.trim()} disabled />
          </Form.Item>
          <Form.Item
            name="key"
            label={t("Common.Code")}
            rules={[{ required: true, message: t("OrgConfigs.KeyRequired") }]}
          >
            <Input
              disabled={editingKey !== null}
              placeholder={t("OrgConfigs.KeyPlaceholder")}
            />
          </Form.Item>
          <Form.Item
            name="value"
            label={t("OrgConfigs.Value")}
            rules={[{ required: true, message: t("OrgConfigs.ValueRequired") }]}
          >
            <Input.TextArea rows={3} placeholder={t("OrgConfigs.ValuePlaceholder")} />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
