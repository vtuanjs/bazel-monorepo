"use client";

import { PlusOutlined, ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Form,
  Input,
  Select,
  Space,
  Table,
} from "antd";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";
import { useEffect } from "react";

import { useCommon } from "@/lib/context";

import { useUsers } from "./_logic/useUsers";
import type { TriState } from "./_logic/useUsers";
import { RegisterUserModal } from "./_ui/RegisterUserModal";
import { UserDetailDrawer } from "./_ui/UserDetailDrawer";

export default function UsersPage() {
  const t = useTranslations();
  const { setSelectedMenu, setBreadcrumbs } = useCommon();

  const {
    users,
    total,
    isLoading,
    isFetching,
    error,
    columns,
    page,
    pageSize,
    onTableChange,
    filterForm,
    setFilterForm,
    applyFilter,
    resetFilter,
    detailUserId,
    closeDetail,
    registerOpen,
    openRegister,
    closeRegister,
    invalidateList,
  } = useUsers();

  useEffect(() => {
    setSelectedMenu("users");
    setBreadcrumbs([{ title: t("Nav.Users") }]);
  }, [setSelectedMenu, setBreadcrumbs, t]);

  const triStateOptions: { value: TriState; label: string }[] = [
    { value: "any", label: t("Users.Any") },
    { value: "true", label: t("Common.Yes") },
    { value: "false", label: t("Common.No") },
  ];

  return (
    <>
      <Card
        data-testid="users-page"
        title={t("Nav.Users")}
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={openRegister}
            data-testid="users-register-button"
          >
            {t("Users.RegisterUser")}
          </Button>
        }
      >
        <Form
          layout="inline"
          style={{ marginBottom: 16, rowGap: 8, flexWrap: "wrap" }}
          onFinish={applyFilter}
        >
          <Form.Item label={t("Users.Role")}>
            <Input
              allowClear
              placeholder={t("Users.RolePlaceholder")}
              value={filterForm.role}
              onChange={(e) =>
                setFilterForm({ ...filterForm, role: e.target.value })
              }
              style={{ width: 180 }}
            />
          </Form.Item>
          <Form.Item label={t("Users.Activated")}>
            <Select<TriState>
              value={filterForm.activated}
              onChange={(value) =>
                setFilterForm({ ...filterForm, activated: value })
              }
              options={triStateOptions}
              style={{ width: 120 }}
            />
          </Form.Item>
          <Form.Item label={t("Users.Locked")}>
            <Select<TriState>
              value={filterForm.locked}
              onChange={(value) => setFilterForm({ ...filterForm, locked: value })}
              options={triStateOptions}
              style={{ width: 120 }}
            />
          </Form.Item>
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" icon={<SearchOutlined />}>
                {t("Common.Search")}
              </Button>
              <Button onClick={resetFilter}>{t("Common.Cancel")}</Button>
              <Button icon={<ReloadOutlined />} onClick={() => invalidateList()} />
            </Space>
          </Form.Item>
        </Form>

        {error ? (
          <Alert
            type="error"
            showIcon
            message={t("Common.Error")}
            description={error.message}
            style={{ marginBottom: 16 }}
          />
        ) : null}

        <Table<UserMessage>
          rowKey="id"
          columns={columns}
          dataSource={users}
          loading={isLoading || isFetching}
          onChange={onTableChange}
          scroll={{ x: "max-content" }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (count) => `${count} ${t("Users.UsersUnit")}`,
          }}
        />
      </Card>

      <RegisterUserModal
        open={registerOpen}
        onClose={closeRegister}
        onSuccess={invalidateList}
      />

      <UserDetailDrawer
        userId={detailUserId}
        open={detailUserId !== null}
        onClose={closeDetail}
      />
    </>
  );
}
