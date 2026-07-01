"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrgMemberMessage, OrgRoleMessage } from "@vtuanjsorg/api-client";
import { Button, Checkbox, Flex, Form, Input, Modal, Select, Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";
import { useMemo } from "react";

import { buildActionColumn, BaseTable } from "@/components/common";
import { useFormModal } from "@/hooks";
import { testIds } from "@/testIds";
import { formatTimestamp } from "@/utils/format";

import {
  type MemberCreateValues,
  type MemberUpdateValues,
  useOrgMembers,
} from "../_logic/useOrgMembers";
import { useOrgRoles } from "../_logic/useOrgRoles";
import { UserSearchSelect } from "./UserSearchSelect";

interface MemberFormValues {
  userId: string;
  roleId: string;
  jobTitle: string;
  isMainContact: boolean;
}

interface OrgMembersTabProps {
  orgId: string;
}

export function OrgMembersTab({ orgId }: OrgMembersTabProps) {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");

  const {
    members,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading,
    error,
    createMember,
    updateMember,
    deleteMember,
    isCreating,
    isUpdating,
    isDeleting,
  } = useOrgMembers(orgId);

  const { roles } = useOrgRoles(orgId);
  const roleNameById = useMemo(() => {
    const map = new Map<string, string>();
    roles.forEach((role) => map.set(role.id, role.name));
    return map;
  }, [roles]);

  const {
    open: modalOpen,
    editing,
    isEdit,
    form,
    openCreate,
    openEdit,
    close: closeModal,
    handleOk,
    afterOpenChange,
  } = useFormModal<MemberFormValues, OrgMemberMessage>({
      getInitialValues: (record) => ({
        userId: record.userId,
        roleId: record.roleIds[0] ?? "",
        jobTitle: record.jobTitle,
        isMainContact: record.isMainContact,
      }),
      onSubmit: async (values, record) => {
        if (record) {
          const update: MemberUpdateValues = {
            roleId: values.roleId,
            jobTitle: values.jobTitle ?? "",
            isMainContact: Boolean(values.isMainContact),
          };
          await updateMember(record.id, update);
        } else {
          const create: MemberCreateValues = {
            userId: values.userId,
            roleId: values.roleId,
            jobTitle: values.jobTitle ?? "",
            isMainContact: Boolean(values.isMainContact),
          };
          await createMember(create);
        }
      },
    });

  const roleOptions = useMemo(
    () => roles.map((role: OrgRoleMessage) => ({ value: role.id, label: role.name })),
    [roles],
  );

  const columns: ColumnsType<OrgMemberMessage> = [
    {
      title: t("Email"),
      dataIndex: "email",
      key: "email",
    },
    {
      title: t("Name"),
      dataIndex: "name",
      key: "name",
    },
    {
      title: tOrg("Role"),
      dataIndex: "roleIds",
      key: "roleIds",
      render: (roleIds: string[]) =>
        roleIds.length
          ? roleIds.map((id) => roleNameById.get(id) ?? id).join(", ")
          : "-",
    },
    {
      title: tOrg("JobTitle"),
      dataIndex: "jobTitle",
      key: "jobTitle",
      render: (jobTitle: string) => jobTitle || "-",
    },
    {
      title: tOrg("MainContact"),
      dataIndex: "isMainContact",
      key: "isMainContact",
      render: (isMain: boolean) =>
        isMain ? <Tag color="blue">{t("Yes")}</Tag> : <Tag>{t("No")}</Tag>,
    },
    {
      title: t("Status"),
      dataIndex: "disabled",
      key: "disabled",
      render: (disabled: boolean) =>
        disabled ? (
          <Tag color="red">{t("Inactive")}</Tag>
        ) : (
          <Tag color="green">{t("Active")}</Tag>
        ),
    },
    {
      title: tOrg("CreatedAt"),
      key: "createdAt",
      render: (_, record) => formatTimestamp(record.createdAt),
    },
    buildActionColumn<OrgMemberMessage>({
      labels: { title: t("Actions"), edit: t("Edit"), delete: t("Delete") },
      onEdit: openEdit,
      onDelete: (record) => deleteMember(record.id),
      deleteConfirm: {
        title: tOrg("RemoveMemberConfirm"),
        okText: t("Yes"),
        cancelText: t("No"),
      },
      deleteLoading: isDeleting,
    }),
  ];

  return (
    <div data-testid={testIds.orgMembersTab}>
      <Flex justify="flex-end" style={{ marginBottom: 16 }}>
        <Button data-testid={testIds.orgMemberAddBtn} type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          {tOrg("AddMember")}
        </Button>
      </Flex>

      <BaseTable<OrgMemberMessage>
        rowKey="id"
        error={error}
        loading={isLoading}
        columns={columns}
        dataSource={members}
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
        title={isEdit ? tOrg("EditMember") : tOrg("AddMember")}
        okText={isEdit ? t("Save") : t("Create")}
        cancelText={t("Cancel")}
        confirmLoading={isCreating || isUpdating}
        onOk={handleOk}
        onCancel={closeModal}
        afterOpenChange={afterOpenChange}
        destroyOnHidden
        maskClosable={false}
        data-testid={testIds.orgMemberModal}
      >
        <Form
          form={form}
          layout="vertical"
          preserve={false}
          initialValues={{ isMainContact: false }}
        >
          <Form.Item
            name="userId"
            label={isEdit ? t("Email") : tOrg("SelectUser")}
            rules={[{ required: true, message: tOrg("SelectUserRequired") }]}
          >
            <UserSearchSelect disabled={isEdit} initialLabel={editing?.email} />
          </Form.Item>
          <Form.Item
            name="roleId"
            label={tOrg("Role")}
            rules={[{ required: true, message: tOrg("RoleRequired") }]}
          >
            <Select
              placeholder={tOrg("SelectRole")}
              options={roleOptions}
              showSearch
              optionFilterProp="label"
            />
          </Form.Item>
          <Form.Item name="jobTitle" label={tOrg("JobTitle")}>
            <Input placeholder={tOrg("JobTitle")} />
          </Form.Item>
          <Form.Item name="isMainContact" valuePropName="checked">
            <Checkbox>{tOrg("MainContact")}</Checkbox>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
