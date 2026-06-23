"use client";

import { RuleQuery, type RuleLabelMessage } from "@vtuanjsorg/api-client";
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

import { useFreshOverrides } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";

import { parseValueText } from "./value";

export interface RuleLabelFormValues {
  key: string;
  name: string;
  description: string;
  resultStrategy: string;
  defaultOutput: string;
}

const DEFAULT_RESULT_STRATEGY = "FIRST_MATCH";

/**
 * useRuleLabels drives the rule labels list page: the (unpaginated) list query
 * plus create / update / delete mutations with cache invalidation and AntD
 * feedback. Read-replica lag is masked with useFreshOverrides.
 */
export function useRuleLabels() {
  const t = useTranslations("Rules");
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const listQuery = useQuery(RuleQuery.listRuleLabels, {});

  const listed: RuleLabelMessage[] = useMemo(
    () => listQuery.data?.ruleLabels ?? [],
    [listQuery.data],
  );
  const {
    records: ruleLabels,
    remember,
    forget,
    pendingIds,
  } = useFreshOverrides(listed);

  const invalidateList = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: RuleQuery.listRuleLabels,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(RuleQuery.createRuleLabel, {
    onError: (err) => handleError(err),
  });
  const updateMutation = useMutation(RuleQuery.updateRuleLabel, {
    onError: (err) => handleError(err),
  });
  const deleteMutation = useMutation(RuleQuery.deleteRuleLabel, {
    onError: (err) => handleError(err),
  });

  const createLabel = useCallback(
    async (values: RuleLabelFormValues) => {
      const res = await createMutation.mutateAsync({
        key: values.key,
        name: values.name,
        description: values.description,
        resultStrategy: values.resultStrategy || DEFAULT_RESULT_STRATEGY,
        defaultOutput: parseValueText(values.defaultOutput),
      });
      message.success(t("LabelCreated"));
      if (res.ruleLabel) remember(res.ruleLabel);
      await invalidateList();
    },
    [createMutation, invalidateList, message, remember, t],
  );

  const updateLabel = useCallback(
    async (id: string, values: RuleLabelFormValues) => {
      const res = await updateMutation.mutateAsync({
        id,
        name: values.name,
        description: values.description,
        resultStrategy: values.resultStrategy || DEFAULT_RESULT_STRATEGY,
        defaultOutput: parseValueText(values.defaultOutput),
      });
      message.success(t("LabelUpdated"));
      if (res.ruleLabel) remember(res.ruleLabel);
      await invalidateList();
    },
    [updateMutation, invalidateList, message, remember, t],
  );

  const deleteLabel = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id });
      message.success(t("LabelDeleted"));
      forget(id);
      await invalidateList();
    },
    [deleteMutation, invalidateList, message, forget, t],
  );

  return {
    ruleLabels,
    pendingIds,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createLabel,
    updateLabel,
    deleteLabel,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
  };
}
