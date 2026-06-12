"use client";

import { Form } from "antd";
import { useCallback, useEffect, useRef, useState } from "react";

interface UseFormModalOptions<TValues extends object, TRecord> {
  onSubmit: (values: TValues, editing: TRecord | null) => Promise<void>;
  getInitialValues?: (record: TRecord) => Partial<TValues>;
}

export function useFormModal<TValues extends object, TRecord = unknown>({
  onSubmit,
  getInitialValues,
}: UseFormModalOptions<TValues, TRecord>) {
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<TRecord | null>(null);
  const [form] = Form.useForm<TValues>();

  const onSubmitRef = useRef(onSubmit);
  onSubmitRef.current = onSubmit;
  const getInitialValuesRef = useRef(getInitialValues);
  getInitialValuesRef.current = getInitialValues;

  useEffect(() => {
    if (!open) return;
    if (editing && getInitialValuesRef.current) {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      form.setFieldsValue(getInitialValuesRef.current(editing) as any);
    } else {
      form.resetFields();
    }
  }, [open, editing, form]);

  const openCreate = useCallback(() => {
    setEditing(null);
    setOpen(true);
  }, []);

  const openEdit = useCallback((record: TRecord) => {
    setEditing(record);
    setOpen(true);
  }, []);

  const close = useCallback(() => {
    setOpen(false);
    setEditing(null);
  }, []);

  const handleOk = useCallback(async () => {
    const values = await form.validateFields();
    await onSubmitRef.current(values, editing);
    close();
  }, [form, editing, close]);

  return {
    open,
    editing,
    isEdit: Boolean(editing),
    form,
    openCreate,
    openEdit,
    close,
    handleOk,
  };
}
