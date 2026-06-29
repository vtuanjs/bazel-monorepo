"use client";

import { Button } from "antd";
import type { TableProps } from "antd";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { StatusTag } from "@vtuanjsorg/ui";

import { formatTimestamp } from "@/utils/format";
import type { AppTranslations } from "@/lib/i18n-types";
import { dynamicTestIds } from "@/testIds";

interface BuildColumnsArgs {
  t: AppTranslations;
  onView: (id: string) => void;
}

export function buildUserColumns({
  t,
  onView,
}: BuildColumnsArgs): TableProps<UserMessage>["columns"] {
  return [
    {
      title: t("Common.Name"),
      dataIndex: "name",
      key: "name",
      render: (_value, record) => {
        const displayName =
          record.name ||
          [record.firstName, record.lastName].filter(Boolean).join(" ") ||
          "-";
        return (
          <Button data-testid={dynamicTestIds.userViewBtn(record.id)} type="link" style={{ padding: 0 }} onClick={() => onView(record.id)}>
            {displayName}
          </Button>
        );
      },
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
  ];
}
