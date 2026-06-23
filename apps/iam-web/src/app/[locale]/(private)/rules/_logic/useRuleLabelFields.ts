"use client";

import { RuleQuery, type RuleLabelFieldMessage } from "@vtuanjsorg/api-client";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
  useTransport,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { useCallback, useMemo } from "react";
import { useTranslations } from "next-intl";

import type { JsonValue } from "@bufbuild/protobuf";

import { useConnectError } from "@/lib/connect-error";

import type { SelectOption } from "./fieldTypes";
import { jsToValue } from "./value";

export interface FieldFormValues {
  key: string;
  name: string;
  fieldType: string;
  required: boolean;
  sortOrder: number;
  options: SelectOption[];
}

/**
 * useRuleLabelFields drives the typed-field manager for a label: the field
 * list, create / update / delete mutations, and the field-type → operators map
 * (ListFieldOperators) the clause builder reads to offer valid operators.
 */
export function useRuleLabelFields(labelId: string) {
  const t = useTranslations("Rules");
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const fieldsQuery = useQuery(
    RuleQuery.listRuleLabelFields,
    { labelId },
    { enabled: Boolean(labelId) },
  );
  const fields: RuleLabelFieldMessage[] = useMemo(
    () => fieldsQuery.data?.fields ?? [],
    [fieldsQuery.data],
  );

  const operatorsQuery = useQuery(RuleQuery.listFieldOperators, {});
  const operatorsByType: Record<string, string[]> = useMemo(() => {
    const map: Record<string, string[]> = {};
    for (const fo of operatorsQuery.data?.fieldOperators ?? []) {
      map[fo.fieldType] = fo.operators;
    }
    return map;
  }, [operatorsQuery.data]);

  const invalidateFields = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: RuleQuery.listRuleLabelFields,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(RuleQuery.createRuleLabelField, {
    onError: (err) => handleError(err),
  });
  const updateMutation = useMutation(RuleQuery.updateRuleLabelField, {
    onError: (err) => handleError(err),
  });
  const deleteMutation = useMutation(RuleQuery.deleteRuleLabelField, {
    onError: (err) => handleError(err),
  });

  const optionsValue = useCallback((values: FieldFormValues) => {
    if (values.fieldType !== "SELECT" || values.options.length === 0) {
      return undefined;
    }
    return jsToValue(values.options as unknown as JsonValue);
  }, []);

  const createField = useCallback(
    async (values: FieldFormValues) => {
      await createMutation.mutateAsync({
        labelId,
        key: values.key,
        name: values.name,
        fieldType: values.fieldType,
        options: optionsValue(values),
        required: values.required,
        sortOrder: values.sortOrder,
      });
      message.success(t("FieldCreated"));
      await invalidateFields();
    },
    [createMutation, invalidateFields, labelId, message, optionsValue, t],
  );

  const updateField = useCallback(
    async (id: string, values: FieldFormValues) => {
      await updateMutation.mutateAsync({
        id,
        name: values.name,
        fieldType: values.fieldType,
        options: optionsValue(values),
        required: values.required,
        sortOrder: values.sortOrder,
      });
      message.success(t("FieldUpdated"));
      await invalidateFields();
    },
    [updateMutation, invalidateFields, message, optionsValue, t],
  );

  const deleteField = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id });
      message.success(t("FieldDeleted"));
      await invalidateFields();
    },
    [deleteMutation, invalidateFields, message, t],
  );

  return {
    fields,
    isFieldsLoading: fieldsQuery.isLoading,
    operatorsByType,
    createField,
    updateField,
    deleteField,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
  };
}
