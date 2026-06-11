"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrgRoleMessage } from "@vtuanjsorg/api-client";
import {
  Alert,
  Button,
  Flex,
  Form,
  Input,
  Modal,
  Popconfirm,
  Space,
  Table,
  Tag,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { formatTimestamp } from "../_logic/format";
import { type RoleFormValues, useOrgRoles } from "../_logic/useOrgRoles";

interface OrgRolesTabProps {
  orgId: string;
}

/**
 * OrgRolesTab lists organization-scoped roles and lets an admin create, edit
 * and delete them. System roles are flagged and cannot be deleted.
 */
export function OrgRolesTab({ orgId }: OrgRolesTabProps) {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");

  const {
    roles,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading,
    error,
    createRole,
    updateRole,
    deleteRole,
    isCreating,
    isUpdating,
    isDeleting,
  } = useOrgRoles(orgId);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrgRoleMessage | null>(null);
  const [form] = Form.useForm<RoleFormValues>();
  const isEdit = Boolean(editing);

  useEffect(() => {
    if (!modalOpen) return;
    if (editing) {
      form.setFieldsValue({
        name: editing.name,
        description: editing.description,
      });
    } else {
      form.resetFields();
    }
  }, [modalOpen, editing, form]);

  const openCreate = () => {
    setEditing(null);
    setModalOpen(true);
  };

  const openEdit = (role: OrgRoleMessage) => {
    setEditing(role);
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
  };

  const handleOk = async () => {
    const values = await form.validateFields();
    if (editing) {
      await updateRole(editing.id, values);
    } else {
      await createRole(values);
    }
    closeModal();
  };

  const columns: ColumnsType<OrgRoleMessage> = [
    {
      title: t("Name"),
      dataIndex: "name",
      key: "name",
    },
    {
      title: t("Description"),
      dataIndex: "description",
      key: "description",
      render: (description: string) => description || "-",
    },
    {
      title: tOrg("RoleType"),
      dataIndex: "isSystem",
      key: "isSystem",
      render: (isSystem: boolean) =>
        isSystem ? (
          <Tag color="gold">{tOrg("System")}</Tag>
        ) : (
          <Tag color="blue">{tOrg("Custom")}</Tag>
        ),
    },
    {
      title: tOrg("CreatedAt"),
      key: "createdAt",
      render: (_, record) => formatTimestamp(record.createdAt),
    },
    {
      title: t("Actions"),
      key: "actions",
      width: 160,
      render: (_, record) => (
        <Space size="small">
          <Button
            type="link"
            size="small"
            onClick={() => openEdit(record)}
            disabled={record.isSystem}
          >
            {t("Edit")}
          </Button>
          <Popconfirm
            title={tOrg("DeleteRoleConfirm")}
            okText={t("Yes")}
            cancelText={t("No")}
            okButtonProps={{ danger: true, loading: isDeleting }}
            onConfirm={() => deleteRole(record.id)}
            disabled={record.isSystem}
          >
            <Button type="link" size="small" danger disabled={record.isSystem}>
              {t("Delete")}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Flex justify="flex-end" style={{ marginBottom: 16 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          {tOrg("CreateRole")}
        </Button>
      </Flex>

      {error ? (
        <Alert
          type="error"
          showIcon
          message={t("Error")}
          description={error.message}
          style={{ marginBottom: 16 }}
        />
      ) : null}

      <Table<OrgRoleMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={roles}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          onChange: (nextPage, nextSize) => {
            setPage(nextPage);
            setPageSize(nextSize);
          },
        }}
      />

      <Modal
        open={modalOpen}
        title={isEdit ? tOrg("EditRole") : tOrg("CreateRole")}
        okText={isEdit ? t("Save") : t("Create")}
        cancelText={t("Cancel")}
        confirmLoading={isCreating || isUpdating}
        onOk={handleOk}
        onCancel={closeModal}
        destroyOnClose
        maskClosable={false}
      >
        <Form form={form} layout="vertical" preserve={false}>
          <Form.Item
            name="name"
            label={t("Name")}
            rules={[{ required: true, message: tOrg("RoleNameRequired") }]}
          >
            <Input placeholder={t("Name")} />
          </Form.Item>
          <Form.Item name="description" label={t("Description")}>
            <Input.TextArea rows={3} placeholder={t("Description")} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
