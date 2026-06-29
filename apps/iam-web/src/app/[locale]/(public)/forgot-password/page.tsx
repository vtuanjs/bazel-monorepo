"use client";

import { MailOutlined } from "@ant-design/icons";
import { UserQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Result, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useState } from "react";

import { routes } from "@/config";
import { connectMessage } from "@/lib/connect-error";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

const { Title, Text } = Typography;

interface ForgotValues {
  username: string;
}

export default function ForgotPasswordPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const [form] = Form.useForm<ForgotValues>();
  const [sent, setSent] = useState(false);

  const forgotMutation = useMutation(UserQuery.forgotPassword, {
    onSuccess: () => {
      setSent(true);
      message.success(t("Auth.ResetEmailSent"));
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Common.Error")));
    },
  });

  const handleSubmit = (values: ForgotValues) => {
    forgotMutation.mutate({ username: values.username.trim() });
  };

  if (sent) {
    return (
      <Result
        data-testid={testIds.forgotPasswordSuccess}
        status="success"
        title={t("Auth.ResetEmailSent")}
        subTitle={t("Auth.CheckInboxForReset")}
        extra={
          <Link href={routes.login}>
            <Button type="primary">{t("Common.Back")}</Button>
          </Link>
        }
      />
    );
  }

  return (
    <Spin spinning={forgotMutation.isPending}>
      <Space direction="vertical" size="large" style={{ width: "100%" }} data-testid={testIds.forgotPasswordPage}>
        <div style={{ textAlign: "center" }}>
          <Title level={3} style={{ marginBottom: 4 }}>
            {t("Auth.ForgotPassword")}
          </Title>
          <Text type="secondary">{t("Auth.ForgotPasswordHint")}</Text>
        </div>

        <Form
          form={form}
          layout="vertical"
          requiredMark={false}
          onFinish={handleSubmit}
          disabled={forgotMutation.isPending}
          data-testid={testIds.forgotPasswordForm}
        >
          <Form.Item
            label={t("Common.Email")}
            name="username"
            rules={[{ required: true, message: t("Auth.UsernameRequired") }]}
          >
            <Input
              size="large"
              autoComplete="username"
              prefix={<MailOutlined />}
              placeholder={t("Common.Email")}
              data-testid={testIds.forgotPasswordEmailInput}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={forgotMutation.isPending}
              data-testid={testIds.forgotPasswordSubmitButton}
            >
              {t("Common.Submit")}
            </Button>
          </Form.Item>
        </Form>

        <div style={{ textAlign: "center" }}>
          <Link href={routes.login} data-testid={testIds.forgotPasswordBackLink}>{t("Common.Back")}</Link>
        </div>
      </Space>
    </Spin>
  );
}
