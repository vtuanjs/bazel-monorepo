"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrgMemberMessage, OrgRoleMessage } from "@vtuanjsorg/api-client";
import {
  Alert,
  Button,
  Checkbox,
  Flex,
  Form,
  Input,
  Modal,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";
import { useEffect, useMemo, useState } from "react";

import { formatTimestamp } from "../_logic/format";
import {
  type MemberCreateValues,
  type MemberUpdateValues,
  useOrgMembers,
} from "../_logic/useOrgMembers";
import { useOrgRoles } from "../_logic/useOrgRoles";

interface MemberFormValues {
  userId: string;
  roleId: string;
  jobTitle: string;
  isMainContact: boolean;
}

interface OrgMembersTabProps {
  orgId: string;
}

/**
 * OrgMembersTab lists organization members and lets an admin add, edit role /
 * job-title / main-contact, and remove members. Role options are sourced from
 * the org's roles so the dropdown shows human-readable names.
 */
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

  // Used only to populate the role dropdown with names.
  const { roles } = useOrgRoles(orgId);
  const roleNameById = useMemo(() => {
    const map = new Map<string, string>();
    roles.forEach((role) => map.set(role.id, role.name));
    return map;
  }, [roles]);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrgMemberMessage | null>(null);
  const [form] = Form.useForm<MemberFormValues>();
  const isEdit = Boolean(editing);

  useEffect(() => {
    if (!modalOpen) return;
    if (editing) {
      form.setFieldsValue({
        userId: editing.userId,
        roleId: editing.roleId,
        jobTitle: editing.jobTitle,
        isMainContact: editing.isMainContact,
      });
    } else {
      form.resetFields();
    }
  }, [modalOpen, editing, form]);

  const openCreate = () => {
    setEditing(null);
    setModalOpen(true);
  };

  const openEdit = (member: OrgMemberMessage) => {
    setEditing(member);
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
  };

  const handleOk = async () => {
    const values = await form.validateFields();
    if (editing) {
      const update: MemberUpdateValues = {
        roleId: values.roleId,
        jobTitle: values.jobTitle ?? "",
        isMainContact: Boolean(values.isMainContact),
      };
      await updateMember(editing.id, update);
    } else {
      const create: MemberCreateValues = {
        userId: values.userId,
        roleId: values.roleId,
        jobTitle: values.jobTitle ?? "",
        isMainContact: Boolean(values.isMainContact),
      };
      await createMember(create);
    }
    closeModal();
  };

  const roleOptions = useMemo(
    () => roles.map((role: OrgRoleMessage) => ({ value: role.id, label: role.name })),
    [roles],
  );

  const columns: ColumnsType<OrgMemberMessage> = [
    {
      title: tOrg("UserId"),
      dataIndex: "userId",
      key: "userId",
    },
    {
      title: tOrg("Role"),
      dataIndex: "roleId",
      key: "roleId",
      render: (roleId: string) => roleNameById.get(roleId) ?? roleId,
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
    {
      title: t("Actions"),
      key: "actions",
      width: 160,
      render: (_, record) => (
        <Space size="small">
          <Button type="link" size="small" onClick={() => openEdit(record)}>
            {t("Edit")}
          </Button>
          <Popconfirm
            title={tOrg("RemoveMemberConfirm")}
            okText={t("Yes")}
            cancelText={t("No")}
            okButtonProps={{ danger: true, loading: isDeleting }}
            onConfirm={() => deleteMember(record.id)}
          >
            <Button type="link" size="small" danger>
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
          {tOrg("AddMember")}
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

      <Table<OrgMemberMessage>
        rowKey="id"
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
        destroyOnClose
        maskClosable={false}
      >
        <Form
          form={form}
          layout="vertical"
          preserve={false}
          initialValues={{ isMainContact: false }}
        >
          <Form.Item
            name="userId"
            label={tOrg("UserId")}
            rules={[{ required: true, message: tOrg("UserIdRequired") }]}
          >
            <Input placeholder={tOrg("UserIdHint")} disabled={isEdit} />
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
