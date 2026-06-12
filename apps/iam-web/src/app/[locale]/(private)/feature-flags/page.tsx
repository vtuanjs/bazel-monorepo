"use client";

import { EditOutlined, TeamOutlined } from "@ant-design/icons";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import {
  FeatureFlagQuery,
  type FeatureFlagMessage,
} from "@vtuanjsorg/api-client";
import {
  App,
  Button,
  Card,
  Form,
  Input,
  InputNumber,
  Modal,
  Result,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";

import { useConnectError } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";

const PAGE_SIZE = 20;

interface EditFormValues {
  description: string;
  enabled: boolean;
  orgPercentage: number;
}

export default function FeatureFlagsPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();
  const { setBreadcrumbs, setSelectedMenu } = useCommon();

  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<FeatureFlagMessage | null>(null);
  const [orgTarget, setOrgTarget] = useState<FeatureFlagMessage | null>(null);
  const [orgsToAdd, setOrgsToAdd] = useState<string[]>([]);
  const [form] = Form.useForm<EditFormValues>();

  useEffect(() => {
    setSelectedMenu("/feature-flags");
    setBreadcrumbs([{ title: t("Nav.FeatureFlags") }]);
  }, [setBreadcrumbs, setSelectedMenu, t]);

  const { data, isLoading, error } = useQuery(FeatureFlagQuery.listFeatureFlags, {
    pagination: { page, limit: PAGE_SIZE, skip: 0, offset: "" },
  });

  const invalidateList = () =>
    queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: FeatureFlagQuery.listFeatureFlags,
        cardinality: "finite",
      }),
    });

  const updateFlag = useMutation(FeatureFlagQuery.updateFeatureFlag, {
    onSuccess: async () => {
      message.success(t("FeatureFlags.UpdatedSuccess"));
      setEditing(null);
      form.resetFields();
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const addOrgs = useMutation(FeatureFlagQuery.addFeatureFlagOrgs, {
    onSuccess: async (res) => {
      message.success(t("FeatureFlags.OrgsAddedSuccess"));
      setOrgsToAdd([]);
      if (res.featureFlag) {
        setOrgTarget(res.featureFlag);
      }
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const removeOrgs = useMutation(FeatureFlagQuery.removeFeatureFlagOrgs, {
    onSuccess: async (res) => {
      message.success(t("FeatureFlags.OrgsRemovedSuccess"));
      if (res.featureFlag) {
        setOrgTarget(res.featureFlag);
      }
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const toggleEnabled = (flag: FeatureFlagMessage, enabled: boolean) => {
    updateFlag.mutate({
      id: flag.id,
      description: flag.description,
      enabled,
      orgPercentage: flag.orgPercentage,
    });
  };

  const openEdit = (flag: FeatureFlagMessage) => {
    setEditing(flag);
    form.setFieldsValue({
      description: flag.description,
      enabled: flag.enabled,
      orgPercentage: flag.orgPercentage,
    });
  };

  const handleEdit = async () => {
    if (!editing) {
      return;
    }
    const values = await form.validateFields();
    updateFlag.mutate({
      id: editing.id,
      description: values.description ?? "",
      enabled: values.enabled,
      orgPercentage: values.orgPercentage ?? 0,
    });
  };

  const handleAddOrgs = () => {
    if (!orgTarget || orgsToAdd.length === 0) {
      return;
    }
    addOrgs.mutate({ featureFlagId: orgTarget.id, orgIds: orgsToAdd });
  };

  const columns: ColumnsType<FeatureFlagMessage> = [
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
          loading={updateFlag.isPending}
          onChange={(checked) => toggleEnabled(flag, checked)}
        />
      ),
    },
    {
      title: t("FeatureFlags.OrgPercentage"),
      dataIndex: "orgPercentage",
      key: "orgPercentage",
      width: 130,
      render: (pct: number) => `${pct}%`,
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
      width: 200,
      render: (_, flag) => (
        <Space>
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={() => openEdit(flag)}
          >
            {t("Common.Edit")}
          </Button>
          <Button
            size="small"
            icon={<TeamOutlined />}
            onClick={() => {
              setOrgTarget(flag);
              setOrgsToAdd([]);
            }}
          >
            {t("FeatureFlags.ManageOrgs")}
          </Button>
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

  return (
    <Card title={t("Nav.FeatureFlags")} data-testid="feature-flags-page">
      <Table<FeatureFlagMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={data?.featureFlags ?? []}
        pagination={{
          current: page,
          pageSize: PAGE_SIZE,
          total: data?.pagination?.total ?? 0,
          showSizeChanger: false,
          onChange: (next) => setPage(next),
        }}
      />

      <Modal
        title={t("FeatureFlags.EditFlag")}
        open={editing !== null}
        okText={t("Common.Save")}
        cancelText={t("Common.Cancel")}
        confirmLoading={updateFlag.isPending}
        onOk={handleEdit}
        onCancel={() => {
          setEditing(null);
          form.resetFields();
        }}
        destroyOnClose
      >
        <Typography.Paragraph type="secondary">
          {editing?.name}
        </Typography.Paragraph>
        <Form form={form} layout="vertical">
          <Form.Item name="description" label={t("Common.Description")}>
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item
            name="orgPercentage"
            label={t("FeatureFlags.OrgPercentage")}
            rules={[
              {
                type: "number",
                min: 0,
                max: 100,
                message: t("FeatureFlags.PercentageRange"),
              },
            ]}
          >
            <InputNumber min={0} max={100} style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item
            name="enabled"
            label={t("FeatureFlags.Enabled")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={t("FeatureFlags.ManageOrgs")}
        open={orgTarget !== null}
        footer={
          <Button onClick={() => setOrgTarget(null)}>{t("Common.Back")}</Button>
        }
        onCancel={() => setOrgTarget(null)}
        destroyOnClose
      >
        <Typography.Paragraph type="secondary">
          {orgTarget?.name}
        </Typography.Paragraph>

        <Typography.Title level={5}>
          {t("FeatureFlags.CurrentOrgs")}
        </Typography.Title>
        {orgTarget && orgTarget.orgIds.length > 0 ? (
          <Space size={[8, 8]} wrap style={{ marginBottom: 16 }}>
            {orgTarget.orgIds.map((orgId) => (
              <Tag
                key={orgId}
                closable
                onClose={(e) => {
                  e.preventDefault();
                  removeOrgs.mutate({
                    featureFlagId: orgTarget.id,
                    orgIds: [orgId],
                  });
                }}
              >
                {orgId}
              </Tag>
            ))}
          </Space>
        ) : (
          <Typography.Paragraph type="secondary">
            {t("FeatureFlags.NoOrgs")}
          </Typography.Paragraph>
        )}

        <Typography.Title level={5}>
          {t("FeatureFlags.AddOrgs")}
        </Typography.Title>
        <Space.Compact style={{ width: "100%" }}>
          <Select
            mode="tags"
            style={{ width: "100%" }}
            value={orgsToAdd}
            onChange={setOrgsToAdd}
            placeholder={t("FeatureFlags.AddOrgsPlaceholder")}
            tokenSeparators={[",", " "]}
          />
          <Button
            type="primary"
            loading={addOrgs.isPending}
            disabled={orgsToAdd.length === 0}
            onClick={handleAddOrgs}
          >
            {t("Common.Create")}
          </Button>
        </Space.Compact>
      </Modal>
    </Card>
  );
}
