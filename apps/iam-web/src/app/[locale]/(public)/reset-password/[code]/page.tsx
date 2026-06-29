"use client";

import { LockOutlined } from "@ant-design/icons";
import { UserQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useParams } from "next/navigation";

import { connectMessage } from "@/lib/connect-error";
import { useRouter } from "@/navigation";
import { testIds } from "@/testIds";

const { Title, Text } = Typography;

interface ResetValues {
  newPassword: string;
  confirmPassword: string;
}

export default function ResetPasswordPage() {
  const t = useTranslations();
  const router = useRouter();
  const { message } = App.useApp();
  const [form] = Form.useForm<ResetValues>();

  const params = useParams<{ code: string }>();
  const code = decodeURIComponent(params?.code ?? "");

  const resetMutation = useMutation(UserQuery.resetPassword, {
    onSuccess: () => {
      message.success(t("Auth.PasswordResetSuccess"));
      router.replace("/success");
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Common.Error")));
    },
  });

  const handleSubmit = (values: ResetValues) => {
    if (!code) {
      message.error(t("Auth.InvalidResetLink"));
      return;
    }
    resetMutation.mutate({ code, newPassword: values.newPassword });
  };

  return (
    <Spin spinning={resetMutation.isPending}>
      <Space direction="vertical" size="large" style={{ width: "100%" }} data-testid={testIds.resetPasswordPage}>
        <div style={{ textAlign: "center" }}>
          <Title level={3} style={{ marginBottom: 4 }}>
            {t("Auth.ResetPassword")}
          </Title>
          <Text type="secondary">{t("Auth.ChooseNewPassword")}</Text>
        </div>

        <Form
          form={form}
          layout="vertical"
          requiredMark={false}
          onFinish={handleSubmit}
          disabled={resetMutation.isPending}
          data-testid={testIds.resetPasswordForm}
        >
          <Form.Item
            label={t("Auth.NewPassword")}
            name="newPassword"
            rules={[
              { required: true, message: t("Auth.PasswordRequired") },
              { min: 8, message: t("Auth.PasswordTooShort") },
            ]}
            hasFeedback
          >
            <Input.Password
              size="large"
              autoComplete="new-password"
              prefix={<LockOutlined />}
              placeholder={t("Auth.NewPassword")}
              data-testid={testIds.resetPasswordNewInput}
            />
          </Form.Item>

          <Form.Item
            label={t("Auth.ConfirmPassword")}
            name="confirmPassword"
            dependencies={["newPassword"]}
            hasFeedback
            rules={[
              { required: true, message: t("Auth.ConfirmPasswordRequired") },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue("newPassword") === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error(t("Auth.PasswordsDoNotMatch")));
                },
              }),
            ]}
          >
            <Input.Password
              size="large"
              autoComplete="new-password"
              prefix={<LockOutlined />}
              placeholder={t("Auth.ConfirmPassword")}
              data-testid={testIds.resetPasswordConfirmInput}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={resetMutation.isPending}
              data-testid={testIds.resetPasswordSubmitButton}
            >
              {t("Common.Submit")}
            </Button>
          </Form.Item>
        </Form>
      </Space>
    </Spin>
  );
}
