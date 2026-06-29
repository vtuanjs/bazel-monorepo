"use client";

import { LockOutlined, UserOutlined } from "@ant-design/icons";
import { create } from "@bufbuild/protobuf";
import { AuthQuery, UserMessageSchema } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useRef } from "react";

import { queryParams, routes } from "@/config";
import { isAuthenticated, setSessionExpires, setToken, setTokenExpires } from "@/lib/auth";
import { buildCodeRedirect, isAllowedCallbackUrl, isInternalPath } from "@/lib/callback-url";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { Link, useRouter } from "@/navigation";
import { testIds } from "@/testIds";

export const dynamic = "force-dynamic";

const { Title, Text } = Typography;

interface LoginValues {
  username: string;
  password: string;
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
  const { setCurrentUser } = useCommon();
  const [form] = Form.useForm<LoginValues>();
  const searchParams = useSearchParams();

  const callbackUrl = searchParams.get(queryParams.callbackUrl);
  const reason = searchParams.get(queryParams.reason);

  // SSO code hand-off: an external app sent the user here, identified by an
  // allowlisted absolute http(s) callbackUrl (iam-web's own redirects always use
  // a relative path or none). We mint a one-time `code` via Login and redirect
  // back to that URL with `?code=`, rather than starting a local DirectLogin.
  const useCodeFlow = isAllowedCallbackUrl(callbackUrl);

  useEffect(() => {
    if (!isAuthenticated()) return;
    // In the code flow the user must explicitly log in to mint a fresh code, so
    // don't auto-bounce an already-authenticated tab to the dashboard.
    if (useCodeFlow) return;
    const dest = isInternalPath(callbackUrl) ? callbackUrl : routes.dashboard;
    router.replace(dest);
  }, [callbackUrl, router, useCodeFlow]);

  const shownExpired = useRef(false);
  useEffect(() => {
    if (reason === "session-expired" && !shownExpired.current) {
      shownExpired.current = true;
      message.warning(t("Auth.SessionExpired"));
    }
  }, [reason, message, t]);

  const onLoginError = useCallback(
    (err: unknown) => {
      message.error(connectMessage(err, t("Auth.LoginFailed")));
    },
    [message, t],
  );

  const directLoginMutation = useMutation(AuthQuery.directLogin, {
    onSuccess: (res) => {
      setToken(res.token);
      setTokenExpires(res.expired);
      // The refresh token itself arrives as an HttpOnly cookie; we only track
      // its expiry to keep the route guard alive across reloads.
      setSessionExpires(res.refreshTokenExpired);
      setCurrentUser(
        create(UserMessageSchema, {
          id: res.id,
          name: res.name,
          email: res.email,
          role: res.role,
          changePassRequired: res.changePassRequired,
        }),
      );
      const dest = isInternalPath(callbackUrl) ? callbackUrl : routes.dashboard;
      router.replace(dest);
    },
    onError: onLoginError,
  });

  // SSO code flow: Login returns a one-time code (no local session); hand it
  // back to the external app by appending ?code= to its callback URL.
  const loginCodeMutation = useMutation(AuthQuery.login, {
    onSuccess: (res) => {
      if (!isAllowedCallbackUrl(callbackUrl)) {
        router.replace(routes.dashboard);
        return;
      }
      window.location.href = buildCodeRedirect(callbackUrl, res.code);
    },
    onError: onLoginError,
  });

  const isPending = directLoginMutation.isPending || loginCodeMutation.isPending;

  const handleSubmit = useCallback(
    (values: LoginValues) => {
      const input = {
        username: values.username.trim(),
        password: values.password,
      };
      if (useCodeFlow) {
        loginCodeMutation.mutate(input);
      } else {
        directLoginMutation.mutate(input);
      }
    },
    [useCodeFlow, loginCodeMutation, directLoginMutation],
  );

  return (
    <Spin spinning={isPending}>
      <Space direction="vertical" size="large" style={{ width: "100%" }} data-testid={testIds.loginCard}>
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
          disabled={isPending}
          data-testid={testIds.loginForm}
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
              data-testid={testIds.usernameField}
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
              data-testid={testIds.passwordField}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={isPending}
              data-testid={testIds.loginButton}
            >
              {t("Common.Login")}
            </Button>
          </Form.Item>
        </Form>

        <div
          style={{ display: "flex", justifyContent: "space-between" }}
        >
          <Link href={routes.forgotPassword} data-testid={testIds.forgotPasswordLink}>
            {t("Auth.ForgotPassword")}
          </Link>
          <Link href={routes.resend} data-testid={testIds.resendLink}>
            {t("Auth.ResendVerification")}
          </Link>
        </div>
      </Space>
    </Spin>
  );
}
