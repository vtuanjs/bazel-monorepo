"use client";

import { LockOutlined, UserOutlined } from "@ant-design/icons";
import { AuthQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useRef } from "react";

import {
  isAuthenticated,
  setSessionExpires,
  setToken,
  setTokenExpires,
} from "@/lib/auth";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { useRouter } from "@/navigation";

export const dynamic = "force-dynamic";

const { Title, Text } = Typography;

interface LoginValues {
  username: string;
  password: string;
}

function isInternalPath(path: string | null): path is string {
  return !!path && path.startsWith("/") && !path.startsWith("//");
}

export default function LoginPage() {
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
  const { setUserInfo } = useCommon();
  const [form] = Form.useForm<LoginValues>();
  const searchParams = useSearchParams();

  const callbackUrl = searchParams.get("callbackUrl");
  const reason = searchParams.get("reason");

  useEffect(() => {
    if (!isAuthenticated()) return;
    const dest = isInternalPath(callbackUrl) ? callbackUrl : "/dashboard";
    router.replace(dest);
  }, [callbackUrl, router]);

  const shownExpired = useRef(false);
  useEffect(() => {
    if (reason === "session-expired" && !shownExpired.current) {
      shownExpired.current = true;
      message.warning(t("Auth.SessionExpired"));
    }
  }, [reason, message, t]);

  const loginMutation = useMutation(AuthQuery.directLogin, {
    onSuccess: (res) => {
      setToken(res.token);
      setTokenExpires(res.expired);
      setSessionExpires(res.refreshTokenExpired);
      setUserInfo({
        id: res.id,
        name: res.name,
        email: res.email,
      });
      // After login, check if there's a pre-selected org (from callbackUrl) or
      // navigate to org-select so the user picks a workspace.
      const dest = isInternalPath(callbackUrl) ? callbackUrl : "/dashboard";
      router.replace(dest);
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
              data-testid="login-username-input"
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
              data-testid="login-password-input"
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={loginMutation.isPending}
              data-testid="login-submit-btn"
            >
              {t("Common.Login")}
            </Button>
          </Form.Item>
        </Form>
      </Space>
    </Spin>
  );
}
