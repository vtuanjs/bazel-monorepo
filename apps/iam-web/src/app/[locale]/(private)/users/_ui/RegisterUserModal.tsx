"use client";

import { App, Form, Input, Modal } from "antd";
import { useMutation } from "@connectrpc/connect-query";
import { UserQuery } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";

import { useConnectError } from "@/lib/connect-error";
import { testIds } from "@/testIds";

interface RegisterUserFormValues {
  email: string;
  password: string;
  name: string;
  salutation?: string;
  firstName?: string;
  lastName?: string;
}

interface RegisterUserModalProps {
  open: boolean;
  onClose: () => void;
  onSuccess: () => void | Promise<unknown>;
}

/**
 * RegisterUserModal collects the fields required by RegisterUserRequest and
 * calls UserQuery.registerUser. On success it resets the form, closes, and asks
 * the parent to refresh the list.
 */
export function RegisterUserModal({ open, onClose, onSuccess }: RegisterUserModalProps) {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const [form] = Form.useForm<RegisterUserFormValues>();

  const register = useMutation(UserQuery.registerUser, {
    onSuccess: async () => {
      message.success(t("Users.RegisterSuccess"));
      form.resetFields();
      await onSuccess();
      onClose();
    },
    onError: (err) => handleError(err),
  });

  const handleOk = async () => {
    try {
      const values = await form.validateFields();
      register.mutate({
        email: values.email,
        password: values.password,
        name: values.name,
        salutation: values.salutation ?? "",
        firstName: values.firstName ?? "",
        lastName: values.lastName ?? "",
      });
    } catch {
      // validation errors are surfaced inline by the form
    }
  };

  const handleCancel = () => {
    form.resetFields();
    onClose();
  };

  return (
    <Modal
      open={open}
      title={t("Users.RegisterUser")}
      okText={t("Common.Create")}
      cancelText={t("Common.Cancel")}
      onOk={handleOk}
      onCancel={handleCancel}
      confirmLoading={register.isPending}
      maskClosable={false}
      destroyOnHidden
      data-testid={testIds.registerUserModal}
    >
      <Form
        form={form}
        layout="vertical"
        requiredMark
        autoComplete="off"
        disabled={register.isPending}
      >
        <Form.Item
          name="email"
          label={t("Common.Email")}
          rules={[
            { required: true, message: t("Users.EmailRequired") },
            { type: "email", message: t("Users.EmailInvalid") },
          ]}
        >
          <Input placeholder="user@example.com" />
        </Form.Item>
        <Form.Item
          name="password"
          label={t("Common.Password")}
          rules={[
            { required: true, message: t("Users.PasswordRequired") },
            { min: 8, message: t("Users.PasswordMin") },
          ]}
        >
          <Input.Password placeholder="••••••••" />
        </Form.Item>
        <Form.Item
          name="name"
          label={t("Common.Name")}
          rules={[{ required: true, message: t("Users.NameRequired") }]}
        >
          <Input placeholder={t("Common.Name")} />
        </Form.Item>
        <Form.Item name="salutation" label={t("Users.Salutation")}>
          <Input placeholder={t("Users.SalutationPlaceholder")} />
        </Form.Item>
        <Form.Item name="firstName" label={t("Users.FirstName")}>
          <Input placeholder={t("Users.FirstName")} />
        </Form.Item>
        <Form.Item name="lastName" label={t("Users.LastName")}>
          <Input placeholder={t("Users.LastName")} />
        </Form.Item>
      </Form>
    </Modal>
  );
}
