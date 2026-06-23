"use client";

import { RuleQuery, type RuleMessage } from "@vtuanjsorg/api-client";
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

import { useFreshOverrides } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";

import type { ClauseBuilderValue } from "../_ui/ClauseBuilder";
import { jsToValue, parseFactsText } from "./value";

export interface RuleFormValues {
  tenantId: string;
  priority: number;
  outputExpr: string;
  enabled: boolean;
  description: string;
  /** "builder" compiles typed clauses server-side; "advanced" sends raw CEL. */
  mode: "builder" | "advanced";
  conditionExpr: string;
  builder: ClauseBuilderValue;
}

/** Map a form's condition (builder or advanced) to the request fields. */
function toConditionInput(values: RuleFormValues) {
  if (values.mode === "advanced") {
    return { conditionExpr: values.conditionExpr, clauses: [], clauseLogic: "" };
  }
  const clauses = values.builder.clauses.map((c) => ({
    field: c.field,
    op: c.op,
    value: jsToValue((c.value ?? null) as JsonValue),
  }));
  return { conditionExpr: "", clauses, clauseLogic: values.builder.logic };
}

/**
 * useRuleLabelDetail drives the rule-label detail page: the label query, its
 * rules list with create / update / delete mutations, and the EvaluateLabel
 * tester. Read-replica lag on the rules list is masked with useFreshOverrides.
 */
export function useRuleLabelDetail(labelId: string) {
  const t = useTranslations("Rules");
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const labelQuery = useQuery(RuleQuery.getRuleLabel, { id: labelId });
  const label = labelQuery.data?.ruleLabel;

  const rulesQuery = useQuery(
    RuleQuery.listRules,
    { labelId },
    { enabled: Boolean(labelId) },
  );

  const listed: RuleMessage[] = useMemo(
    () => rulesQuery.data?.rules ?? [],
    [rulesQuery.data],
  );
  const {
    records: rules,
    remember,
    forget,
    pendingIds,
  } = useFreshOverrides(listed);

  const invalidateRules = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: RuleQuery.listRules,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(RuleQuery.createRule, {
    onError: (err) => handleError(err),
  });
  const updateMutation = useMutation(RuleQuery.updateRule, {
    onError: (err) => handleError(err),
  });
  const deleteMutation = useMutation(RuleQuery.deleteRule, {
    onError: (err) => handleError(err),
  });
  const evaluateMutation = useMutation(RuleQuery.evaluateLabel, {
    onError: (err) => handleError(err),
  });

  const createRule = useCallback(
    async (values: RuleFormValues) => {
      const res = await createMutation.mutateAsync({
        labelId,
        tenantId: values.tenantId,
        priority: values.priority,
        outputExpr: values.outputExpr,
        enabled: values.enabled,
        description: values.description,
        ...toConditionInput(values),
      });
      message.success(t("RuleCreated"));
      if (res.rule) remember(res.rule);
      await invalidateRules();
    },
    [createMutation, invalidateRules, labelId, message, remember, t],
  );

  const updateRule = useCallback(
    async (id: string, values: RuleFormValues) => {
      const res = await updateMutation.mutateAsync({
        id,
        tenantId: values.tenantId,
        priority: values.priority,
        outputExpr: values.outputExpr,
        enabled: values.enabled,
        description: values.description,
        ...toConditionInput(values),
      });
      message.success(t("RuleUpdated"));
      if (res.rule) remember(res.rule);
      await invalidateRules();
    },
    [updateMutation, invalidateRules, message, remember, t],
  );

  const deleteRule = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id });
      message.success(t("RuleDeleted"));
      forget(id);
      await invalidateRules();
    },
    [deleteMutation, invalidateRules, message, forget, t],
  );

  const evaluate = useCallback(
    async (tenantId: string, factsText: string) => {
      if (!label) return undefined;
      return evaluateMutation.mutateAsync({
        labelKey: label.key,
        tenantId,
        facts: parseFactsText(factsText),
      });
    },
    [evaluateMutation, label],
  );

  return {
    label,
    isLoading: labelQuery.isLoading,
    error: labelQuery.error,
    rules,
    pendingIds,
    isRulesLoading: rulesQuery.isLoading,
    createRule,
    updateRule,
    deleteRule,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
    evaluate,
    evaluateResult: evaluateMutation.data,
    isEvaluating: evaluateMutation.isPending,
  };
}
