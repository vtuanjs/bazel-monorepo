"use client";

import { CheckCircleOutlined, EyeOutlined, StopOutlined, UnlockOutlined } from "@ant-design/icons";
import { Button, Space } from "antd";
import type { TableProps } from "antd";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { ConfirmButton, StatusTag } from "@vtuanjsorg/ui";

import { formatTimestamp } from "@/utils/format";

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
        <StatusTag tone={activated ? "success" : "default"}>
          {activated ? t("Common.Active") : t("Common.Inactive")}
        </StatusTag>
      ),
    },
    {
      title: t("Users.Locked"),
      dataIndex: "locked",
      key: "locked",
      align: "center",
      render: (locked: boolean) => (
        <StatusTag tone={locked ? "error" : "success"}>
          {locked ? t("Users.LockedYes") : t("Users.LockedNo")}
        </StatusTag>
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
            <ConfirmButton
              size="small"
              type="primary"
              ghost
              icon={<CheckCircleOutlined />}
              disabled={actionPending}
              confirmTitle={t("Users.ActivateConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              onConfirm={() => onActivate(record.id)}
            >
              {t("Users.Activate")}
            </ConfirmButton>
          ) : null}
          {record.activated && !record.locked ? (
            <ConfirmButton
              size="small"
              danger
              icon={<StopOutlined />}
              disabled={actionPending}
              confirmTitle={t("Users.BlockConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              onConfirm={() => onBlock(record.id)}
            >
              {t("Users.Block")}
            </ConfirmButton>
          ) : null}
          {record.locked ? (
            <ConfirmButton
              size="small"
              icon={<UnlockOutlined />}
              disabled={actionPending}
              confirmTitle={t("Users.UnlockConfirm")}
              okText={t("Common.Yes")}
              cancelText={t("Common.No")}
              onConfirm={() => onUnlock(record.id)}
            >
              {t("Users.Unlock")}
            </ConfirmButton>
          ) : null}
        </Space>
      ),
    },
  ];
}
