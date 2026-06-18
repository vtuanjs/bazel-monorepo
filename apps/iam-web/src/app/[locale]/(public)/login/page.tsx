"use client";

import { LockOutlined, UserOutlined } from "@ant-design/icons";
import { AuthQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useRef } from "react";

import { connectMessage } from "@/lib/connect-error";
import { Link, useRouter } from "@/navigation";

export const dynamic = "force-dynamic";

const { Title, Text } = Typography;

interface LoginValues {
  username: string;
  password: string;
}

export default function LoginPage() {
  // useSearchParams requires a Suspense boundary to avoid a CSR bailout at build.
  return (
    <Suspense fallback={<Spin />}>
      <LoginForm />
    </Suspense>
  );
}

function LoginForm() {
  const t = useTranslations();
  const router = useRouter();
  const { message } = App.useApp();
  const [form] = Form.useForm<LoginValues>();
  const searchParams = useSearchParams();

  const authUrl = searchParams.get("authUrl") ?? "";
  const callbackUrl = searchParams.get("callbackUrl") ?? "";
  const reason = searchParams.get("reason");

  const shownExpired = useRef(false);
  useEffect(() => {
    if (reason === "session-expired" && !shownExpired.current) {
      shownExpired.current = true;
      message.warning(t("Auth.SessionExpired"));
    }
  }, [reason, message, t]);

  const loginMutation = useMutation(AuthQuery.login, {
    onSuccess: (res) => {
      const params = new URLSearchParams({ code: res.code });
      if (authUrl) params.set("authUrl", authUrl);
      if (callbackUrl) params.set("callbackUrl", callbackUrl);
      router.replace(`/token?${params.toString()}`);
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Auth.LoginFailed")));
    },
  });

  const handleSubmit = useCallback(
    (values: LoginValues) => {
      loginMutation.mutate({
        username: values.username.trim(),
        password: values.password,
      });
    },
    [loginMutation],
  );

  // Carry SSO hand-off params across to the forgot-password / resend links.
  const withParams = (path: string): string => {
    const params = new URLSearchParams();
    if (authUrl) params.set("authUrl", authUrl);
    if (callbackUrl) params.set("callbackUrl", callbackUrl);
    const qs = params.toString();
    return qs ? `${path}?${qs}` : path;
  };

  return (
    <Spin spinning={loginMutation.isPending}>
      <Space direction="vertical" size="large" style={{ width: "100%" }}>
        <div style={{ textAlign: "center" }}>
          <Title level={3} style={{ marginBottom: 4 }}>
            {t("Auth.WelcomeBack")}
          </Title>
          <Text type="secondary">{t("Auth.SignInToContinue")}</Text>
        </div>

        <Form
          form={form}
          layout="vertical"
          requiredMark={false}
          onFinish={handleSubmit}
          disabled={loginMutation.isPending}
        >
          <Form.Item
            label={t("Common.Username")}
            name="username"
            rules={[{ required: true, message: t("Auth.UsernameRequired") }]}
          >
            <Input
              size="large"
              autoComplete="username"
              prefix={<UserOutlined />}
              placeholder={t("Common.Username")}
            />
          </Form.Item>

          <Form.Item
            label={t("Common.Password")}
            name="password"
            rules={[{ required: true, message: t("Auth.PasswordRequired") }]}
          >
            <Input.Password
              size="large"
              autoComplete="current-password"
              prefix={<LockOutlined />}
              placeholder={t("Common.Password")}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={loginMutation.isPending}
            >
              {t("Common.Login")}
            </Button>
          </Form.Item>
        </Form>

        <div
          style={{ display: "flex", justifyContent: "space-between" }}
        >
          <Link href={withParams("/forgot-password")}>
            {t("Auth.ForgotPassword")}
          </Link>
          <Link href={withParams("/resend")}>
            {t("Auth.ResendVerification")}
          </Link>
        </div>
      </Space>
    </Spin>
  );
}
