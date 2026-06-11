"use client";

import { CheckCircleOutlined, EyeOutlined, StopOutlined, UnlockOutlined } from "@ant-design/icons";
import { Button, Popconfirm, Space, Tag } from "antd";
import type { TableProps } from "antd";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import type { UserMessage } from "@vtuanjsorg/api-client";

import { formatTimestamp } from "../_logic/format";

interface BuildColumnsArgs {
  // Method-signature form so a narrower-keyed next-intl translator is assignable.
  t(key: string): string;
  actionPending: boolean;
  onActivate: (id: string) => void;
  onBlock: (id: string) => void;
  onUnlock: (id: string) => void;
  onView: (id: string) => void;
}

/**
 * buildUserColumns produces the AntD Table columns for the users list.
 * Lifecycle actions are rendered conditionally on the row state:
 * - Activate: shown while the user is not yet activated.
 * - Block: shown for an activated, unlocked user.
 * - Unlock: shown while the user is locked.
 * Each destructive/lifecycle action is gated behind a Popconfirm.
 */
export function buildUserColumns({
  t,
  actionPending,
  onActivate,
  onBlock,
  onUnlock,
  onView,
}: BuildColumnsArgs): TableProps<UserMessage>["columns"] {
  return [
    {
      title: t("Common.Name"),
      dataIndex: "name",
      key: "name",
      render: (_value, record) =>
        record.name ||
        [record.firstName, record.lastName].filter(Boolean).join(" ") ||
        "-",
    },
    {
      title: t("Common.Email"),
      dataIndex: "email",
      key: "email",
    },
    {
      title: t("Users.Role"),
      dataIndex: "role",
      key: "role",
      render: (value: string) => value || "-",
    },
    {
      title: t("Users.Activated"),
      dataIndex: "activated",
      key: "activated",
      align: "center",
      render: (activated: boolean) => (
        <Tag color={activated ? "green" : "default"}>
          {activated ? t("Common.Active") : t("Common.Inactive")}
        </Tag>
      ),
    },
    {
      title: t("Users.Locked"),
      dataIndex: "locked",
      key: "locked",
      align: "center",
      render: (locked: boolean) => (
        <Tag color={locked ? "red" : "green"}>
          {locked ? t("Users.LockedYes") : t("Users.LockedNo")}
        </Tag>
      ),
    },
    {
      title: t("Users.CreatedAt"),
      dataIndex: "createdAt",
      key: "createdAt",
      render: (ts: Timestamp | undefined) => formatTimestamp(ts),
    },
    {
      title: t("Common.Actions"),
      key: "actions",
      align: "center",
      width: 360,
      fixed: "right",
      render: (_value, record) => (
        <Space size="small">
          <Button size="small" icon={<EyeOutlined />} onClick={() => onView(record.id)}>
            {t("Common.View")}
          </Button>
          {!record.activated ? (
            <Popconfirm
              title={t("Users.ActivateConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              onConfirm={() => onActivate(record.id)}
            >
              <Button
                size="small"
                type="primary"
                ghost
                icon={<CheckCircleOutlined />}
                disabled={actionPending}
              >
                {t("Users.Activate")}
              </Button>
            </Popconfirm>
          ) : null}
          {record.activated && !record.locked ? (
            <Popconfirm
              title={t("Users.BlockConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              okButtonProps={{ danger: true }}
              onConfirm={() => onBlock(record.id)}
            >
              <Button size="small" danger icon={<StopOutlined />} disabled={actionPending}>
                {t("Users.Block")}
              </Button>
            </Popconfirm>
          ) : null}
          {record.locked ? (
            <Popconfirm
              title={t("Users.UnlockConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              onConfirm={() => onUnlock(record.id)}
            >
              <Button size="small" icon={<UnlockOutlined />} disabled={actionPending}>
                {t("Users.Unlock")}
              </Button>
            </Popconfirm>
          ) : null}
        </Space>
      ),
    },
  ];
}
