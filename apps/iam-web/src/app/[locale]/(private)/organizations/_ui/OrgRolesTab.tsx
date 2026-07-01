"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrgRoleMessage } from "@vtuanjsorg/api-client";
import { Button, Flex, Form, Input, Modal, Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { buildActionColumn, BaseTable } from "@/components/common";
import { useFormModal } from "@/hooks";
import { testIds } from "@/testIds";
import { formatTimestamp } from "@/utils/format";

import { type RoleFormValues, useOrgRoles } from "../_logic/useOrgRoles";

interface OrgRolesTabProps {
  orgId: string;
}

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

  const {
    open: modalOpen,
    isEdit,
    form,
    openCreate,
    openEdit,
    close: closeModal,
    handleOk,
    afterOpenChange,
  } = useFormModal<RoleFormValues, OrgRoleMessage>({
      getInitialValues: (record) => ({
        name: record.name,
        description: record.description,
      }),
      onSubmit: async (values, record) => {
        if (record) {
          await updateRole(record.id, values);
        } else {
          await createRole(values);
        }
      },
    });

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
    buildActionColumn<OrgRoleMessage>({
      labels: { title: t("Actions"), edit: t("Edit"), delete: t("Delete") },
      onEdit: openEdit,
      onDelete: (record) => deleteRole(record.id),
      deleteConfirm: {
        title: tOrg("DeleteRoleConfirm"),
        okText: t("Yes"),
        cancelText: t("No"),
      },
      deleteLoading: isDeleting,
      editDisabled: (record) => record.isSystem,
      deleteDisabled: (record) => record.isSystem,
    }),
  ];

  return (
    <div data-testid={testIds.orgRolesTab}>
      <Flex justify="flex-end" style={{ marginBottom: 16 }}>
        <Button data-testid={testIds.orgRoleCreateBtn} type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          {tOrg("CreateRole")}
        </Button>
      </Flex>

      <BaseTable<OrgRoleMessage>
        rowKey="id"
        error={error}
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
        afterOpenChange={afterOpenChange}
        destroyOnHidden
        maskClosable={false}
        data-testid={testIds.orgRoleModal}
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
