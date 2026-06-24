"use client";

import { LockOutlined, UserOutlined } from "@ant-design/icons";
import { create } from "@bufbuild/protobuf";
import { AuthQuery, UserMessageSchema } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useRef } from "react";

import { isAuthenticated, setSessionExpires, setToken, setTokenExpires } from "@/lib/auth";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { Link, useRouter } from "@/navigation";

export const dynamic = "force-dynamic";

const { Title, Text } = Typography;

interface LoginValues {
  username: string;
  password: string;
}

function isInternalPath(path: string | null): path is string {
  return !!path && path.startsWith("/") && !path.startsWith("//");
}

/**
 * isExternalHttpUrl guards the SSO code hand-off: only absolute http(s) URLs are
 * honored as a callback target for the `?code=` redirect. Anything else falls
 * back to a normal local login.
 */
function isExternalHttpUrl(value: string | null): value is string {
  if (!value) return false;
  try {
    const u = new URL(value);
    return u.protocol === "http:" || u.protocol === "https:";
  } catch {
    return false;
  }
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

  // SSO code hand-off: an external app sent the user here, identified by an
  // absolute http(s) callbackUrl (iam-web's own redirects always use a relative
  // path or none). We mint a one-time `code` via Login and redirect back to the
  // external URL with `?code=`, rather than starting a local DirectLogin session.
  const useCodeFlow = isExternalHttpUrl(callbackUrl);

  useEffect(() => {
    if (!isAuthenticated()) return;
    // In the code flow the user must explicitly log in to mint a fresh code, so
    // don't auto-bounce an already-authenticated tab to the dashboard.
    if (useCodeFlow) return;
    const dest = isInternalPath(callbackUrl) ? callbackUrl : "/dashboard";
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
      setUserInfo(
        create(UserMessageSchema, {
          id: res.id,
          name: res.name,
          email: res.email,
          role: res.role,
          changePassRequired: res.changePassRequired,
        }),
      );
      const dest = isInternalPath(callbackUrl) ? callbackUrl : "/dashboard";
      router.replace(dest);
    },
    onError: onLoginError,
  });

  // SSO code flow: Login returns a one-time code (no local session); hand it
  // back to the external app by appending ?code= to its callback URL.
  const loginCodeMutation = useMutation(AuthQuery.login, {
    onSuccess: (res) => {
      if (!isExternalHttpUrl(callbackUrl)) {
        router.replace("/dashboard");
        return;
      }
      const url = new URL(callbackUrl);
      url.searchParams.set("code", res.code);
      window.location.href = url.toString();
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
          disabled={isPending}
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
              loading={isPending}
            >
              {t("Common.Login")}
            </Button>
          </Form.Item>
        </Form>

        <div
          style={{ display: "flex", justifyContent: "space-between" }}
        >
          <Link href="/forgot-password">
            {t("Auth.ForgotPassword")}
          </Link>
          <Link href="/resend">
            {t("Auth.ResendVerification")}
          </Link>
        </div>
      </Space>
    </Spin>
  );
}
