"use client";

import {
  OrganizationQuery,
  UserQuery,
  type UserMessage,
} from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import { Card, Col, Row, Skeleton, Statistic, Table } from "antd";
import {
  ApartmentOutlined,
  TeamOutlined,
  UserOutlined,
} from "@ant-design/icons";
import type { ColumnsType } from "antd/es/table";
import { ErrorResult, StatusTag } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";

import { usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";

const RECENT_USERS_LIMIT = 5;

export default function DashboardPage() {
  const t = useTranslations("Dashboard");
  const tNav = useTranslations("Nav");
  const tCommon = useTranslations("Common");

  usePageMeta("dashboard", [{ title: tNav("Dashboard") }]);

  // Total users — ask for a single row and read the pagination total when the
  // backend provides it, otherwise fall back to the returned slice length.
  const usersCount = useQuery(UserQuery.listUsers, {
    pagination: { skip: 0, limit: 1 },
  });

  // Total organizations — same trick.
  const orgsCount = useQuery(OrganizationQuery.listOrganizations, {
    pagination: { skip: 0, limit: 1 },
  });

  // A small, recent-users preview table.
  const recentUsers = useQuery(UserQuery.listUsers, {
    pagination: { skip: 0, limit: RECENT_USERS_LIMIT },
  });

  const totalUsers =
    usersCount.data?.pagination?.total ?? usersCount.data?.users.length ?? 0;
  const totalOrgs =
    orgsCount.data?.pagination?.total ??
    orgsCount.data?.organizations.length ??
    0;

  const hasError = usersCount.error || orgsCount.error;
  if (hasError) {
    return (
      <ErrorResult
        error={usersCount.error ?? orgsCount.error}
        title={tCommon("Error")}
      />
    );
  }

  const columns: ColumnsType<UserMessage> = [
    {
      title: tCommon("Name"),
      dataIndex: "name",
      key: "name",
      render: (_: string, user) => user.name || user.email || user.id,
    },
    {
      title: tCommon("Email"),
      dataIndex: "email",
      key: "email",
    },
    {
      title: tCommon("Status"),
      key: "status",
      render: (_: unknown, user) =>
        user.locked ? (
          <StatusTag tone="error">{tCommon("Inactive")}</StatusTag>
        ) : user.activated ? (
          <StatusTag tone="success">{tCommon("Active")}</StatusTag>
        ) : (
          <StatusTag tone="warning">{t("Pending")}</StatusTag>
        ),
    },
  ];

  return (
    <div data-testid={testIds.dashboardPage}>
      <h1 style={{ marginBottom: 24 }}>{t("Title")}</h1>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} md={8}>
          <Card>
            {usersCount.isLoading ? (
              <Skeleton active paragraph={{ rows: 1 }} />
            ) : (
              <Statistic
                title={t("TotalUsers")}
                value={totalUsers}
                prefix={<UserOutlined />}
              />
            )}
          </Card>
        </Col>

        <Col xs={24} sm={12} md={8}>
          <Card>
            {orgsCount.isLoading ? (
              <Skeleton active paragraph={{ rows: 1 }} />
            ) : (
              <Statistic
                title={t("TotalOrganizations")}
                value={totalOrgs}
                prefix={<ApartmentOutlined />}
              />
            )}
          </Card>
        </Col>

        <Col xs={24} sm={12} md={8}>
          <Card>
            {recentUsers.isLoading ? (
              <Skeleton active paragraph={{ rows: 1 }} />
            ) : (
              <Statistic
                title={t("RecentSignups")}
                value={recentUsers.data?.users.length ?? 0}
                prefix={<TeamOutlined />}
              />
            )}
          </Card>
        </Col>
      </Row>

      <Card title={t("RecentUsers")} style={{ marginTop: 24 }}>
        <Table<UserMessage>
          rowKey="id"
          size="middle"
          columns={columns}
          dataSource={recentUsers.data?.users ?? []}
          loading={recentUsers.isLoading}
          pagination={false}
          data-testid={testIds.dashboardRecentUsersTable}
        />
      </Card>
    </div>
  );
}
