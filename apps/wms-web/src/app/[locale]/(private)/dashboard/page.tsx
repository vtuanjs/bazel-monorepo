"use client";

import { Card, Descriptions, Tag, Typography } from "antd";
import { useTranslations } from "next-intl";

import { useCommon } from "@/lib/context";

export default function DashboardPage() {
  const t = useTranslations("Wms");
  const { currentUser } = useCommon();
  const user = currentUser?.user;
  const org = currentUser?.org;
  const roles = currentUser?.orgRoles ?? [];

  return (
    <div data-testid="dashboard-page" style={{ padding: 24 }}>
      <Typography.Title level={3}>
        {t("Welcome", { name: user?.name || user?.email || "" })}
      </Typography.Title>

      <Card title={t("CurrentSession")} style={{ maxWidth: 640 }}>
        <Descriptions column={1} bordered size="small">
          <Descriptions.Item label={t("Name")}>
            {user?.name || "-"}
          </Descriptions.Item>
          <Descriptions.Item label={t("Email")}>
            {user?.email || "-"}
          </Descriptions.Item>
          <Descriptions.Item label={t("Organization")}>
            {org?.name || "-"}
          </Descriptions.Item>
          <Descriptions.Item label={t("Roles")}>
            {roles.length > 0
              ? roles.map((role) => <Tag key={role.id}>{role.name}</Tag>)
              : "-"}
          </Descriptions.Item>
        </Descriptions>
      </Card>
    </div>
  );
}
