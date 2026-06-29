"use client";

import { MailOutlined } from "@ant-design/icons";
import { UserQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Button, Form, Input, Space, Spin, Typography } from "antd";
import { useTranslations } from "next-intl";

import { routes } from "@/config";
import { connectMessage } from "@/lib/connect-error";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

const { Title, Text } = Typography;

interface ResendValues {
  username: string;
}

export default function ResendPage() {
  const t = useTranslations();
  const { message } = App.useApp();
  const [form] = Form.useForm<ResendValues>();

  const resendMutation = useMutation(UserQuery.resendVerification, {
    onSuccess: (res) => {
      message.success(res.message || t("Auth.VerificationResent"));
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Common.Error")));
    },
  });

  const handleSubmit = (values: ResendValues) => {
    resendMutation.mutate({ username: values.username.trim() });
  };

  return (
    <Spin spinning={resendMutation.isPending}>
      <Space direction="vertical" size="large" style={{ width: "100%" }} data-testid={testIds.resendPage}>
        <div style={{ textAlign: "center" }}>
          <Title level={3} style={{ marginBottom: 4 }}>
            {t("Auth.ResendVerification")}
          </Title>
          <Text type="secondary">{t("Auth.ResendVerificationHint")}</Text>
        </div>

        <Form
          form={form}
          layout="vertical"
          requiredMark={false}
          onFinish={handleSubmit}
          disabled={resendMutation.isPending}
          data-testid={testIds.resendForm}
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
              data-testid={testIds.resendEmailInput}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              block
              loading={resendMutation.isPending}
              data-testid={testIds.resendSubmitButton}
            >
              {t("Common.Submit")}
            </Button>
          </Form.Item>
        </Form>

        <div style={{ textAlign: "center" }}>
          <Link href={routes.login} data-testid={testIds.resendBackLink}>{t("Common.Back")}</Link>
        </div>
      </Space>
    </Spin>
  );
}
