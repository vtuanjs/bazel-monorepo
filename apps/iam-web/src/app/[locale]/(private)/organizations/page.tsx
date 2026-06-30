"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrganizationMessage } from "@vtuanjsorg/api-client";
import { Button, Space, Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ConfirmButton, StatusTag } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";
import { useState } from "react";

import { PageCard, BaseTable } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";
import { formatTimestamp } from "@/utils/format";

import {
  type OrgFormValues,
  useOrganizations,
} from "./_logic/useOrganizations";
import { OrganizationFormModal } from "./_ui/OrganizationFormModal";

export default function OrganizationsPage() {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");

  const {
    organizations,
    pendingIds,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading,
    error,
    createOrg,
    updateOrg,
    deleteOrg,
    isCreating,
    isUpdating,
    isDeleting,
    availableApps,
  } = useOrganizations();

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrganizationMessage | null>(null);

  usePageMeta("organizations", [{ title: tOrg("Title") }]);

  const openCreate = () => {
    setEditing(null);
    setModalOpen(true);
  };

  const openEdit = (org: OrganizationMessage) => {
    setEditing(org);
    setModalOpen(true);
  };

  const handleSubmit = async (values: OrgFormValues) => {
    if (editing) {
      await updateOrg(editing.id, values);
    } else {
      await createOrg(values);
    }
    setModalOpen(false);
    setEditing(null);
  };

  const columns: ColumnsType<OrganizationMessage> = [
    {
      title: t("Code"),
      dataIndex: "code",
      key: "code",
      render: (code: string, record) => (
        <Link href={`/organizations/${record.id}`}>{code || record.id}</Link>
      ),
    },
    {
      title: t("Name"),
      dataIndex: "name",
      key: "name",
      render: (name: string, record) => (
        <Link href={`/organizations/${record.id}`}>{name}</Link>
      ),
    },
    {
      title: t("Status"),
      dataIndex: "locked",
      key: "locked",
      render: (locked: boolean) => (
        <StatusTag tone={locked ? "error" : "success"}>
          {locked ? tOrg("Locked") : t("Active")}
        </StatusTag>
      ),
    },
    {
      title: tOrg("Apps"),
      key: "apps",
      render: (_: unknown, record: OrganizationMessage) =>
        record.apps?.length
          ? record.apps.map((id) => <Tag key={id}>{id}</Tag>)
          : "-",
    },
    {
      title: tOrg("CreatedAt"),
      key: "createdAt",
      render: (_, record) => formatTimestamp(record.createdAt),
    },
    {
      title: t("Actions"),
      key: "actions",
      width: 220,
      render: (_, record) => (
        <Space size="small">
          <Link href={`/organizations/${record.id}`}>
            <Button type="link" size="small">
              {t("View")}
            </Button>
          </Link>
          <Button type="link" size="small" onClick={() => openEdit(record)}>
            {t("Edit")}
          </Button>
          <ConfirmButton
            type="link"
            size="small"
            danger
            confirmTitle={tOrg("DeleteConfirmTitle")}
            confirmDescription={tOrg("DeleteConfirmDescription")}
            okText={t("Yes")}
            cancelText={t("No")}
            popconfirmProps={{ okButtonProps: { danger: true, loading: isDeleting } }}
            onConfirm={() => deleteOrg(record.id)}
          >
            {t("Delete")}
          </ConfirmButton>
        </Space>
      ),
    },
  ];

  return (
    <PageCard
      data-testid={testIds.organizationsPage}
      title={tOrg("Title")}
      action={
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={openCreate}
          data-testid={testIds.organizationsCreateButton}
        >
          {tOrg("CreateOrganization")}
        </Button>
      }
    >
      <BaseTable<OrganizationMessage>
        rowKey="id"
        error={error}
        loading={isLoading}
        columns={columns}
        dataSource={organizations}
        rowClassName={freshRowClassName(pendingIds)}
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

      <OrganizationFormModal
        open={modalOpen}
        organization={editing}
        confirmLoading={isCreating || isUpdating}
        availableApps={availableApps}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onSubmit={handleSubmit}
      />
    </PageCard>
  );
}
