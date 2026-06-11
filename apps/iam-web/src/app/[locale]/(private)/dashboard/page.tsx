"use client";

import {
  OrganizationQuery,
  UserQuery,
  type UserMessage,
} from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import {
  Card,
  Col,
  Result,
  Row,
  Skeleton,
  Statistic,
  Table,
  Tag,
} from "antd";
import {
  ApartmentOutlined,
  TeamOutlined,
  UserOutlined,
} from "@ant-design/icons";
import type { ColumnsType } from "antd/es/table";
import { useEffect } from "react";
import { useTranslations } from "next-intl";

import { useCommon } from "@/lib/context";

const RECENT_USERS_LIMIT = 5;

export default function DashboardPage() {
  const t = useTranslations("Dashboard");
  const tNav = useTranslations("Nav");
  const tCommon = useTranslations("Common");
  const { setBreadcrumbs, setSelectedMenu } = useCommon();

  useEffect(() => {
    setSelectedMenu("/dashboard");
    setBreadcrumbs([{ title: tNav("Dashboard") }]);
  }, [setBreadcrumbs, setSelectedMenu, tNav]);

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
      <Result
        status="error"
        title={tCommon("Error")}
        subTitle={(usersCount.error ?? orgsCount.error)?.message}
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
          <Tag color="red">{tCommon("Inactive")}</Tag>
        ) : user.activated ? (
          <Tag color="green">{tCommon("Active")}</Tag>
        ) : (
          <Tag color="orange">{t("Pending")}</Tag>
        ),
    },
  ];

  return (
    <div>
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
        />
      </Card>
    </div>
  );
}
