"use client";

import { Alert, Descriptions, Drawer, Spin, Tag } from "antd";
import { skipToken, useQuery } from "@connectrpc/connect-query";
import { UserQuery } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";

import { formatTimestamp } from "../_logic/format";

interface UserDetailDrawerProps {
  userId: string | null;
  open: boolean;
  onClose: () => void;
}

/**
 * UserDetailDrawer fetches a single user via UserQuery.getUser and shows its
 * full profile. The query is skipped (skipToken) until a userId is present so
 * it never fires with an empty id.
 */
export function UserDetailDrawer({ userId, open, onClose }: UserDetailDrawerProps) {
  const t = useTranslations();

  const { data, isLoading, error } = useQuery(
    UserQuery.getUser,
    userId ? { id: userId } : skipToken,
  );

  const user = data?.user;

  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={t("Users.UserDetail")}
      width={520}
      destroyOnClose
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
