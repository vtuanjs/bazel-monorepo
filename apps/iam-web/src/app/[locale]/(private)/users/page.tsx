"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { Button, Form, Input, Select } from "antd";
import { useTranslations } from "next-intl";

import { FilterForm, PageCard, BaseTable } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";

import { useUsers } from "./_logic/useUsers";
import type { TriState } from "./_logic/useUsers";
import { RegisterUserModal } from "./_ui/RegisterUserModal";
import { UserDetailDrawer } from "./_ui/UserDetailDrawer";

export default function UsersPage() {
  const t = useTranslations();

  const {
    users,
    pendingIds,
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
    handleActivate,
    handleBlock,
    handleUnlock,
    actionPending,
    registerOpen,
    openRegister,
    closeRegister,
    invalidateList,
  } = useUsers();

  usePageMeta("users", [{ title: t("Nav.Users") }]);

  const triStateOptions: { value: TriState; label: string }[] = [
    { value: "any", label: t("Users.Any") },
    { value: "true", label: t("Common.Yes") },
    { value: "false", label: t("Common.No") },
  ];

  return (
    <>
      <PageCard
        data-testid={testIds.usersPage}
        title={t("Nav.Users")}
        action={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={openRegister}
            data-testid={testIds.usersRegisterButton}
          >
            {t("Users.RegisterUser")}
          </Button>
        }
      >
        <FilterForm onFinish={applyFilter} onReset={resetFilter} onReload={() => invalidateList()}>
          <Form.Item label={t("Users.Role")}>
            <Input
              allowClear
              placeholder={t("Users.RolePlaceholder")}
              value={filterForm.role}
              onChange={(e) => setFilterForm({ ...filterForm, role: e.target.value })}
              style={{ width: 180 }}
            />
          </Form.Item>
          <Form.Item label={t("Users.Activated")}>
            <Select<TriState>
              value={filterForm.activated}
              onChange={(value) => setFilterForm({ ...filterForm, activated: value })}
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
        </FilterForm>

        <BaseTable<UserMessage>
          rowKey="id"
          error={error}
          columns={columns}
          dataSource={users}
          rowClassName={freshRowClassName(pendingIds)}
          loading={isLoading || isFetching}
          onChange={onTableChange}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (count) => `${count} ${t("Users.UsersUnit")}`,
          }}
        />
      </PageCard>

      <RegisterUserModal
        open={registerOpen}
        onClose={closeRegister}
        onSuccess={invalidateList}
      />

      <UserDetailDrawer
        userId={detailUserId}
        open={detailUserId !== null}
        onClose={closeDetail}
        actionPending={actionPending}
        onActivate={handleActivate}
        onBlock={handleBlock}
        onUnlock={handleUnlock}
      />
    </>
  );
}
