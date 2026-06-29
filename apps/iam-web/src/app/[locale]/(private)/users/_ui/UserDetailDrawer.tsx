"use client";

import { CheckCircleOutlined, StopOutlined, UnlockOutlined } from "@ant-design/icons";
import { Alert, Descriptions, Drawer, Space, Spin, Tag } from "antd";
import { skipToken, useQuery } from "@connectrpc/connect-query";
import { UserQuery } from "@vtuanjsorg/api-client";
import { ConfirmButton } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";

import { formatTimestamp } from "@/utils/format";
import { testIds } from "@/testIds";

interface UserDetailDrawerProps {
  userId: string | null;
  open: boolean;
  onClose: () => void;
  actionPending: boolean;
  onActivate: (id: string) => void;
  onBlock: (id: string) => void;
  onUnlock: (id: string) => void;
}

export function UserDetailDrawer({
  userId,
  open,
  onClose,
  actionPending,
  onActivate,
  onBlock,
  onUnlock,
}: UserDetailDrawerProps) {
  const t = useTranslations();

  const { data, isLoading, error } = useQuery(
    UserQuery.getUser,
    userId ? { id: userId } : skipToken,
  );

  const user = data?.user;

  const footer = user ? (
    <Space>
      {!user.activated ? (
        <ConfirmButton
          type="primary"
          ghost
          icon={<CheckCircleOutlined />}
          disabled={actionPending}
          confirmTitle={t("Users.ActivateConfirm")}
          okText={t("Common.Yes")}
          cancelText={t("Common.No")}
          onConfirm={() => { onActivate(user.id); onClose(); }}
          data-testid={testIds.userActivateBtn}
        >
          {t("Users.Activate")}
        </ConfirmButton>
      ) : null}
      {user.activated && !user.locked ? (
        <ConfirmButton
          danger
          icon={<StopOutlined />}
          disabled={actionPending}
          confirmTitle={t("Users.BlockConfirm")}
          okText={t("Common.Yes")}
          cancelText={t("Common.No")}
          onConfirm={() => { onBlock(user.id); onClose(); }}
          data-testid={testIds.userBlockBtn}
        >
          {t("Users.Block")}
        </ConfirmButton>
      ) : null}
      {user.locked ? (
        <ConfirmButton
          icon={<UnlockOutlined />}
          disabled={actionPending}
          confirmTitle={t("Users.UnlockConfirm")}
          okText={t("Common.Yes")}
          cancelText={t("Common.No")}
          onConfirm={() => { onUnlock(user.id); onClose(); }}
          data-testid={testIds.userUnlockBtn}
        >
          {t("Users.Unlock")}
        </ConfirmButton>
      ) : null}
    </Space>
  ) : null;

  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={t("Users.UserDetail")}
      width={520}
      destroyOnHidden
      footer={footer}
      data-testid={testIds.userDetailDrawer}
    >
      {isLoading ? (
        <div style={{ textAlign: "center", padding: 48 }}>
          <Spin />
        </div>
      ) : error ? (
        <Alert type="error" showIcon message={t("Common.Error")} description={error.message} />
      ) : user ? (
        <Descriptions column={1} bordered size="small">
          <Descriptions.Item label="ID">{user.id}</Descriptions.Item>
          <Descriptions.Item label={t("Common.Name")}>{user.name || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Common.Email")}>{user.email}</Descriptions.Item>
          <Descriptions.Item label={t("Users.Role")}>{user.role || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Users.Salutation")}>{user.salutation || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Users.FirstName")}>{user.firstName || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Users.LastName")}>{user.lastName || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Users.Activated")}>
            <Tag color={user.activated ? "green" : "default"}>
              {user.activated ? t("Common.Active") : t("Common.Inactive")}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label={t("Users.Locked")}>
            <Tag color={user.locked ? "red" : "green"}>
              {user.locked ? t("Users.LockedYes") : t("Users.LockedNo")}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label={t("Users.ChangePassRequired")}>
            {user.changePassRequired ? t("Common.Yes") : t("Common.No")}
          </Descriptions.Item>
          <Descriptions.Item label={t("Users.LastLogin")}>{user.lastLogin || "-"}</Descriptions.Item>
          <Descriptions.Item label={t("Users.CreatedAt")}>
            {formatTimestamp(user.createdAt)}
          </Descriptions.Item>
          <Descriptions.Item label={t("Users.UpdatedAt")}>
            {formatTimestamp(user.updatedAt)}
          </Descriptions.Item>
        </Descriptions>
      ) : null}
    </Drawer>
  );
}
