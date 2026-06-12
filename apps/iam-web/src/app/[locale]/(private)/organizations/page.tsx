"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { OrganizationMessage } from "@vtuanjsorg/api-client";
import {
  Alert,
  Button,
  Card,
  Flex,
  Popconfirm,
  Space,
  Table,
  Tag,
  Typography,
} from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { Link } from "@/navigation";
import { useCommon } from "@/lib/context";

import { formatTimestamp } from "./_logic/format";
import {
  type OrgFormValues,
  useOrganizations,
} from "./_logic/useOrganizations";
import { OrganizationFormModal } from "./_ui/OrganizationFormModal";

export default function OrganizationsPage() {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");
  const { setBreadcrumbs, setSelectedMenu } = useCommon();

  const {
    organizations,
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
  } = useOrganizations();

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrganizationMessage | null>(null);

  useEffect(() => {
    setSelectedMenu("organizations");
    setBreadcrumbs([{ title: tOrg("Title") }]);
  }, [setSelectedMenu, setBreadcrumbs, tOrg]);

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
      render: (locked: boolean) =>
        locked ? (
          <Tag color="red">{tOrg("Locked")}</Tag>
        ) : (
          <Tag color="green">{t("Active")}</Tag>
        ),
    },
    {
      title: tOrg("Address"),
      dataIndex: "address",
      key: "address",
      ellipsis: true,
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
          <Popconfirm
            title={tOrg("DeleteConfirmTitle")}
            description={tOrg("DeleteConfirmDescription")}
            okText={t("Yes")}
            cancelText={t("No")}
            okButtonProps={{ danger: true, loading: isDeleting }}
            onConfirm={() => deleteOrg(record.id)}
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
    <Card data-testid="organizations-page">
      <Flex justify="space-between" align="center" style={{ marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {tOrg("Title")}
        </Typography.Title>
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={openCreate}
          data-testid="organizations-create-button"
        >
          {tOrg("CreateOrganization")}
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

      <Table<OrganizationMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={organizations}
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
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onSubmit={handleSubmit}
      />
    </Card>
  );
}
